package domain_test

import (
	"testing"

	"github.com/alienpingu/lacard/internal/domain"
)

func TestContentValidation(t *testing.T) {
	if err := domain.ValidateColumnTitle("  "); err == nil {
		t.Error("blank column title should fail")
	}
	if err := domain.ValidateCardTitle(""); err == nil {
		t.Error("blank card title should fail")
	}
	if err := domain.ValidateChecklistText("step"); err != nil {
		t.Errorf("checklist text: %v", err)
	}
	if err := domain.ValidateTagName(""); err == nil {
		t.Error("blank tag name should fail")
	}
	if err := domain.ValidateTagColor("#36b37e"); err != nil {
		t.Errorf("valid color: %v", err)
	}
	for _, color := range []string{"36b37e", "#36b37", "#36b37eaa", "#xyzxyz"} {
		if err := domain.ValidateTagColor(color); err == nil {
			t.Errorf("ValidateTagColor(%q) = nil, want error", color)
		}
	}
}

func TestPositions(t *testing.T) {
	pos, ok := domain.AppendPosition(0)
	if !ok || pos != domain.PositionStep {
		t.Fatalf("AppendPosition(0) = %d, %v", pos, ok)
	}

	pos, ok = domain.AppendPosition(domain.PositionStep)
	if !ok || pos != 2*domain.PositionStep {
		t.Fatalf("AppendPosition(step) = %d, %v", pos, ok)
	}

	mid, ok := domain.BetweenPositions(0, domain.PositionStep)
	if !ok || mid != domain.PositionStep/2 {
		t.Fatalf("BetweenPositions(0, step) = %d, %v", mid, ok)
	}

	if _, ok := domain.BetweenPositions(10, 11); ok {
		t.Fatal("between adjacent positions should require a rebalance")
	}
}
