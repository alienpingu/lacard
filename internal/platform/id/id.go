// Package id generates time-ordered UUIDv7 identifiers.
package id

import "github.com/google/uuid"

// Generator implements the app IDGenerator port.
type Generator struct{}

// New returns a UUIDv7.
func (Generator) New() (uuid.UUID, error) {
	return uuid.NewV7()
}
