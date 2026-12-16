package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

const (
	InviteTTL       = 7 * 24 * time.Hour
	inviteTokenKeep = "lacard_inv_"
)

// InviteServiceConfig wires board invitations.
type InviteServiceConfig struct {
	Boards        BoardRepository
	Invites       BoardInviteRepository
	Users         UserRepository
	Sessions      SessionRepository
	Hasher        PasswordHasher
	TokensGen     TokenGenerator
	Tx            TxManager
	IDs           IDGenerator
	Clock         Clock
	Publisher     Publisher
	SessionTTL    time.Duration
	Notifications BoardNotifications
}

// InviteService creates, revokes, previews, and accepts board invites.
type InviteService struct {
	boards        BoardRepository
	invites       BoardInviteRepository
	users         UserRepository
	sessions      SessionRepository
	hasher        PasswordHasher
	tokensGen     TokenGenerator
	tx            TxManager
	ids           IDGenerator
	clock         Clock
	access        Access
	publisher     Publisher
	sessionTTL    time.Duration
	notifications BoardNotifications
}

// NewInviteService validates dependencies.
func NewInviteService(cfg InviteServiceConfig) (*InviteService, error) {
	if cfg.Boards == nil || cfg.Invites == nil || cfg.Users == nil || cfg.Sessions == nil ||
		cfg.Hasher == nil || cfg.TokensGen == nil || cfg.Tx == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("invite service: all dependencies are required")
	}
	if cfg.SessionTTL <= 0 {
		return nil, fmt.Errorf("invite service: session TTL must be positive")
	}
	return &InviteService{
		boards: cfg.Boards, invites: cfg.Invites, users: cfg.Users, sessions: cfg.Sessions,
		hasher: cfg.Hasher, tokensGen: cfg.TokensGen, tx: cfg.Tx, ids: cfg.IDs, clock: cfg.Clock,
		access: NewAccess(cfg.Boards), publisher: cfg.Publisher, sessionTTL: cfg.SessionTTL,
		notifications: cfg.Notifications,
	}, nil
}

// InviteCreated is returned once with the raw token.
type InviteCreated struct {
	Invite domain.BoardInvite
	Token  string
}

// InvitePreview is the public metadata shown on the accept page.
type InvitePreview struct {
	BoardID   uuid.UUID
	BoardName string
	Email     string
	Role      domain.Role
	ExpiresAt time.Time
}

// AcceptInviteCommand accepts an invite as an existing account or creates one.
type AcceptInviteCommand struct {
	DisplayName string
	Password    string
}

func newInviteToken() (string, []byte, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, fmt.Errorf("generate invite token: %w", err)
	}
	raw := inviteTokenKeep + base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	return raw, sum[:], nil
}

func hashInviteToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

// Create creates a pending invite and returns its raw token once.
func (s *InviteService) Create(ctx context.Context, actor Identity, boardID uuid.UUID, email string) (InviteCreated, error) {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return InviteCreated{}, err
	}
	email = domain.NormalizeEmail(email)
	if err := domain.ValidateEmail(email); err != nil {
		return InviteCreated{}, err
	}
	if user, err := s.users.UserByEmail(ctx, email); err == nil {
		if _, roleErr := s.boards.Role(ctx, boardID, user.ID); roleErr == nil {
			return InviteCreated{}, fmt.Errorf("%w: user is already a member", domain.ErrConflict)
		} else if !errors.Is(roleErr, domain.ErrNotFound) {
			return InviteCreated{}, roleErr
		}
	} else if !errors.Is(err, domain.ErrNotFound) {
		return InviteCreated{}, err
	}
	id, err := s.ids.New()
	if err != nil {
		return InviteCreated{}, fmt.Errorf("generate invite id: %w", err)
	}
	now := s.clock.Now()
	raw, hash, err := newInviteToken()
	if err != nil {
		return InviteCreated{}, err
	}
	invite := domain.BoardInvite{
		ID: id, BoardID: boardID, Email: email, Role: domain.RoleMember,
		TokenHash: hash, CreatedBy: actor.UserID, ExpiresAt: now.Add(InviteTTL), CreatedAt: now,
	}
	if err := s.invites.CreateBoardInvite(ctx, invite); err != nil {
		return InviteCreated{}, err
	}
	return InviteCreated{Invite: invite, Token: raw}, nil
}

// List returns invites for a board to its owner.
func (s *InviteService) List(ctx context.Context, actor Identity, boardID uuid.UUID) ([]domain.BoardInvite, error) {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return nil, err
	}
	return s.invites.BoardInvitesByBoard(ctx, boardID)
}

// Revoke invalidates a pending invite.
func (s *InviteService) Revoke(ctx context.Context, actor Identity, boardID, inviteID uuid.UUID) error {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return err
	}
	invite, err := s.invites.BoardInviteByID(ctx, inviteID)
	if err != nil {
		return err
	}
	if invite.BoardID != boardID {
		return domain.ErrNotFound
	}
	return s.invites.RevokeBoardInvite(ctx, boardID, inviteID, s.clock.Now())
}

// Regenerate revokes a pending invite and creates a fresh link for the same email.
func (s *InviteService) Regenerate(ctx context.Context, actor Identity, boardID, inviteID uuid.UUID) (InviteCreated, error) {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return InviteCreated{}, err
	}
	old, err := s.invites.BoardInviteByID(ctx, inviteID)
	if err != nil {
		return InviteCreated{}, err
	}
	if old.BoardID != boardID {
		return InviteCreated{}, domain.ErrNotFound
	}
	now := s.clock.Now()
	if old.AcceptedAt == nil && old.RevokedAt == nil {
		_ = s.invites.RevokeBoardInvite(ctx, boardID, inviteID, now)
	}
	id, err := s.ids.New()
	if err != nil {
		return InviteCreated{}, fmt.Errorf("generate invite id: %w", err)
	}
	raw, hash, err := newInviteToken()
	if err != nil {
		return InviteCreated{}, err
	}
	invite := domain.BoardInvite{
		ID: id, BoardID: boardID, Email: old.Email, Role: old.Role,
		TokenHash: hash, CreatedBy: actor.UserID, ExpiresAt: now.Add(InviteTTL), CreatedAt: now,
	}
	if err := s.invites.CreateBoardInvite(ctx, invite); err != nil {
		return InviteCreated{}, err
	}
	return InviteCreated{Invite: invite, Token: raw}, nil
}

// Preview returns safe metadata for a raw invite token.
func (s *InviteService) Preview(ctx context.Context, rawToken string) (InvitePreview, error) {
	invite, err := s.pendingInvite(ctx, rawToken)
	if err != nil {
		return InvitePreview{}, err
	}
	board, err := s.boards.BoardByID(ctx, invite.BoardID)
	if err != nil {
		return InvitePreview{}, err
	}
	return InvitePreview{
		BoardID: invite.BoardID, BoardName: board.Name,
		Email: invite.Email, Role: invite.Role, ExpiresAt: invite.ExpiresAt,
	}, nil
}

// Accept consumes an invite, creating the account when needed, and starts a session.
func (s *InviteService) Accept(ctx context.Context, rawToken string, cmd AcceptInviteCommand) (SessionResult, error) {
	invite, err := s.pendingInvite(ctx, rawToken)
	if err != nil {
		return SessionResult{}, err
	}
	now := s.clock.Now()
	user, err := s.users.UserByEmail(ctx, invite.Email)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return SessionResult{}, err
	}
	createdUser := false
	if errors.Is(err, domain.ErrNotFound) {
		name := domain.NormalizeDisplayName(cmd.DisplayName)
		if err := domain.ValidateDisplayName(name); err != nil {
			return SessionResult{}, err
		}
		if err := domain.ValidatePassword(cmd.Password); err != nil {
			return SessionResult{}, err
		}
		hash, err := s.hasher.Hash(cmd.Password)
		if err != nil {
			return SessionResult{}, fmt.Errorf("hash password: %w", err)
		}
		id, err := s.ids.New()
		if err != nil {
			return SessionResult{}, fmt.Errorf("generate user id: %w", err)
		}
		user = domain.User{
			ID: id, Email: invite.Email, DisplayName: name, PasswordHash: hash,
			CreatedAt: now, UpdatedAt: now,
		}
		createdUser = true
	} else {
		if !user.Active() || !s.hasher.Verify(user.PasswordHash, cmd.Password) {
			return SessionResult{}, domain.ErrUnauthorized
		}
	}
	if _, err := s.boards.Role(ctx, invite.BoardID, user.ID); err == nil {
		return SessionResult{}, fmt.Errorf("%w: user is already a member", domain.ErrConflict)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return SessionResult{}, err
	}

	sessionID, err := s.ids.New()
	if err != nil {
		return SessionResult{}, fmt.Errorf("generate session id: %w", err)
	}
	rawSession, sessionHash, err := s.tokensGen.NewSession()
	if err != nil {
		return SessionResult{}, err
	}
	session := domain.Session{
		ID: sessionID, UserID: user.ID, TokenHash: sessionHash,
		ExpiresAt: now.Add(s.sessionTTL), CreatedAt: now,
	}

	var board domain.Board
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if createdUser {
			if err := s.users.CreateUser(txCtx, user); err != nil {
				return err
			}
		}
		if _, err := s.boards.AddMember(txCtx, domain.Membership{
			BoardID: invite.BoardID, UserID: user.ID, Role: invite.Role, CreatedAt: now,
		}); err != nil {
			return err
		}
		if err := s.sessions.CreateSession(txCtx, session); err != nil {
			return err
		}
		if err := s.invites.AcceptBoardInvite(txCtx, invite.ID, user.ID, now); err != nil {
			return err
		}
		if err := s.boards.BumpVersion(txCtx, invite.BoardID, now); err != nil {
			return err
		}
		var lookupErr error
		board, lookupErr = s.boards.BoardByID(txCtx, invite.BoardID)
		return lookupErr
	})
	if err != nil {
		return SessionResult{}, err
	}
	if s.publisher != nil {
		_ = s.publisher.PublishBoard(ctx, BoardEvent{
			V: 1, Type: EventBoardMembersUpdated, BoardID: board.ID, BoardVersion: board.Version,
			ActorID: user.ID, At: now, Data: map[string]any{"user_id": user.ID.String()},
		})
	}
	if s.notifications != nil {
		actor := Identity{UserID: user.ID, Email: user.Email, DisplayName: user.DisplayName}
		s.notifications.NotifyBoardAdded(ctx, actor, board.ID, user.ID, board.Name)
	}
	return SessionResult{User: user, SessionToken: rawSession, SessionExpiresAt: session.ExpiresAt}, nil
}

func (s *InviteService) pendingInvite(ctx context.Context, rawToken string) (domain.BoardInvite, error) {
	if rawToken == "" {
		return domain.BoardInvite{}, domain.ErrNotFound
	}
	invite, err := s.invites.BoardInviteByTokenHash(ctx, hashInviteToken(rawToken))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.BoardInvite{}, domain.ErrNotFound
		}
		return domain.BoardInvite{}, err
	}
	if !invite.Pending(s.clock.Now()) {
		return domain.BoardInvite{}, fmt.Errorf("%w: invite is no longer valid", domain.ErrConflict)
	}
	return invite, nil
}
