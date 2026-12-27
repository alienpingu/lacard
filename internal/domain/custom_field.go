package domain

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	MaxCustomFieldLabelLength = 100
	MaxCustomFieldValueLength = 2000
)

// CustomFieldType is the expected value kind of a board custom field.
type CustomFieldType string

const (
	CustomFieldText    CustomFieldType = "text"
	CustomFieldNumber  CustomFieldType = "number"
	CustomFieldFormula CustomFieldType = "formula"
)

// Valid reports whether t is a supported custom field type.
func (t CustomFieldType) Valid() bool {
	return t == CustomFieldText || t == CustomFieldNumber || t == CustomFieldFormula
}

// BoardCustomField is a board-scoped custom field definition shared by every
// card on the board. Each card stores its own value for the field.
type BoardCustomField struct {
	ID         uuid.UUID
	BoardID    uuid.UUID
	Label      string
	Type       CustomFieldType
	Expression string
	Required   bool
	Position   int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// CardCustomFieldValue is one card's value for a custom field.
type CardCustomFieldValue struct {
	CardID    uuid.UUID
	FieldID   uuid.UUID
	Value     string
	UpdatedAt time.Time
}

// NormalizeCustomFieldLabel trims surrounding whitespace.
func NormalizeCustomFieldLabel(label string) string {
	return strings.TrimSpace(label)
}

// ValidateCustomFieldLabel enforces a non-empty, reasonable-length label.
func ValidateCustomFieldLabel(label string) error {
	if strings.TrimSpace(label) == "" {
		return Invalid("label", "is required")
	}
	if len(label) > MaxCustomFieldLabelLength {
		return Invalid("label", fmt.Sprintf("must be at most %d characters", MaxCustomFieldLabelLength))
	}
	return nil
}

// NormalizeCustomFieldType trims and lowercases a field type.
func NormalizeCustomFieldType(raw string) CustomFieldType {
	return CustomFieldType(strings.ToLower(strings.TrimSpace(raw)))
}

// ValidateCustomFieldType rejects unknown field types.
func ValidateCustomFieldType(fieldType CustomFieldType) error {
	if !fieldType.Valid() {
		return Invalid("field_type", "must be text, number or formula")
	}
	return nil
}

// NormalizeCustomFieldValue validates and canonicalizes a raw value for the
// given field type. A trimmed empty string is rejected here; callers clear the
// value instead.
func NormalizeCustomFieldValue(fieldType CustomFieldType, raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", Invalid("value", "is required")
	}
	if len(value) > MaxCustomFieldValueLength {
		return "", Invalid("value", fmt.Sprintf("must be at most %d characters", MaxCustomFieldValueLength))
	}
	switch fieldType {
	case CustomFieldFormula:
		return "", Invalid("value", "formula fields are calculated")
	case CustomFieldNumber:
		number, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return "", Invalid("value", "must be a valid number")
		}
		return strconv.FormatFloat(number, 'f', -1, 64), nil
	default:
		return value, nil
	}
}
