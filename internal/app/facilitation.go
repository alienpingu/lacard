package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// Facilitation actions accepted by the owner-only control endpoint.
const (
	FacilitationTimerStart  = "timer.start"
	FacilitationTimerPause  = "timer.pause"
	FacilitationTimerReset  = "timer.reset"
	FacilitationVoteStart   = "vote.start"
	FacilitationVoteEnd     = "vote.end"
	FacilitationVoteCast    = "vote.cast"
	FacilitationLock        = "lock"
	FacilitationUnlock      = "unlock"
	FacilitationPrivateOn   = "private.on"
	FacilitationPrivateOff  = "private.off"
	FacilitationSpotlight   = "spotlight.set"
	FacilitationSpotlightOf = "spotlight.clear"
	FacilitationEndSession  = "session.end"
)

// FacilitationServiceConfig wires the live facilitation use cases.
type FacilitationServiceConfig struct {
	Boards    BoardRepository
	Columns   ColumnRepository
	Cards     CardRepository
	Store     FacilitationStore
	Publisher Publisher
	Clock     Clock
}

// FacilitationService owns timers, dot voting, lock, private mode, and
// spotlight for one board session. Only the owner controls the tools; members
// may read the state and cast votes.
type FacilitationService struct {
	boards    BoardRepository
	columns   ColumnRepository
	cards     CardRepository
	store     FacilitationStore
	publisher Publisher
	clock     Clock
	access    Access
}

// NewFacilitationService validates dependencies.
func NewFacilitationService(cfg FacilitationServiceConfig) (*FacilitationService, error) {
	if cfg.Boards == nil || cfg.Columns == nil || cfg.Cards == nil || cfg.Store == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("facilitation service: boards, columns, cards, store, and clock are required")
	}
	return &FacilitationService{
		boards:    cfg.Boards,
		columns:   cfg.Columns,
		cards:     cfg.Cards,
		store:     cfg.Store,
		publisher: cfg.Publisher,
		clock:     cfg.Clock,
		access:    NewAccess(cfg.Boards),
	}, nil
}

// FacilitationCommand is one control action.
type FacilitationCommand struct {
	Action          string
	DurationSeconds int
	VotesPerMember  int
	CardID          *uuid.UUID
	ColumnID        *uuid.UUID
	Count           int
}

// Get returns the current state to any board member.
func (s *FacilitationService) Get(ctx context.Context, actor Identity, boardID uuid.UUID) (domain.FacilitationState, error) {
	if _, err := s.access.Reader(ctx, actor, boardID); err != nil {
		return domain.FacilitationState{}, err
	}
	return s.state(ctx, boardID), nil
}

// State returns the raw state without an ACL check. It exists for the lock
// gate and the cursor privacy check, which run after their own ACL check.
func (s *FacilitationService) State(ctx context.Context, boardID uuid.UUID) (domain.FacilitationState, bool) {
	return s.store.Get(ctx, boardID)
}

// Locked implements BoardGate.
func (s *FacilitationService) Locked(ctx context.Context, boardID uuid.UUID) (bool, error) {
	state, _ := s.store.Get(ctx, boardID)
	return state.Locked, nil
}

// Private implements BoardPrivacy.
func (s *FacilitationService) Private(ctx context.Context, boardID uuid.UUID) bool {
	state, _ := s.store.Get(ctx, boardID)
	return state.Private
}

// Control applies one facilitation action.
func (s *FacilitationService) Control(ctx context.Context, actor Identity, boardID uuid.UUID, cmd FacilitationCommand) (domain.FacilitationState, error) {
	role, err := s.access.Reader(ctx, actor, boardID)
	if err != nil {
		return domain.FacilitationState{}, err
	}

	state := s.state(ctx, boardID)
	now := s.clock.Now()
	action := strings.TrimSpace(cmd.Action)

	if action == FacilitationVoteCast {
		if err := s.castVote(ctx, actor, boardID, state, cmd, now); err != nil {
			return domain.FacilitationState{}, err
		}
		state = s.state(ctx, boardID)
		s.publish(ctx, actor, boardID, state)
		return state, nil
	}

	if !role.CanManage() {
		return domain.FacilitationState{}, domain.ErrForbidden
	}

	switch action {
	case FacilitationTimerStart:
		if err := domain.ValidateFacilitationTimer(cmd.DurationSeconds); err != nil {
			return domain.FacilitationState{}, err
		}
		endsAt := now.Add(time.Duration(cmd.DurationSeconds) * time.Second)
		state.Timer = domain.FacilitationTimer{
			Running:         true,
			DurationSeconds: cmd.DurationSeconds,
			EndsAt:          &endsAt,
		}
	case FacilitationTimerPause:
		if !state.Timer.Running {
			break
		}
		remaining := state.Timer.RemainingSeconds(now)
		state.Timer.Running = false
		state.Timer.DurationSeconds = remaining
		state.Timer.EndsAt = nil
	case FacilitationTimerReset:
		state.Timer.Running = false
		state.Timer.DurationSeconds = 0
		state.Timer.EndsAt = nil
	case FacilitationVoteStart:
		if err := domain.ValidateVotesPerMember(cmd.VotesPerMember); err != nil {
			return domain.FacilitationState{}, err
		}
		state.Voting = domain.VoteRound{
			Active:         true,
			VotesPerMember: cmd.VotesPerMember,
			Votes:          make(map[uuid.UUID]map[uuid.UUID]int),
		}
	case FacilitationVoteEnd:
		state.Voting = domain.VoteRound{}
	case FacilitationLock:
		state.Locked = true
	case FacilitationUnlock:
		state.Locked = false
	case FacilitationPrivateOn:
		state.Private = true
	case FacilitationPrivateOff:
		state.Private = false
	case FacilitationSpotlight:
		spotlight, err := s.spotlight(ctx, boardID, cmd)
		if err != nil {
			return domain.FacilitationState{}, err
		}
		state.Spotlight = spotlight
	case FacilitationSpotlightOf:
		state.Spotlight = nil
	case FacilitationEndSession:
		state = domain.FacilitationState{BoardID: boardID}
	default:
		return domain.FacilitationState{}, domain.Invalid("action", "is not a known facilitation action")
	}

	state.BoardID = boardID
	state.UpdatedAt = now
	s.store.Set(ctx, state)
	s.publish(ctx, actor, boardID, state)
	return state, nil
}

func (s *FacilitationService) castVote(ctx context.Context, actor Identity, boardID uuid.UUID, state domain.FacilitationState, cmd FacilitationCommand, now time.Time) error {
	if !state.Voting.Active {
		return fmt.Errorf("%w: there is no active voting round", domain.ErrConflict)
	}
	if cmd.CardID == nil {
		return domain.Invalid("card_id", "is required to cast a vote")
	}
	if cmd.Count < 1 {
		return domain.Invalid("count", "must be at least 1")
	}
	card, err := s.card(ctx, *cmd.CardID)
	if err != nil {
		return err
	}
	if card.BoardID != boardID {
		return domain.Invalid("card_id", "must belong to this board")
	}
	if state.Voting.Votes[actor.UserID] == nil {
		state.Voting.Votes[actor.UserID] = make(map[uuid.UUID]int)
	}
	if used := state.Voting.VotesUsed(actor.UserID) + cmd.Count; used > state.Voting.VotesPerMember {
		return fmt.Errorf("%w: vote budget exhausted", domain.ErrConflict)
	}
	state.Voting.Votes[actor.UserID][*cmd.CardID] += cmd.Count
	state.UpdatedAt = now
	s.store.Set(ctx, state)
	return nil
}

// card loads a card scoped to the board; callers validate board membership.
func (s *FacilitationService) card(ctx context.Context, cardID uuid.UUID) (domain.Card, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Card{}, domain.Invalid("card_id", "does not exist")
		}
		return domain.Card{}, err
	}
	return card, nil
}

func (s *FacilitationService) spotlight(ctx context.Context, boardID uuid.UUID, cmd FacilitationCommand) (*domain.FacilitationSpotlight, error) {
	if (cmd.CardID == nil) == (cmd.ColumnID == nil) {
		return nil, domain.Invalid("spotlight", "provide exactly one of card_id or column_id")
	}
	if cmd.CardID != nil {
		card, err := s.card(ctx, *cmd.CardID)
		if err != nil {
			return nil, err
		}
		if card.BoardID != boardID {
			return nil, domain.Invalid("card_id", "must belong to this board")
		}
		return &domain.FacilitationSpotlight{CardID: cmd.CardID}, nil
	}
	column, err := s.columns.ColumnByID(ctx, *cmd.ColumnID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.Invalid("column_id", "does not exist")
		}
		return nil, err
	}
	if column.BoardID != boardID {
		return nil, domain.Invalid("column_id", "must belong to this board")
	}
	return &domain.FacilitationSpotlight{ColumnID: cmd.ColumnID}, nil
}

func (s *FacilitationService) state(ctx context.Context, boardID uuid.UUID) domain.FacilitationState {
	state, ok := s.store.Get(ctx, boardID)
	if !ok {
		state = domain.FacilitationState{BoardID: boardID}
	}
	if state.Voting.Votes == nil {
		state.Voting.Votes = make(map[uuid.UUID]map[uuid.UUID]int)
	}
	return state
}

func (s *FacilitationService) publish(ctx context.Context, actor Identity, boardID uuid.UUID, state domain.FacilitationState) {
	if s.publisher == nil {
		return
	}
	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return
	}
	_ = s.publisher.PublishBoard(ctx, BoardEvent{
		V:            1,
		Type:         EventFacilitationUpdated,
		BoardID:      boardID,
		BoardVersion: board.Version,
		ActorID:      actor.UserID,
		At:           s.clock.Now(),
		Data:         map[string]any{"state": state},
	})
}
