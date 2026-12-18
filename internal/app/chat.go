package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

const (
	defaultChatPageSize = 50
	maxChatPageSize     = 100
)

// ChatServiceConfig wires board and space chat.
type ChatServiceConfig struct {
	Boards        BoardRepository
	Spaces        SpaceRepository
	Chats         ChatRepository
	IDs           IDGenerator
	Clock         Clock
	Publisher     Publisher
	Notifications ChatNotifications
}

// ChatService implements board and space chat history, unread state, and posting.
type ChatService struct {
	boards        BoardRepository
	spaces        SpaceRepository
	chats         ChatRepository
	ids           IDGenerator
	clock         Clock
	publisher     Publisher
	notifications ChatNotifications
	access        Access
}

// NewChatService validates dependencies.
func NewChatService(cfg ChatServiceConfig) (*ChatService, error) {
	if cfg.Boards == nil || cfg.Spaces == nil || cfg.Chats == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("chat service: all dependencies are required")
	}
	return &ChatService{
		boards:        cfg.Boards,
		spaces:        cfg.Spaces,
		chats:         cfg.Chats,
		ids:           cfg.IDs,
		clock:         cfg.Clock,
		publisher:     cfg.Publisher,
		notifications: cfg.Notifications,
		access:        NewAccess(cfg.Boards),
	}, nil
}

// ChatPage is a page of messages in ascending order plus unread context.
type ChatPage struct {
	Messages []domain.ChatMessage
	HasMore  bool
	Unread   int
}

// BoardHistory returns a page of board chat messages.
func (s *ChatService) BoardHistory(ctx context.Context, actor Identity, boardID uuid.UUID, beforeID *uuid.UUID, limit int) (ChatPage, error) {
	if _, err := s.access.Reader(ctx, actor, boardID); err != nil {
		return ChatPage{}, err
	}
	limit = normalizeChatLimit(limit)
	messages, err := s.chats.BoardMessages(ctx, boardID, beforeID, limit+1)
	if err != nil {
		return ChatPage{}, err
	}
	page, hasMore := reverseChatPage(messages, limit)

	lastRead, err := s.chats.LastRead(ctx, actor.UserID, domain.ChatKindBoard, boardID)
	if err != nil {
		return ChatPage{}, err
	}
	unread, err := s.chats.CountUnread(ctx, actor.UserID, domain.ChatKindBoard, boardID, lastRead)
	if err != nil {
		return ChatPage{}, err
	}
	return ChatPage{Messages: page, HasMore: hasMore, Unread: unread}, nil
}

// PostBoard appends a plain-text message to board chat.
func (s *ChatService) PostBoard(ctx context.Context, actor Identity, boardID uuid.UUID, body string) (domain.ChatMessage, error) {
	if _, err := s.access.Writer(ctx, actor, boardID); err != nil {
		return domain.ChatMessage{}, err
	}
	body = domain.NormalizeChatBody(body)
	if err := domain.ValidateChatBody(body); err != nil {
		return domain.ChatMessage{}, err
	}
	id, err := s.ids.New()
	if err != nil {
		return domain.ChatMessage{}, fmt.Errorf("generate message id: %w", err)
	}
	now := s.clock.Now()
	message := domain.ChatMessage{
		ID:              id,
		BoardID:         &boardID,
		AuthorID:        actor.UserID,
		AuthorName:      actor.DisplayName,
		AuthorEmail:     actor.Email,
		AuthorAvatarURL: actor.AvatarURL,
		Body:            body,
		CreatedAt:       now,
	}
	if err := s.chats.CreateBoardMessage(ctx, message); err != nil {
		return domain.ChatMessage{}, err
	}
	_ = s.chats.MarkRead(ctx, actor.UserID, domain.ChatKindBoard, boardID, now)
	s.publishBoardChat(ctx, actor, boardID, message)
	s.notifyBoardChat(ctx, actor, boardID, body)
	return message, nil
}

// MarkBoardRead clears the caller's unread count for board chat.
func (s *ChatService) MarkBoardRead(ctx context.Context, actor Identity, boardID uuid.UUID) error {
	if _, err := s.access.Reader(ctx, actor, boardID); err != nil {
		return err
	}
	return s.chats.MarkRead(ctx, actor.UserID, domain.ChatKindBoard, boardID, s.clock.Now())
}

func (s *ChatService) spaceRole(ctx context.Context, actor Identity, spaceID uuid.UUID, write bool) error {
	if write {
		if !actor.CanWrite() {
			return domain.ErrForbidden
		}
	} else if !actor.CanRead() {
		return domain.ErrForbidden
	}
	if _, err := s.spaces.SpaceRole(ctx, spaceID, actor.UserID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrForbidden
		}
		return err
	}
	return nil
}

// SpaceHistory returns a page of space chat messages.
func (s *ChatService) SpaceHistory(ctx context.Context, actor Identity, spaceID uuid.UUID, beforeID *uuid.UUID, limit int) (ChatPage, error) {
	if err := s.spaceRole(ctx, actor, spaceID, false); err != nil {
		return ChatPage{}, err
	}
	limit = normalizeChatLimit(limit)
	messages, err := s.chats.SpaceMessages(ctx, spaceID, beforeID, limit+1)
	if err != nil {
		return ChatPage{}, err
	}
	page, hasMore := reverseChatPage(messages, limit)
	lastRead, err := s.chats.LastRead(ctx, actor.UserID, domain.ChatKindSpace, spaceID)
	if err != nil {
		return ChatPage{}, err
	}
	unread, err := s.chats.CountUnread(ctx, actor.UserID, domain.ChatKindSpace, spaceID, lastRead)
	if err != nil {
		return ChatPage{}, err
	}
	return ChatPage{Messages: page, HasMore: hasMore, Unread: unread}, nil
}

// PostSpace appends a plain-text message to space chat.
func (s *ChatService) PostSpace(ctx context.Context, actor Identity, spaceID uuid.UUID, body string) (domain.ChatMessage, error) {
	if err := s.spaceRole(ctx, actor, spaceID, true); err != nil {
		return domain.ChatMessage{}, err
	}
	body = domain.NormalizeChatBody(body)
	if err := domain.ValidateChatBody(body); err != nil {
		return domain.ChatMessage{}, err
	}
	id, err := s.ids.New()
	if err != nil {
		return domain.ChatMessage{}, fmt.Errorf("generate message id: %w", err)
	}
	now := s.clock.Now()
	message := domain.ChatMessage{
		ID:              id,
		SpaceID:         &spaceID,
		AuthorID:        actor.UserID,
		AuthorName:      actor.DisplayName,
		AuthorEmail:     actor.Email,
		AuthorAvatarURL: actor.AvatarURL,
		Body:            body,
		CreatedAt:       now,
	}
	if err := s.chats.CreateSpaceMessage(ctx, message); err != nil {
		return domain.ChatMessage{}, err
	}
	_ = s.chats.MarkRead(ctx, actor.UserID, domain.ChatKindSpace, spaceID, now)
	s.publishSpaceChat(ctx, actor, spaceID, message)
	s.notifySpaceChat(ctx, actor, spaceID, body)
	return message, nil
}

// MarkSpaceRead clears the caller's unread count for space chat.
func (s *ChatService) MarkSpaceRead(ctx context.Context, actor Identity, spaceID uuid.UUID) error {
	if err := s.spaceRole(ctx, actor, spaceID, false); err != nil {
		return err
	}
	return s.chats.MarkRead(ctx, actor.UserID, domain.ChatKindSpace, spaceID, s.clock.Now())
}

func (s *ChatService) publishSpaceChat(ctx context.Context, actor Identity, spaceID uuid.UUID, message domain.ChatMessage) {
	if s.publisher == nil {
		return
	}
	members, err := s.spaces.SpaceMembers(ctx, spaceID)
	if err != nil {
		return
	}
	for _, member := range members {
		_ = s.publisher.PublishUser(ctx, UserEvent{
			V:       1,
			Type:    EventSpaceChatMessage,
			UserID:  member.UserID,
			ActorID: actor.UserID,
			At:      s.clock.Now(),
			Data: map[string]any{
				"space_id": spaceID.String(),
				"message":  message,
			},
		})
	}
}

func (s *ChatService) publishBoardChat(ctx context.Context, actor Identity, boardID uuid.UUID, message domain.ChatMessage) {
	if s.publisher == nil {
		return
	}
	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return
	}
	_ = s.publisher.PublishBoard(ctx, BoardEvent{
		V:            1,
		Type:         EventChatMessage,
		BoardID:      boardID,
		BoardVersion: board.Version,
		ActorID:      actor.UserID,
		At:           s.clock.Now(),
		Data:         map[string]any{"message": message},
	})
}

func (s *ChatService) notifyBoardChat(ctx context.Context, actor Identity, boardID uuid.UUID, body string) {
	if s.notifications == nil {
		return
	}
	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return
	}
	members, err := s.boards.Members(ctx, boardID)
	if err != nil {
		return
	}
	recipients := make([]uuid.UUID, 0, len(members))
	for _, member := range members {
		recipients = append(recipients, member.UserID)
	}
	s.notifications.NotifyBoardChat(ctx, actor, boardID, board.Name, recipients, domain.ExtractMentions(body), body)
}

func (s *ChatService) notifySpaceChat(ctx context.Context, actor Identity, spaceID uuid.UUID, body string) {
	if s.notifications == nil {
		return
	}
	space, err := s.spaces.SpaceByID(ctx, spaceID)
	if err != nil {
		return
	}
	members, err := s.spaces.SpaceMembers(ctx, spaceID)
	if err != nil {
		return
	}
	recipients := make([]uuid.UUID, 0, len(members))
	for _, member := range members {
		recipients = append(recipients, member.UserID)
	}
	s.notifications.NotifySpaceChat(ctx, actor, spaceID, space.Name, recipients, domain.ExtractMentions(body), body)
}

func normalizeChatLimit(limit int) int {
	if limit <= 0 {
		return defaultChatPageSize
	}
	if limit > maxChatPageSize {
		return maxChatPageSize
	}
	return limit
}

// reverseChatPage converts a newest-first page with one extra row into an
// ascending page and reports whether older messages remain.
func reverseChatPage(messages []domain.ChatMessage, limit int) ([]domain.ChatMessage, bool) {
	hasMore := false
	if len(messages) > limit {
		hasMore = true
		messages = messages[:limit]
	}
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
	return messages, hasMore
}
