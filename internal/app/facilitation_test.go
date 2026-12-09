package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/adapter/memory"
	"github.com/alienpingu/lacard/internal/domain"
)

type facilitationBoards struct {
	BoardRepository
	board domain.Board
	roles map[uuid.UUID]domain.Role
}

func (f facilitationBoards) BoardByID(_ context.Context, _ uuid.UUID) (domain.Board, error) {
	return f.board, nil
}

func (f facilitationBoards) Role(_ context.Context, _ uuid.UUID, userID uuid.UUID) (domain.Role, error) {
	role, ok := f.roles[userID]
	if !ok {
		return "", domain.ErrNotFound
	}
	return role, nil
}

type facilitationColumns struct {
	ColumnRepository
	column domain.Column
}

func (f facilitationColumns) ColumnByID(_ context.Context, _ uuid.UUID) (domain.Column, error) {
	return f.column, nil
}

type facilitationCards struct {
	CardRepository
	card domain.Card
}

func (f facilitationCards) CardByID(_ context.Context, _ uuid.UUID) (domain.Card, error) {
	return f.card, nil
}

type recordingPublisher struct {
	events []BoardEvent
}

func (p *recordingPublisher) PublishBoard(_ context.Context, event BoardEvent) error {
	p.events = append(p.events, event)
	return nil
}

func (p *recordingPublisher) PublishUser(context.Context, UserEvent) error { return nil }

type fixtureClock func() time.Time

func (f fixtureClock) Now() time.Time { return f() }

type facilitationFixture struct {
	service   *FacilitationService
	publisher *recordingPublisher
	boardID   uuid.UUID
	cardID    uuid.UUID
	ownerID   uuid.UUID
	memberID  uuid.UUID
}

func newFacilitationFixture(t *testing.T) facilitationFixture {
	t.Helper()
	boardID := uuid.New()
	ownerID := uuid.New()
	memberID := uuid.New()
	column := domain.Column{ID: uuid.New(), BoardID: boardID, Title: "Todo"}
	card := domain.Card{ID: uuid.New(), BoardID: boardID, ColumnID: &column.ID, Title: "Card", CreatedBy: ownerID}
	boards := facilitationBoards{
		board: domain.Board{ID: boardID, Name: "Board"},
		roles: map[uuid.UUID]domain.Role{ownerID: domain.RoleOwner, memberID: domain.RoleMember},
	}
	publisher := &recordingPublisher{}
	service, err := NewFacilitationService(FacilitationServiceConfig{
		Boards:    boards,
		Columns:   facilitationColumns{column: column},
		Cards:     facilitationCards{card: card},
		Store:     memory.NewFacilitationStore(),
		Publisher: publisher,
		Clock:     fixtureClock(func() time.Time { return time.Unix(1_800_000_000, 0) }),
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	return facilitationFixture{
		service: service, publisher: publisher, boardID: boardID, cardID: card.ID,
		ownerID: ownerID, memberID: memberID,
	}
}

func TestFacilitationOwnerOnlyControls(t *testing.T) {
	f := newFacilitationFixture(t)
	ctx := context.Background()
	owner := Identity{UserID: f.ownerID, Kind: domain.AuthKindSession}
	member := Identity{UserID: f.memberID, Kind: domain.AuthKindSession}

	if _, err := f.service.Control(ctx, member, f.boardID, FacilitationCommand{Action: FacilitationTimerStart, DurationSeconds: 60}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("member timer.start error = %v, want forbidden", err)
	}

	state, err := f.service.Control(ctx, owner, f.boardID, FacilitationCommand{Action: FacilitationTimerStart, DurationSeconds: 60})
	if err != nil {
		t.Fatalf("owner timer.start: %v", err)
	}
	if !state.Timer.Running || state.Timer.RemainingSeconds(time.Unix(1_800_000_000, 0)) != 60 {
		t.Fatalf("timer state = %#v", state.Timer)
	}
	if len(f.publisher.events) != 1 || f.publisher.events[0].Type != EventFacilitationUpdated {
		t.Fatalf("events = %#v", f.publisher.events)
	}
}

func TestFacilitationVotingBudget(t *testing.T) {
	f := newFacilitationFixture(t)
	ctx := context.Background()
	owner := Identity{UserID: f.ownerID, Kind: domain.AuthKindSession}
	member := Identity{UserID: f.memberID, Kind: domain.AuthKindSession}

	if _, err := f.service.Control(ctx, owner, f.boardID, FacilitationCommand{Action: FacilitationVoteStart, VotesPerMember: 2}); err != nil {
		t.Fatalf("start vote: %v", err)
	}
	cardID := f.cardID
	if _, err := f.service.Control(ctx, member, f.boardID, FacilitationCommand{Action: FacilitationVoteCast, CardID: &cardID, Count: 2}); err != nil {
		t.Fatalf("cast votes: %v", err)
	}
	if _, err := f.service.Control(ctx, member, f.boardID, FacilitationCommand{Action: FacilitationVoteCast, CardID: &cardID, Count: 1}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("over-budget error = %v, want conflict", err)
	}
	state, err := f.service.Get(ctx, member, f.boardID)
	if err != nil {
		t.Fatalf("get state: %v", err)
	}
	if state.Voting.VotesUsed(f.memberID) != 2 {
		t.Fatalf("votes used = %d", state.Voting.VotesUsed(f.memberID))
	}
}

func TestFacilitationLockGate(t *testing.T) {
	f := newFacilitationFixture(t)
	ctx := context.Background()
	owner := Identity{UserID: f.ownerID, Kind: domain.AuthKindSession}
	member := Identity{UserID: f.memberID, Kind: domain.AuthKindSession}

	if _, err := f.service.Control(ctx, owner, f.boardID, FacilitationCommand{Action: FacilitationLock}); err != nil {
		t.Fatalf("lock: %v", err)
	}
	locked, err := f.service.Locked(ctx, f.boardID)
	if err != nil || !locked {
		t.Fatalf("locked = %v, %v", locked, err)
	}
	if _, err := f.service.Control(ctx, owner, f.boardID, FacilitationCommand{Action: FacilitationUnlock}); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if _, err := f.service.Control(ctx, member, f.boardID, FacilitationCommand{Action: FacilitationUnlock}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("member unlock = %v", err)
	}
}
