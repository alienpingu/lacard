package domain_test

import (
	"strings"
	"testing"
	"time"

	"github.com/alienpingu/lacard/internal/domain"
)

func TestNormalizeEmail(t *testing.T) {
	if got := domain.NormalizeEmail("  Alice@Example.COM "); got != "alice@example.com" {
		t.Fatalf("NormalizeEmail() = %q", got)
	}
}

func TestValidateEmail(t *testing.T) {
	valid := []string{"alice@example.com", "a.b+tag@sub.example.org"}
	for _, email := range valid {
		if err := domain.ValidateEmail(email); err != nil {
			t.Errorf("ValidateEmail(%q) = %v", email, err)
		}
	}

	invalid := []string{"", "not-an-email", "Alice <alice@example.com>", "alice@example.com "}
	for _, email := range invalid {
		if err := domain.ValidateEmail(email); err == nil {
			t.Errorf("ValidateEmail(%q) = nil, want an error", email)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if err := domain.ValidatePassword("short"); err == nil {
		t.Fatal("expected an error for a short password")
	}
	if err := domain.ValidatePassword("            "); err == nil {
		t.Fatal("expected an error for a blank password")
	}
	if err := domain.ValidatePassword("correct horse battery staple"); err != nil {
		t.Fatalf("ValidatePassword() = %v", err)
	}
}

func TestBoardName(t *testing.T) {
	if got := domain.NormalizeBoardName("  Roadmap "); got != "Roadmap" {
		t.Fatalf("NormalizeBoardName() = %q", got)
	}
	if err := domain.ValidateBoardName(""); err == nil {
		t.Fatal("expected an error for an empty board name")
	}
	if err := domain.ValidateBoardName("Roadmap"); err != nil {
		t.Fatalf("ValidateBoardName() = %v", err)
	}
}

func TestBoardLinks(t *testing.T) {
	if got := domain.NormalizeMeetURL("  https://meet.example.com/x "); got != "https://meet.example.com/x" {
		t.Fatalf("NormalizeMeetURL() = %q", got)
	}
	if got := domain.NormalizeIssueURL("  https://example.com/issues "); got != "https://example.com/issues" {
		t.Fatalf("NormalizeIssueURL() = %q", got)
	}
	for _, raw := range []string{"", "https://example.com/x", "http://example.com"} {
		if err := domain.ValidateIssueURL(raw); err != nil {
			t.Errorf("ValidateIssueURL(%q) = %v", raw, err)
		}
		if err := domain.ValidateMeetURL(raw); err != nil {
			t.Errorf("ValidateMeetURL(%q) = %v", raw, err)
		}
	}
	for _, raw := range []string{"javascript:alert(1)", "not-a-url", "/relative", "https://"} {
		if err := domain.ValidateIssueURL(raw); err == nil {
			t.Errorf("ValidateIssueURL(%q) = nil, want an error", raw)
		}
		if err := domain.ValidateMeetURL(raw); err == nil {
			t.Errorf("ValidateMeetURL(%q) = nil, want an error", raw)
		}
	}
	long := "https://example.com/" + strings.Repeat("a", domain.MaxIssueURLLength)
	if err := domain.ValidateIssueURL(long); err == nil {
		t.Error("ValidateIssueURL(long) = nil, want an error")
	}
}

func TestRoles(t *testing.T) {
	if !domain.RoleOwner.CanManage() || !domain.RoleAdmin.CanManage() || domain.RoleMember.CanManage() {
		t.Fatal("owner and admin should manage, member should not")
	}
	if !domain.RoleOwner.Valid() || !domain.RoleAdmin.Valid() || !domain.RoleMember.Valid() || domain.Role("guest").Valid() {
		t.Fatal("role validation is incorrect")
	}
}

func TestCardSchedule(t *testing.T) {
	start := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	due := start.Add(2 * time.Hour)
	if err := domain.ValidateCardSchedule(&start, &due); err != nil {
		t.Fatalf("ValidateCardSchedule() = %v", err)
	}
	if err := domain.ValidateCardSchedule(&due, &start); err == nil {
		t.Fatal("expected an error when start is after due")
	}
	if err := domain.ValidateCardSchedule(&start, nil); err != nil {
		t.Fatalf("ValidateCardSchedule(start, nil) = %v", err)
	}
}

func TestCardEstimate(t *testing.T) {
	valid := []float64{0, 1, 2.5, domain.MaxCardEstimate}
	for _, value := range valid {
		estimate := value
		if err := domain.ValidateCardEstimate(&estimate); err != nil {
			t.Errorf("ValidateCardEstimate(%v) = %v", value, err)
		}
	}

	invalid := []float64{-0.5, domain.MaxCardEstimate + 1}
	for _, value := range invalid {
		estimate := value
		if err := domain.ValidateCardEstimate(&estimate); err == nil {
			t.Errorf("ValidateCardEstimate(%v) = nil, want an error", value)
		}
	}
}
