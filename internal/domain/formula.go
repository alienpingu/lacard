package domain

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const MaxCustomFieldExpressionLength = 500

type formulaParser struct {
	input string
	pos   int
	refs  []string
	seen  map[string]bool
	eval  func(label string) (float64, bool)
}

func (p *formulaParser) skip() {
	for p.pos < len(p.input) && (p.input[p.pos] == ' ' || p.input[p.pos] == '\t' || p.input[p.pos] == '\n' || p.input[p.pos] == '\r') {
		p.pos++
	}
}

func (p *formulaParser) parseExpression() (float64, error) {
	left, err := p.parseTerm()
	if err != nil {
		return 0, err
	}
	for {
		p.skip()
		if p.pos >= len(p.input) || (p.input[p.pos] != '+' && p.input[p.pos] != '-') {
			return left, nil
		}
		op := p.input[p.pos]
		p.pos++
		right, err := p.parseTerm()
		if err != nil {
			return 0, err
		}
		if op == '+' {
			left += right
		} else {
			left -= right
		}
	}
}

func (p *formulaParser) parseTerm() (float64, error) {
	left, err := p.parseFactor()
	if err != nil {
		return 0, err
	}
	for {
		p.skip()
		if p.pos >= len(p.input) || (p.input[p.pos] != '*' && p.input[p.pos] != '/') {
			return left, nil
		}
		op := p.input[p.pos]
		p.pos++
		right, err := p.parseFactor()
		if err != nil {
			return 0, err
		}
		if op == '*' {
			left *= right
		} else {
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			left /= right
		}
	}
}

func (p *formulaParser) parseFactor() (float64, error) {
	p.skip()
	if p.pos >= len(p.input) {
		return 0, fmt.Errorf("unexpected end of expression")
	}
	ch := p.input[p.pos]
	if ch == '+' || ch == '-' {
		p.pos++
		value, err := p.parseFactor()
		if err != nil {
			return 0, err
		}
		if ch == '-' {
			return -value, nil
		}
		return value, nil
	}
	if ch == '(' {
		p.pos++
		value, err := p.parseExpression()
		if err != nil {
			return 0, err
		}
		p.skip()
		if p.pos >= len(p.input) || p.input[p.pos] != ')' {
			return 0, fmt.Errorf("missing closing parenthesis")
		}
		p.pos++
		return value, nil
	}
	if ch == '{' {
		p.pos++
		start := p.pos
		for p.pos < len(p.input) && p.input[p.pos] != '}' {
			p.pos++
		}
		if p.pos >= len(p.input) {
			return 0, fmt.Errorf("missing closing brace")
		}
		label := strings.TrimSpace(p.input[start:p.pos])
		p.pos++
		if label == "" {
			return 0, fmt.Errorf("empty field reference")
		}
		if !p.seen[label] {
			p.seen[label] = true
			p.refs = append(p.refs, label)
		}
		if p.eval == nil {
			return 1, nil
		}
		value, ok := p.eval(label)
		if !ok {
			return 0, fmt.Errorf("missing field value")
		}
		return value, nil
	}
	start := p.pos
	for p.pos < len(p.input) {
		c := p.input[p.pos]
		if (c >= '0' && c <= '9') || c == '.' {
			p.pos++
			continue
		}
		break
	}
	if start == p.pos {
		return 0, fmt.Errorf("unexpected character %q", string(ch))
	}
	number, err := strconv.ParseFloat(p.input[start:p.pos], 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, fmt.Errorf("invalid number")
	}
	return number, nil
}

func parseFormula(expression string, eval func(string) (float64, bool)) (float64, []string, error) {
	parser := &formulaParser{input: expression, seen: map[string]bool{}, eval: eval}
	value, err := parser.parseExpression()
	if err != nil {
		return 0, nil, err
	}
	parser.skip()
	if parser.pos != len(parser.input) {
		return 0, nil, fmt.Errorf("unexpected token at position %d", parser.pos)
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, nil, fmt.Errorf("result is not finite")
	}
	return value, parser.refs, nil
}

// NormalizeCustomFieldExpression trims whitespace around a formula.
func NormalizeCustomFieldExpression(expression string) string {
	return strings.TrimSpace(expression)
}

// ValidateCustomFieldExpression verifies syntax, operators and references.
func ValidateCustomFieldExpression(expression string) error {
	expression = NormalizeCustomFieldExpression(expression)
	if expression == "" {
		return Invalid("expression", "is required for formula fields")
	}
	if len(expression) > MaxCustomFieldExpressionLength {
		return Invalid("expression", fmt.Sprintf("must be at most %d characters", MaxCustomFieldExpressionLength))
	}
	if _, _, err := parseFormula(expression, nil); err != nil {
		return Invalid("expression", err.Error())
	}
	return nil
}

// FormulaReferences returns referenced field labels in order.
func FormulaReferences(expression string) ([]string, error) {
	_, refs, err := parseFormula(expression, nil)
	if err != nil {
		return nil, err
	}
	return refs, nil
}

// EvaluateCustomFieldExpression evaluates a valid formula, returning ok=false
// for missing values, division by zero or invalid syntax.
func EvaluateCustomFieldExpression(expression string, resolve func(string) (float64, bool)) (float64, bool) {
	value, _, err := parseFormula(expression, resolve)
	if err != nil {
		return 0, false
	}
	return value, true
}

// FormatFormulaValue renders a computed formula value.
func FormatFormulaValue(value float64) string {
	if math.Abs(value) < 1e-12 {
		value = 0
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}
