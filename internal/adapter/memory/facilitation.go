// Package memory provides small in-memory adapters for ephemeral session state.
package memory

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// FacilitationStore keeps per-board facilitation state for the lifetime of the
// process. Losing it on restart is acceptable: clients resync from a fresh
// session when the owner restarts a tool.
type FacilitationStore struct {
	mu     sync.RWMutex
	states map[uuid.UUID]domain.FacilitationState
}

// NewFacilitationStore builds an empty store.
func NewFacilitationStore() *FacilitationStore {
	return &FacilitationStore{states: make(map[uuid.UUID]domain.FacilitationState)}
}

// Get returns a deep copy of a board's state.
func (s *FacilitationStore) Get(_ context.Context, boardID uuid.UUID) (domain.FacilitationState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.states[boardID]
	if !ok {
		return domain.FacilitationState{}, false
	}
	return state.Clone(), true
}

// Set stores a deep copy of the state.
func (s *FacilitationStore) Set(_ context.Context, state domain.FacilitationState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.states[state.BoardID] = state.Clone()
}

// Delete clears a board's state.
func (s *FacilitationStore) Delete(_ context.Context, boardID uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.states, boardID)
}
