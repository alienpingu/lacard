package token

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewSession(t *testing.T) {
	gen := Generator{}

	raw, hash, err := gen.NewSession()
	if err != nil {
		t.Fatalf("NewSession() error = %v", err)
	}
	if !strings.HasPrefix(raw, "lacard_sess_") {
		t.Errorf("raw = %q, want session prefix", raw)
	}
	if len(hash) != 32 {
		t.Errorf("hash length = %d, want 32", len(hash))
	}
	if got := gen.Kind(raw); got != KindSession {
		t.Errorf("Kind() = %q, want %q", got, KindSession)
	}
	if !bytes.Equal(hash, Hash(raw)) {
		t.Error("returned hash does not match Hash(raw)")
	}
}

func TestNewAPIToken(t *testing.T) {
	gen := Generator{}

	raw, hash, prefix, err := gen.NewAPIToken()
	if err != nil {
		t.Fatalf("NewAPIToken() error = %v", err)
	}
	if !strings.HasPrefix(raw, "lacard_pat_") {
		t.Errorf("raw = %q, want API token prefix", raw)
	}
	if !strings.HasPrefix(prefix, "lacard_pat_") || len(prefix) != len("lacard_pat_")+8 {
		t.Errorf("prefix = %q, want token prefix plus 8 characters", prefix)
	}
	if len(hash) != 32 {
		t.Errorf("hash length = %d, want 32", len(hash))
	}
	if got := gen.Kind(raw); got != KindAPIToken {
		t.Errorf("Kind() = %q, want %q", got, KindAPIToken)
	}
}

func TestKindUnknown(t *testing.T) {
	gen := Generator{}
	for _, raw := range []string{"", "abc", "lacard_unknown_1"} {
		if got := gen.Kind(raw); got != "" {
			t.Errorf("Kind(%q) = %q, want empty", raw, got)
		}
	}
}

func TestTokensAreUnique(t *testing.T) {
	gen := Generator{}
	first, _, _ := gen.NewSession()
	second, _, _ := gen.NewSession()
	if first == second {
		t.Fatal("two generated tokens are identical")
	}
}
