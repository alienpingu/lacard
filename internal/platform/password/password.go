// Package password implements Argon2id password hashing with PHC encoding.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Params are the Argon2id cost parameters.
type Params struct {
	Memory      uint32 // KiB
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

// DefaultParams are the production parameters (OWASP-style 64 MiB, 3 passes).
func DefaultParams() Params {
	return Params{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
}

// FastParams are cheap parameters for tests only.
func FastParams() Params {
	return Params{
		Memory:      8 * 1024,
		Iterations:  1,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}
}

func (p Params) validate() error {
	if p.Memory < 8*1024 || p.Memory > 1024*1024 {
		return fmt.Errorf("argon2 memory must be between 8 MiB and 1 GiB")
	}
	if p.Iterations < 1 || p.Iterations > 10 {
		return fmt.Errorf("argon2 iterations must be between 1 and 10")
	}
	if p.Parallelism < 1 || p.Parallelism > 16 {
		return fmt.Errorf("argon2 parallelism must be between 1 and 16")
	}
	if p.SaltLength < 8 || p.SaltLength > 32 {
		return fmt.Errorf("argon2 salt length must be between 8 and 32 bytes")
	}
	if p.KeyLength < 16 || p.KeyLength > 64 {
		return fmt.Errorf("argon2 key length must be between 16 and 64 bytes")
	}
	return nil
}

// Hasher implements the app PasswordHasher port.
type Hasher struct {
	params Params
}

// New validates the parameters and returns a hasher.
func New(params Params) (*Hasher, error) {
	if err := params.validate(); err != nil {
		return nil, err
	}
	return &Hasher{params: params}, nil
}

// Hash returns a PHC-encoded Argon2id hash.
func (h *Hasher) Hash(password string) (string, error) {
	salt := make([]byte, h.params.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	key := argon2.IDKey(
		[]byte(password),
		salt,
		h.params.Iterations,
		h.params.Memory,
		h.params.Parallelism,
		h.params.KeyLength,
	)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		h.params.Memory,
		h.params.Iterations,
		h.params.Parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// Verify reports whether password matches the PHC-encoded hash. It returns
// false for malformed hashes and uses a constant-time comparison.
func (h *Hasher) Verify(encoded, password string) bool {
	params, salt, key, ok := decode(encoded)
	if !ok {
		return false
	}

	computed := argon2.IDKey(
		[]byte(password),
		salt,
		params.Iterations,
		params.Memory,
		params.Parallelism,
		uint32(len(key)),
	)

	return subtle.ConstantTimeCompare(computed, key) == 1
}

type decodedParams struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
}

func decode(encoded string) (decodedParams, []byte, []byte, bool) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return decodedParams{}, nil, nil, false
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return decodedParams{}, nil, nil, false
	}

	var params decodedParams
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &params.Memory, &params.Iterations, &params.Parallelism); err != nil {
		return decodedParams{}, nil, nil, false
	}

	// Bound untrusted parameters to avoid a memory-exhaustion denial of service.
	if params.Memory < 8*1024 || params.Memory > 1024*1024 ||
		params.Iterations < 1 || params.Iterations > 10 ||
		params.Parallelism < 1 || params.Parallelism > 16 {
		return decodedParams{}, nil, nil, false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 8 || len(salt) > 32 {
		return decodedParams{}, nil, nil, false
	}

	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(key) < 16 || len(key) > 64 {
		return decodedParams{}, nil, nil, false
	}

	return params, salt, key, true
}
