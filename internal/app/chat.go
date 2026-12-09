package app

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

const (
	defaultChatPageSize = 50
	maxChatPageSize     = 100
)

// ChatServiceConfig wires board chat and direct messages.
type ChatServiceConfig struct {
	Boards    BoardRepository
	Users     UserRepository
	Chats     ChatRepository
	IDs       IDGenerator
	Clock     Clock
	Publisher Publisher
}

// ChatService implements board chat, 1:1 conversations, history, and read cursors.
type ChatService struct {
	boards    BoardRepository
	users     UserRepository
	chats     ChatRepository
	ids       IDGenerator
	clock     Clock
	publisher Publisher
	access    Access
}

// NewChatService validates dependencies.
func NewChatService(cfg ChatServiceConfig) (*ChatService, error) {
	if cfg.Boards == nil || cfg.Users == nil || cfg.Chats == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("chat service: all dependencies are required")
	}
	return &ChatService{
		boards:    cfg.Boards,
		users:     cfg.Users,
		chats:     cfg.Chats,
		ids:       cfg.IDs,
		clock:     cfg.Clock,
		publisher: cfg.Publisher,
		access:    NewAccess(cfg.Boards),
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
		ID:          id,
		BoardID:     &boardID,
		AuthorID:    actor.UserID,
		AuthorName:  actor.DisplayName,
		AuthorEmail: actor.Email,
		Body:        body,
		CreatedAt:   now,
	}
	if err := s.chats.CreateBoardMessage(ctx, message); err != nil {
		return domain.ChatMessage{}, err
	}
	_ = s.chats.MarkRead(ctx, actor.UserID, domain.ChatKindBoard, boardID, now)
	s.publishBoardChat(ctx, actor, boardID, message)
	return message, nil
}

// MarkBoardRead clears the caller's unread count for board chat.
func (s *ChatService) MarkBoardRead(ctx context.Context, actor Identity, boardID uuid.UUID) error {
	if _, err := s.access.Reader(ctx, actor, boardID); err != nil {
		return err
	}
	return s.chats.MarkRead(ctx, actor.UserID, domain.ChatKindBoard, boardID, s.clock.Now())
}

// OpenDMByEmail resolves an existing account by email and opens a conversation.
func (s *ChatService) OpenDMByEmail(ctx context.Context, actor Identity, email string) (domain.DMConversation, error) {
	email = domain.NormalizeEmail(email)
	if err := domain.ValidateEmail(email); err != nil {
		return domain.DMConversation{}, err
	}
	user, err := s.users.UserByEmail(ctx, email)
	if err != nil {
		return domain.DMConversation{}, err
	}
	return s.OpenDM(ctx, actor, user.ID)
}

// OpenDM returns the 1:1 conversation with peer, creating it on first use.
func (s *ChatService) OpenDM(ctx context.Context, actor Identity, peerID uuid.UUID) (domain.DMConversation, error) {
	if !actor.CanWrite() {
		return domain.DMConversation{}, domain.ErrForbidden
	}
	if peerID == actor.UserID {
		return domain.DMConversation{}, domain.Invalid("user_id", "cannot start a conversation with yourself")
	}
	peer, err := s.users.UserByID(ctx, peerID)
	if err != nil {
		return domain.DMConversation{}, err
	}
	conversation, err := s.chats.ConversationBetween(ctx, actor.UserID, peerID)
	if err == nil {
		conversation.PeerID = peer.ID
		conversation.PeerName = peer.DisplayName
		conversation.PeerEmail = peer.Email
		return conversation, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.DMConversation{}, err
	}

	id, err := s.ids.New()
	if err != nil {
		return domain.DMConversation{}, fmt.Errorf("generate conversation id: %w", err)
	}
	now := s.clock.Now()
	userA, userB := actor.UserID, peer.ID
	if userA.String() > userB.String() {
		userA, userB = userB, userA
	}
	conversation = domain.DMConversation{
		ID:        id,
		UserA:     userA,
		UserB:     userB,
		PeerID:    peer.ID,
		PeerName:  peer.DisplayName,
		PeerEmail: peer.Email,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.chats.CreateConversation(ctx, conversation); err != nil {
		// A concurrent first message may have created the pair already.
		existing, lookupErr := s.chats.ConversationBetween(ctx, actor.UserID, peerID)
		if lookupErr == nil {
			existing.PeerID = peer.ID
			existing.PeerName = peer.DisplayName
			existing.PeerEmail = peer.Email
			return existing, nil
		}
		return domain.DMConversation{}, err
	}
	return conversation, nil
}

// ListDMs returns the caller's direct conversations, newest activity first.
func (s *ChatService) ListDMs(ctx context.Context, actor Identity) ([]domain.DMConversation, error) {
	if !actor.CanRead() {
		return nil, domain.ErrForbidden
	}
	conversations, err := s.chats.ConversationsForUser(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(conversations, func(i, j int) bool {
		return conversations[i].UpdatedAt.After(conversations[j].UpdatedAt)
	})
	return conversations, nil
}

// DMHistory returns a page of messages in one conversation.
func (s *ChatService) DMHistory(ctx context.Context, actor Identity, conversationID uuid.UUID, beforeID *uuid.UUID, limit int) (ChatPage, error) {
	conversation, err := s.conversationFor(ctx, actor, conversationID)
	if err != nil {
		return ChatPage{}, err
	}
	limit = normalizeChatLimit(limit)
	messages, err := s.chats.DMMessages(ctx, conversation.ID, beforeID, limit+1)
	if err != nil {
		return ChatPage{}, err
	}
	page, hasMore := reverseChatPage(messages, limit)

	lastRead, err := s.chats.LastRead(ctx, actor.UserID, domain.ChatKindDM, conversation.ID)
	if err != nil {
		return ChatPage{}, err
	}
	unread, err := s.chats.CountUnread(ctx, actor.UserID, domain.ChatKindDM, conversation.ID, lastRead)
	if err != nil {
		return ChatPage{}, err
	}
	return ChatPage{Messages: page, HasMore: hasMore, Unread: unread}, nil
}

// PostDM appends a plain-text direct message.
func (s *ChatService) PostDM(ctx context.Context, actor Identity, conversationID uuid.UUID, body string) (domain.ChatMessage, error) {
	conversation, err := s.conversationFor(ctx, actor, conversationID)
	if err != nil {
		return domain.ChatMessage{}, err
	}
	if !actor.CanWrite() {
		return domain.ChatMessage{}, domain.ErrForbidden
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
		ID:             id,
		ConversationID: &conversation.ID,
		AuthorID:       actor.UserID,
		AuthorName:     actor.DisplayName,
		AuthorEmail:    actor.Email,
		Body:           body,
		CreatedAt:      now,
	}
	if err := s.chats.CreateDMMessage(ctx, message); err != nil {
		return domain.ChatMessage{}, err
	}
	_ = s.chats.MarkRead(ctx, actor.UserID, domain.ChatKindDM, conversation.ID, now)
	s.publishDM(ctx, actor, conversation, message)
	return message, nil
}

// MarkDMRead clears the caller's unread count for one conversation.
func (s *ChatService) MarkDMRead(ctx context.Context, actor Identity, conversationID uuid.UUID) error {
	conversation, err := s.conversationFor(ctx, actor, conversationID)
	if err != nil {
		return err
	}
	return s.chats.MarkRead(ctx, actor.UserID, domain.ChatKindDM, conversation.ID, s.clock.Now())
}

func (s *ChatService) conversationFor(ctx context.Context, actor Identity, conversationID uuid.UUID) (domain.DMConversation, error) {
	if !actor.CanRead() {
		return domain.DMConversation{}, domain.ErrForbidden
	}
	conversation, err := s.chats.Conversation(ctx, conversationID)
	if err != nil {
		return domain.DMConversation{}, err
	}
	if !conversation.Includes(actor.UserID) {
		// Do not reveal the existence of another user's conversation.
		return domain.DMConversation{}, domain.ErrForbidden
	}
	return conversation, nil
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

func (s *ChatService) publishDM(ctx context.Context, actor Identity, conversation domain.DMConversation, message domain.ChatMessage) {
	if s.publisher == nil {
		return
	}
	recipient := conversation.UserA
	if recipient == actor.UserID {
		recipient = conversation.UserB
	}
	_ = s.publisher.PublishUser(ctx, UserEvent{
		V:       1,
		Type:    EventDMMessage,
		UserID:  recipient,
		ActorID: actor.UserID,
		At:      s.clock.Now(),
		Data: map[string]any{
			"conversation_id": conversation.ID.String(),
			"message":         message,
		},
	})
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
