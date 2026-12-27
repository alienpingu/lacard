package domain

import "testing"

func TestFormulaEvaluation(t *testing.T) {
	refs := map[string]float64{"A": 10, "B": 2.5, "C": 2}
	resolve := func(label string) (float64, bool) {
		v, ok := refs[label]
		return v, ok
	}
	value, ok := EvaluateCustomFieldExpression("({A} + {B}) * {C} - -3 / 1.5", resolve)
	if !ok || value != 27 {
		t.Fatalf("value = %v ok=%v, want 27", value, ok)
	}
	if _, ok := EvaluateCustomFieldExpression("{A} / 0", resolve); ok {
		t.Fatal("division by zero should not evaluate")
	}
	if _, ok := EvaluateCustomFieldExpression("{Missing} + 1", resolve); ok {
		t.Fatal("missing reference should not evaluate")
	}
	if err := ValidateCustomFieldExpression("{A} * ("); err == nil {
		t.Fatal("invalid expression should fail validation")
	}
	refsOut, err := FormulaReferences("{A} + {B}")
	if err != nil || len(refsOut) != 2 || refsOut[0] != "A" || refsOut[1] != "B" {
		t.Fatalf("refs = %v err=%v", refsOut, err)
	}
}
