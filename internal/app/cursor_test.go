package app

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

type cursorBoards struct {
	BoardRepository
	board domain.Board
	role  domain.Role
}

func (f cursorBoards) BoardByID(_ context.Context, _ uuid.UUID) (domain.Board, error) {
	return f.board, nil
}

func (f cursorBoards) Role(_ context.Context, _ uuid.UUID, _ uuid.UUID) (domain.Role, error) {
	if f.role == "" {
		return "", domain.ErrNotFound
	}
	return f.role, nil
}

type cursorPrivacy bool

func (p cursorPrivacy) Private(context.Context, uuid.UUID) bool { return bool(p) }

func TestCursorPublishClampsAndBroadcasts(t *testing.T) {
	boardID := uuid.New()
	publisher := &recordingPublisher{}
	service, err := NewCursorService(CursorServiceConfig{
		Boards:    cursorBoards{board: domain.Board{ID: boardID}, role: domain.RoleMember},
		Clock:     fixtureClock(func() time.Time { return time.Unix(1_800_000_000, 0) }),
		Publisher: publisher,
	})
	if err != nil {
		t.Fatalf("new cursor service: %v", err)
	}
	actor := Identity{UserID: uuid.New(), DisplayName: "Alice", Kind: domain.AuthKindSession}
	if err := service.Publish(context.Background(), actor, boardID, 2.5, -1); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if len(publisher.events) != 1 || publisher.events[0].Type != EventCursorMoved {
		t.Fatalf("events = %#v", publisher.events)
	}
	data := publisher.events[0].Data
	if data["x"] != float64(1) || data["y"] != float64(0) {
		t.Fatalf("clamped cursor = %#v", data)
	}
}

func TestCursorPublishRequiresMembership(t *testing.T) {
	boardID := uuid.New()
	service, err := NewCursorService(CursorServiceConfig{
		Boards: cursorBoards{board: domain.Board{ID: boardID}},
		Clock:  fixtureClock(func() time.Time { return time.Now() }),
	})
	if err != nil {
		t.Fatalf("new cursor service: %v", err)
	}
	actor := Identity{UserID: uuid.New(), Kind: domain.AuthKindSession}
	if err := service.Publish(context.Background(), actor, boardID, 0.5, 0.5); err == nil {
		t.Fatal("non-member cursor publish succeeded")
	}
}

func TestCursorPrivateModeSuppressesDelivery(t *testing.T) {
	boardID := uuid.New()
	publisher := &recordingPublisher{}
	service, err := NewCursorService(CursorServiceConfig{
		Boards:    cursorBoards{board: domain.Board{ID: boardID}, role: domain.RoleMember},
		Clock:     fixtureClock(func() time.Time { return time.Now() }),
		Publisher: publisher,
		Privacy:   cursorPrivacy(true),
	})
	if err != nil {
		t.Fatalf("new cursor service: %v", err)
	}
	actor := Identity{UserID: uuid.New(), Kind: domain.AuthKindSession}
	if err := service.Publish(context.Background(), actor, boardID, 0.5, 0.5); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if len(publisher.events) != 0 {
		t.Fatalf("private mode published %#v", publisher.events)
	}
}
