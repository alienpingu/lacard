package app

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

type chatClock time.Time

func (c chatClock) Now() time.Time { return time.Time(c) }

type chatBoards struct {
	BoardRepository
	boardID uuid.UUID
	role    domain.Role
}

func (b chatBoards) BoardByID(context.Context, uuid.UUID) (domain.Board, error) {
	return domain.Board{ID: b.boardID}, nil
}

func (b chatBoards) Role(context.Context, uuid.UUID, uuid.UUID) (domain.Role, error) {
	if b.role == "" {
		return "", domain.ErrNotFound
	}
	return b.role, nil
}

type chatRepo struct {
	ChatRepository
	boardMessages []domain.ChatMessage
	lastRead      map[string]time.Time
	created       []domain.ChatMessage
}

func (r *chatRepo) BoardMessages(context.Context, uuid.UUID, *uuid.UUID, int) ([]domain.ChatMessage, error) {
	return append([]domain.ChatMessage(nil), r.boardMessages...), nil
}

func (r *chatRepo) CreateBoardMessage(_ context.Context, message domain.ChatMessage) error {
	r.created = append(r.created, message)
	r.boardMessages = append([]domain.ChatMessage{message}, r.boardMessages...)
	return nil
}

func (r *chatRepo) MarkRead(_ context.Context, userID uuid.UUID, kind string, conversationID uuid.UUID, at time.Time) error {
	if r.lastRead == nil {
		r.lastRead = make(map[string]time.Time)
	}
	r.lastRead[kind+":"+conversationID.String()+":"+userID.String()] = at
	return nil
}

func (r *chatRepo) LastRead(_ context.Context, userID uuid.UUID, kind string, conversationID uuid.UUID) (time.Time, error) {
	return r.lastRead[kind+":"+conversationID.String()+":"+userID.String()], nil
}

func (r *chatRepo) CountUnread(context.Context, uuid.UUID, string, uuid.UUID, time.Time) (int, error) {
	return 0, nil
}

func newChatFixture(t *testing.T) (*ChatService, *chatRepo, uuid.UUID, uuid.UUID) {
	t.Helper()
	boardID := uuid.New()
	alice := domain.User{ID: uuid.New(), DisplayName: "Alice", Email: "alice@example.com"}
	repo := &chatRepo{}
	service, err := NewChatService(ChatServiceConfig{
		Boards: chatBoards{boardID: boardID, role: domain.RoleMember},
		Chats:  repo,
		IDs:    uuidGenerator{},
		Clock:  chatClock(time.Unix(1_800_000_000, 0)),
	})
	if err != nil {
		t.Fatalf("new chat service: %v", err)
	}
	return service, repo, boardID, alice.ID
}

type uuidGenerator struct{}

func (uuidGenerator) New() (uuid.UUID, error) { return uuid.New(), nil }

type chatPublisher struct {
	boardEvents []BoardEvent
	userEvents  []UserEvent
}

func (p *chatPublisher) PublishBoard(_ context.Context, event BoardEvent) error {
	p.boardEvents = append(p.boardEvents, event)
	return nil
}

func (p *chatPublisher) PublishUser(_ context.Context, event UserEvent) error {
	p.userEvents = append(p.userEvents, event)
	return nil
}

func TestBoardChatPostAndHistoryOrder(t *testing.T) {
	service, _, boardID, aliceID := newChatFixture(t)
	actor := Identity{UserID: aliceID, DisplayName: "Alice", Email: "alice@example.com", Kind: domain.AuthKindSession}

	_, err := service.PostBoard(context.Background(), actor, boardID, "hello")
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	page, err := service.BoardHistory(context.Background(), actor, boardID, nil, 50)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(page.Messages) != 1 || page.Messages[0].Body != "hello" {
		t.Fatalf("messages = %#v", page.Messages)
	}
	if _, err := service.PostBoard(context.Background(), actor, boardID, "   "); err == nil {
		t.Fatal("blank message accepted")
	}
}
