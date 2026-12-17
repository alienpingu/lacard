// Package app contains LaCard use cases and the ports they depend on.
package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// UserRepository stores accounts.
type UserRepository interface {
	CreateUser(ctx context.Context, user domain.User) error
	UserByEmail(ctx context.Context, email string) (domain.User, error)
	UserByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	UpdateUser(ctx context.Context, user domain.User) (domain.User, error)
	ListUsers(ctx context.Context, query string, limit int) ([]domain.User, error)
	CountAdmins(ctx context.Context) (int, error)
}

// SessionRepository stores browser sessions.
type SessionRepository interface {
	CreateSession(ctx context.Context, session domain.Session) error
	SessionByTokenHash(ctx context.Context, hash []byte) (domain.Session, domain.User, error)
	DeleteSession(ctx context.Context, id uuid.UUID) error
	DeleteExpiredSessions(ctx context.Context, userID uuid.UUID) error
	DeleteUserSessions(ctx context.Context, userID uuid.UUID) error
}

// APITokenRepository stores personal access tokens.
type APITokenRepository interface {
	CreateAPIToken(ctx context.Context, token domain.APIToken) error
	APITokenByHash(ctx context.Context, hash []byte) (domain.APIToken, domain.User, error)
	ListAPITokens(ctx context.Context, userID uuid.UUID) ([]domain.APIToken, error)
	RevokeAPIToken(ctx context.Context, userID, tokenID uuid.UUID) error
	TouchAPIToken(ctx context.Context, tokenID uuid.UUID) error
}

// BoardRepository stores boards and memberships.
type BoardRepository interface {
	CreateBoard(ctx context.Context, board domain.Board) error
	AddMember(ctx context.Context, membership domain.Membership) (domain.Member, error)
	ListBoards(ctx context.Context, userID uuid.UUID) ([]domain.BoardAccess, error)
	ReorderBoards(ctx context.Context, userID uuid.UUID, boardIDs []uuid.UUID) error
	BoardByID(ctx context.Context, boardID uuid.UUID) (domain.Board, error)
	Role(ctx context.Context, boardID, userID uuid.UUID) (domain.Role, error)
	UpdateBoard(ctx context.Context, boardID uuid.UUID, name string, updatedAt time.Time) (domain.Board, error)
	DeleteBoard(ctx context.Context, boardID uuid.UUID) error
	Members(ctx context.Context, boardID uuid.UUID) ([]domain.Member, error)
	RemoveMember(ctx context.Context, boardID, userID uuid.UUID) error
	LockBoard(ctx context.Context, boardID uuid.UUID) (domain.Board, error)
	BumpVersion(ctx context.Context, boardID uuid.UUID, updatedAt time.Time) error
	UpdateBoardMeetURL(ctx context.Context, boardID uuid.UUID, meetURL string, updatedAt time.Time) (domain.Board, error)
	SetBoardSpace(ctx context.Context, boardID uuid.UUID, spaceID *uuid.UUID, position int64, updatedAt time.Time) error
	ReorderSpaceBoards(ctx context.Context, spaceID uuid.UUID, boardIDs []uuid.UUID, updatedAt time.Time) error
	BoardsBySpace(ctx context.Context, spaceID uuid.UUID) ([]domain.Board, error)
}

// SpaceRepository stores spaces and shared-membership board groups.
type SpaceRepository interface {
	CreateSpace(ctx context.Context, space domain.Space) error
	SpaceByID(ctx context.Context, id uuid.UUID) (domain.Space, error)
	ListSpaces(ctx context.Context, userID uuid.UUID) ([]domain.SpaceAccess, error)
	SpaceRole(ctx context.Context, spaceID, userID uuid.UUID) (domain.Role, error)
	UpdateSpace(ctx context.Context, id uuid.UUID, name string, updatedAt time.Time) (domain.Space, error)
	DeleteSpace(ctx context.Context, id uuid.UUID) error
	AddSpaceMember(ctx context.Context, spaceID, userID uuid.UUID, role domain.Role, at time.Time) (domain.SpaceMember, error)
	UpdateSpaceMemberRole(ctx context.Context, spaceID, userID uuid.UUID, role domain.Role) (domain.SpaceMember, error)
	SpaceMembers(ctx context.Context, spaceID uuid.UUID) ([]domain.SpaceMember, error)
	RemoveSpaceMember(ctx context.Context, spaceID, userID uuid.UUID) error
	CountSpaceBoards(ctx context.Context, spaceID uuid.UUID) (int, error)
}

// BoardInviteRepository stores pending board invitations.
type BoardInviteRepository interface {
	CreateBoardInvite(ctx context.Context, invite domain.BoardInvite) error
	BoardInvitesByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.BoardInvite, error)
	BoardInviteByTokenHash(ctx context.Context, hash []byte) (domain.BoardInvite, error)
	BoardInviteByID(ctx context.Context, id uuid.UUID) (domain.BoardInvite, error)
	RevokeBoardInvite(ctx context.Context, boardID, inviteID uuid.UUID, at time.Time) error
	AcceptBoardInvite(ctx context.Context, inviteID, userID uuid.UUID, at time.Time) error
}

// TxManager runs a function inside a database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// BoardGate reports whether the owner has locked board editing for members.
type BoardGate interface {
	Locked(ctx context.Context, boardID uuid.UUID) (bool, error)
}

// FacilitationStore persists the live facilitation state of a board session.
// The state is intentionally ephemeral: losing it on restart is acceptable.
type FacilitationStore interface {
	Get(ctx context.Context, boardID uuid.UUID) (domain.FacilitationState, bool)
	Set(ctx context.Context, state domain.FacilitationState)
	Delete(ctx context.Context, boardID uuid.UUID)
}

// BoardPrivacy reports whether private mode is active for a board.
type BoardPrivacy interface {
	Private(ctx context.Context, boardID uuid.UUID) bool
} // CardFilter selects cards for search and list endpoints. The repository always
// scopes results to boards the user belongs to.
type CardFilter struct {
	BoardID    *uuid.UUID
	ColumnID   *uuid.UUID
	ParentID   *uuid.UUID
	AssigneeID *uuid.UUID
	TagID      *uuid.UUID
	Query      string
	Done       *bool
	Due        string
	Overdue    bool
	OverdueAt  time.Time
	NoDue      bool
	DueFrom    *time.Time
	DueTo      *time.Time
	TZ         string
	Limit      int
	Offset     int
}

// ColumnRepository stores board columns.
type ColumnRepository interface {
	CreateColumn(ctx context.Context, column domain.Column) error
	ColumnByID(ctx context.Context, id uuid.UUID) (domain.Column, error)
	ListColumns(ctx context.Context, boardID uuid.UUID) ([]domain.Column, error)
	UpdateColumn(ctx context.Context, id uuid.UUID, title string, updatedAt time.Time) (domain.Column, error)
	MoveColumn(ctx context.Context, id uuid.UUID, position int64, updatedAt time.Time) error
	DeleteColumn(ctx context.Context, id uuid.UUID) error
	CountColumnCards(ctx context.Context, id uuid.UUID) (int, error)
	LockColumn(ctx context.Context, id uuid.UUID) (domain.Column, error)
	ColumnPositions(ctx context.Context, boardID, excludeID uuid.UUID) ([]Positioned, error)
	UpdateColumnPositions(ctx context.Context, updates []PositionUpdate, updatedAt time.Time) error
	MaxColumnPosition(ctx context.Context, boardID uuid.UUID) (int64, error)
}

// CardRepository stores cards and answers search queries.
type CardRepository interface {
	CreateCard(ctx context.Context, card domain.Card) error
	CardByID(ctx context.Context, id uuid.UUID) (domain.Card, error)
	LockCard(ctx context.Context, id uuid.UUID) (domain.Card, error)
	CardsByBoard(ctx context.Context, boardID uuid.UUID, limit int) ([]domain.Card, error)
	CountCards(ctx context.Context, boardID uuid.UUID) (int, error)
	ChildCards(ctx context.Context, parentID uuid.UUID) ([]domain.Card, error)
	SearchCards(ctx context.Context, userID uuid.UUID, filter CardFilter) ([]domain.Card, error)
	UpdateCard(ctx context.Context, card domain.Card) (domain.Card, error)
	MoveCard(ctx context.Context, id uuid.UUID, columnID, parentID *uuid.UUID, position int64, updatedAt time.Time) error
	DeleteCard(ctx context.Context, id uuid.UUID) error
	CardPositions(ctx context.Context, columnID, parentID *uuid.UUID, excludeID uuid.UUID) ([]Positioned, error)
	UpdateCardPositions(ctx context.Context, updates []PositionUpdate, updatedAt time.Time) error
	MaxCardPosition(ctx context.Context, columnID, parentID *uuid.UUID) (int64, error)
	CardDepth(ctx context.Context, id uuid.UUID) (int, error)
	CardDescendantSummary(ctx context.Context, id uuid.UUID) (estimate float64, count int, err error)
	BlockingChainContains(ctx context.Context, startID, targetID uuid.UUID) (bool, error)
	CardsBlockedBy(ctx context.Context, blockerID uuid.UUID) ([]domain.Card, error)
}

// ChecklistRepository stores checklist items.
type ChecklistRepository interface {
	ChecklistByCard(ctx context.Context, cardID uuid.UUID) ([]domain.ChecklistItem, error)
	ChecklistByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.ChecklistItem, error)
	CreateChecklistItem(ctx context.Context, item domain.ChecklistItem) error
	ChecklistItemByID(ctx context.Context, id uuid.UUID) (domain.ChecklistItem, error)
	UpdateChecklistItem(ctx context.Context, item domain.ChecklistItem) (domain.ChecklistItem, error)
	DeleteChecklistItem(ctx context.Context, id uuid.UUID) error
	MaxChecklistPosition(ctx context.Context, cardID uuid.UUID) (int64, error)
}

// CommentRepository stores card comments.
type CommentRepository interface {
	CommentsByCard(ctx context.Context, cardID uuid.UUID) ([]domain.Comment, error)
	CommentByID(ctx context.Context, id uuid.UUID) (domain.Comment, error)
	CreateComment(ctx context.Context, comment domain.Comment) error
	UpdateComment(ctx context.Context, comment domain.Comment) (domain.Comment, error)
	DeleteComment(ctx context.Context, id uuid.UUID) error
	CommentCountsByBoard(ctx context.Context, boardID uuid.UUID) (map[uuid.UUID]int, error)
}

// TagRepository stores board tags.
type TagRepository interface {
	TagsByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.Tag, error)
	TagByID(ctx context.Context, id uuid.UUID) (domain.Tag, error)
	CreateTag(ctx context.Context, tag domain.Tag) error
	UpdateTag(ctx context.Context, id uuid.UUID, name, color string) (domain.Tag, error)
	DeleteTag(ctx context.Context, id uuid.UUID) error
}

// CardTagRepository stores card/tag links.
type CardTagRepository interface {
	CardTagsByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.CardTag, error)
	CardTagIDs(ctx context.Context, cardID uuid.UUID) ([]uuid.UUID, error)
	ReplaceCardTags(ctx context.Context, boardID, cardID uuid.UUID, tagIDs []uuid.UUID) error
}

// PasswordHasher hashes and verifies account passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) bool
}

// TokenGenerator creates opaque credentials and hashes them for storage.
type TokenGenerator interface {
	NewSession() (raw string, hash []byte, err error)
	NewAPIToken() (raw string, hash []byte, prefix string, err error)
	Kind(raw string) string
	Hash(raw string) []byte
}

// ChatRepository stores board chat, direct conversations, and read cursors.
type ChatRepository interface {
	BoardMessages(ctx context.Context, boardID uuid.UUID, beforeID *uuid.UUID, limit int) ([]domain.ChatMessage, error)
	CreateBoardMessage(ctx context.Context, message domain.ChatMessage) error
	Conversation(ctx context.Context, id uuid.UUID) (domain.DMConversation, error)
	ConversationBetween(ctx context.Context, userA, userB uuid.UUID) (domain.DMConversation, error)
	CreateConversation(ctx context.Context, conversation domain.DMConversation) error
	ConversationsForUser(ctx context.Context, userID uuid.UUID) ([]domain.DMConversation, error)
	DMMessages(ctx context.Context, conversationID uuid.UUID, beforeID *uuid.UUID, limit int) ([]domain.ChatMessage, error)
	CreateDMMessage(ctx context.Context, message domain.ChatMessage) error
	MarkRead(ctx context.Context, userID uuid.UUID, kind string, conversationID uuid.UUID, at time.Time) error
	LastRead(ctx context.Context, userID uuid.UUID, kind string, conversationID uuid.UUID) (time.Time, error)
	CountUnread(ctx context.Context, userID uuid.UUID, kind string, conversationID uuid.UUID, since time.Time) (int, error)
}

// MemberTagRepository stores board-scoped member tags and assignments.
type MemberTagRepository interface {
	MemberTagsByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.MemberTag, error)
	MemberTagByID(ctx context.Context, id uuid.UUID) (domain.MemberTag, error)
	CreateMemberTag(ctx context.Context, tag domain.MemberTag) error
	UpdateMemberTag(ctx context.Context, id uuid.UUID, name, color string) (domain.MemberTag, error)
	DeleteMemberTag(ctx context.Context, id uuid.UUID) error
	MemberTagAssignmentsByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.MemberTagAssignment, error)
	ReplaceMemberTags(ctx context.Context, boardID, userID uuid.UUID, tagIDs []uuid.UUID) error
}

// NotificationRepository stores per-recipient in-app notifications.
type NotificationRepository interface {
	CreateNotification(ctx context.Context, notification domain.Notification) error
	NotificationsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.Notification, error)
	UnreadNotificationCount(ctx context.Context, userID uuid.UUID) (int, error)
	MarkNotificationRead(ctx context.Context, userID, id uuid.UUID, at time.Time) error
	MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID, at time.Time) error
	NotificationPreferences(ctx context.Context, userID uuid.UUID) (map[string]bool, error)
	SetNotificationPreference(ctx context.Context, userID uuid.UUID, kind string, enabled bool, at time.Time) error
}

// Clock supplies the current time; tests can use a fixed implementation.
type Clock interface {
	Now() time.Time
}

// IDGenerator creates entity identifiers.
type IDGenerator interface {
	New() (uuid.UUID, error)
}
