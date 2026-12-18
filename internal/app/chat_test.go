package app

import (
	"context"
	"errors"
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

type chatSpaces struct {
	SpaceRepository
	spaceID uuid.UUID
	roles   map[uuid.UUID]domain.Role
	members []domain.SpaceMember
}

func (s chatSpaces) SpaceRole(_ context.Context, spaceID, userID uuid.UUID) (domain.Role, error) {
	if spaceID != s.spaceID {
		return "", domain.ErrNotFound
	}
	role, ok := s.roles[userID]
	if !ok {
		return "", domain.ErrNotFound
	}
	return role, nil
}

func (s chatSpaces) SpaceMembers(context.Context, uuid.UUID) ([]domain.SpaceMember, error) {
	return append([]domain.SpaceMember(nil), s.members...), nil
}

type chatRepo struct {
	ChatRepository
	boardMessages []domain.ChatMessage
	spaceMessages []domain.ChatMessage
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

func (r *chatRepo) SpaceMessages(context.Context, uuid.UUID, *uuid.UUID, int) ([]domain.ChatMessage, error) {
	return append([]domain.ChatMessage(nil), r.spaceMessages...), nil
}

func (r *chatRepo) CreateSpaceMessage(_ context.Context, message domain.ChatMessage) error {
	r.created = append(r.created, message)
	r.spaceMessages = append([]domain.ChatMessage{message}, r.spaceMessages...)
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

type chatFixture struct {
	service *ChatService
	repo    *chatRepo
	boardID uuid.UUID
	spaceID uuid.UUID
	aliceID uuid.UUID
	bobID   uuid.UUID
}

func newChatFixture(t *testing.T) chatFixture {
	t.Helper()
	boardID := uuid.New()
	spaceID := uuid.New()
	alice := domain.User{ID: uuid.New(), DisplayName: "Alice", Email: "alice@example.com"}
	bob := domain.User{ID: uuid.New(), DisplayName: "Bob", Email: "bob@example.com"}
	repo := &chatRepo{}
	spaces := chatSpaces{
		spaceID: spaceID,
		roles: map[uuid.UUID]domain.Role{
			alice.ID: domain.RoleOwner,
			bob.ID:   domain.RoleMember,
		},
		members: []domain.SpaceMember{
			{UserID: alice.ID, DisplayName: alice.DisplayName, Email: alice.Email, Role: domain.RoleOwner},
			{UserID: bob.ID, DisplayName: bob.DisplayName, Email: bob.Email, Role: domain.RoleMember},
		},
	}
	service, err := NewChatService(ChatServiceConfig{
		Boards: chatBoards{boardID: boardID, role: domain.RoleMember},
		Spaces: spaces,
		Chats:  repo,
		IDs:    uuidGenerator{},
		Clock:  chatClock(time.Unix(1_800_000_000, 0)),
	})
	if err != nil {
		t.Fatalf("new chat service: %v", err)
	}
	return chatFixture{service: service, repo: repo, boardID: boardID, spaceID: spaceID, aliceID: alice.ID, bobID: bob.ID}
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
	f := newChatFixture(t)
	actor := Identity{UserID: f.aliceID, DisplayName: "Alice", Email: "alice@example.com", Kind: domain.AuthKindSession}

	_, err := f.service.PostBoard(context.Background(), actor, f.boardID, "hello")
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	page, err := f.service.BoardHistory(context.Background(), actor, f.boardID, nil, 50)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(page.Messages) != 1 || page.Messages[0].Body != "hello" {
		t.Fatalf("messages = %#v", page.Messages)
	}
	if _, err := f.service.PostBoard(context.Background(), actor, f.boardID, "   "); err == nil {
		t.Fatal("blank message accepted")
	}
}

func TestSpaceChatPostHistoryAndACL(t *testing.T) {
	f := newChatFixture(t)
	alice := Identity{UserID: f.aliceID, DisplayName: "Alice", Email: "alice@example.com", Kind: domain.AuthKindSession}
	bob := Identity{UserID: f.bobID, DisplayName: "Bob", Email: "bob@example.com", Kind: domain.AuthKindSession}
	stranger := Identity{UserID: uuid.New(), Kind: domain.AuthKindSession}

	if _, err := f.service.PostSpace(context.Background(), alice, f.spaceID, "hello space"); err != nil {
		t.Fatalf("post space: %v", err)
	}
	page, err := f.service.SpaceHistory(context.Background(), bob, f.spaceID, nil, 50)
	if err != nil {
		t.Fatalf("space history: %v", err)
	}
	if len(page.Messages) != 1 || page.Messages[0].Body != "hello space" || page.Messages[0].SpaceID == nil || *page.Messages[0].SpaceID != f.spaceID {
		t.Fatalf("space messages = %#v", page.Messages)
	}
	boardPage, err := f.service.BoardHistory(context.Background(), alice, f.boardID, nil, 50)
	if err != nil {
		t.Fatalf("board history: %v", err)
	}
	if len(boardPage.Messages) != 0 {
		t.Fatalf("space chat leaked into board chat: %#v", boardPage.Messages)
	}

	if _, err := f.service.SpaceHistory(context.Background(), stranger, f.spaceID, nil, 50); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("stranger history error = %v", err)
	}
	if _, err := f.service.PostSpace(context.Background(), stranger, f.spaceID, "nope"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("stranger post error = %v", err)
	}
}

func TestSpaceChatPublishesToMembers(t *testing.T) {
	f := newChatFixture(t)
	publisher := &chatPublisher{}
	f.service.publisher = publisher
	alice := Identity{UserID: f.aliceID, DisplayName: "Alice", Email: "alice@example.com", Kind: domain.AuthKindSession}
	if _, err := f.service.PostSpace(context.Background(), alice, f.spaceID, "hi team"); err != nil {
		t.Fatalf("post space: %v", err)
	}
	if len(publisher.userEvents) != 2 {
		t.Fatalf("user events = %#v", publisher.userEvents)
	}
	seen := map[uuid.UUID]bool{}
	for _, event := range publisher.userEvents {
		if event.Type != EventSpaceChatMessage {
			t.Fatalf("event type = %s", event.Type)
		}
		if event.Data["space_id"] != f.spaceID.String() {
			t.Fatalf("space_id = %#v", event.Data["space_id"])
		}
		seen[event.UserID] = true
	}
	if !seen[f.aliceID] || !seen[f.bobID] {
		t.Fatalf("published users = %#v", seen)
	}
}
