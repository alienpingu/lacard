package password

import "testing"

func TestHashAndVerify(t *testing.T) {
	hasher, err := New(FastParams())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	hash, err := hasher.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	if !hasher.Verify(hash, "correct horse battery staple") {
		t.Fatal("Verify() = false for the correct password")
	}
	if hasher.Verify(hash, "wrong password") {
		t.Fatal("Verify() = true for a wrong password")
	}
	if hasher.Verify(hash, "") {
		t.Fatal("Verify() = true for an empty password")
	}
}

func TestVerifyRejectsMalformedHashes(t *testing.T) {
	hasher, err := New(FastParams())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	for _, encoded := range []string{
		"",
		"plaintext",
		"$argon2id$v=19$m=8192,t=1,p=1$not-base64$also-not",
		"$argon2id$v=19$m=99999999,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2i$v=19$m=8192,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaA",
	} {
		if hasher.Verify(encoded, "password") {
			t.Errorf("Verify(%q) = true, want false", encoded)
		}
	}
}

func TestNewRejectsInvalidParams(t *testing.T) {
	params := FastParams()
	params.Memory = 1
	if _, err := New(params); err == nil {
		t.Fatal("expected an error for tiny memory")
	}

	params = FastParams()
	params.Parallelism = 0
	if _, err := New(params); err == nil {
		t.Fatal("expected an error for zero parallelism")
	}
}
