package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// BoardServiceConfig wires the board use cases.
type BoardServiceConfig struct {
	Boards    BoardRepository
	Users     UserRepository
	Tx        TxManager
	IDs       IDGenerator
	Clock     Clock
	Publisher Publisher
	// Facilitation is optional; when set, deleting a board clears its live
	// facilitation session state.
	Facilitation FacilitationStore
	// Notifications receives membership events; nil disables them.
	Notifications BoardNotifications
}

// BoardService implements board lifecycle and membership.
type BoardService struct {
	boards        BoardRepository
	users         UserRepository
	tx            TxManager
	ids           IDGenerator
	clock         Clock
	access        Access
	publisher     Publisher
	facilitation  FacilitationStore
	notifications BoardNotifications
}

// BoardView is a board, the caller's role, and its members.
type BoardView struct {
	Board   domain.Board
	Role    domain.Role
	Members []domain.Member
}

// NewBoardService validates dependencies.
func NewBoardService(cfg BoardServiceConfig) (*BoardService, error) {
	if cfg.Boards == nil || cfg.Users == nil || cfg.Tx == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("board service: all dependencies are required")
	}
	return &BoardService{
		boards:        cfg.Boards,
		users:         cfg.Users,
		tx:            cfg.Tx,
		ids:           cfg.IDs,
		clock:         cfg.Clock,
		access:        NewAccess(cfg.Boards),
		publisher:     cfg.Publisher,
		facilitation:  cfg.Facilitation,
		notifications: cfg.Notifications,
	}, nil
}

func (s *BoardService) publishBoardEvent(ctx context.Context, actor Identity, board domain.Board, eventType string, data map[string]any) {
	if s.publisher == nil {
		return
	}
	_ = s.publisher.PublishBoard(ctx, BoardEvent{
		V:            1,
		Type:         eventType,
		BoardID:      board.ID,
		BoardVersion: board.Version,
		ActorID:      actor.UserID,
		At:           s.clock.Now(),
		Data:         data,
	})
}

// Create makes a board and its owner membership in one transaction.
func (s *BoardService) Create(ctx context.Context, actor Identity, name string) (domain.Board, error) {
	if !actor.CanWrite() {
		return domain.Board{}, domain.ErrForbidden
	}

	name = domain.NormalizeBoardName(name)
	if err := domain.ValidateBoardName(name); err != nil {
		return domain.Board{}, err
	}

	boardID, err := s.ids.New()
	if err != nil {
		return domain.Board{}, fmt.Errorf("generate board id: %w", err)
	}

	now := s.clock.Now()
	board := domain.Board{
		ID:        boardID,
		Name:      name,
		Version:   0,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.boards.CreateBoard(txCtx, board); err != nil {
			return err
		}
		_, err := s.boards.AddMember(txCtx, domain.Membership{
			BoardID:   board.ID,
			UserID:    actor.UserID,
			Role:      domain.RoleOwner,
			CreatedAt: now,
		})
		return err
	})
	if err != nil {
		return domain.Board{}, err
	}

	return board, nil
}

// List returns the boards visible to the caller.
func (s *BoardService) List(ctx context.Context, actor Identity) ([]domain.BoardAccess, error) {
	if !actor.CanRead() {
		return nil, domain.ErrForbidden
	}
	return s.boards.ListBoards(ctx, actor.UserID)
}

// Get returns a board with members. Any member may read it.
func (s *BoardService) Get(ctx context.Context, actor Identity, boardID uuid.UUID) (BoardView, error) {
	role, err := s.access.Reader(ctx, actor, boardID)
	if err != nil {
		return BoardView{}, err
	}

	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return BoardView{}, err
	}
	members, err := s.boards.Members(ctx, boardID)
	if err != nil {
		return BoardView{}, err
	}

	return BoardView{Board: board, Role: role, Members: members}, nil
}

// Rename changes a board name. Only the owner may do this.
func (s *BoardService) Rename(ctx context.Context, actor Identity, boardID uuid.UUID, name string) (domain.Board, error) {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return domain.Board{}, err
	}

	name = domain.NormalizeBoardName(name)
	if err := domain.ValidateBoardName(name); err != nil {
		return domain.Board{}, err
	}

	board, err := s.boards.UpdateBoard(ctx, boardID, name, s.clock.Now())
	if err != nil {
		return domain.Board{}, err
	}
	s.publishBoardEvent(ctx, actor, board, EventBoardUpdated, map[string]any{"name": board.Name})
	return board, nil
}

// Delete removes a board and everything that cascades from it. Owner only.
func (s *BoardService) Delete(ctx context.Context, actor Identity, boardID uuid.UUID) error {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return err
	}
	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return err
	}
	if err := s.boards.DeleteBoard(ctx, boardID); err != nil {
		return err
	}
	if s.facilitation != nil {
		s.facilitation.Delete(ctx, boardID)
	}
	s.publishBoardEvent(ctx, actor, board, EventBoardDeleted, nil)
	return nil
}

// AddMember adds an existing user to a board. Owner only.
func (s *BoardService) AddMember(ctx context.Context, actor Identity, boardID uuid.UUID, email string, role domain.Role) (domain.Member, error) {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return domain.Member{}, err
	}

	if role == "" {
		role = domain.RoleMember
	}
	if role != domain.RoleMember {
		return domain.Member{}, domain.Invalid("role", "only member can be added; transfer of ownership is not supported")
	}

	email = domain.NormalizeEmail(email)
	if err := domain.ValidateEmail(email); err != nil {
		return domain.Member{}, err
	}

	user, err := s.users.UserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Member{}, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return domain.Member{}, err
	}

	if _, err := s.boards.Role(ctx, boardID, user.ID); err == nil {
		return domain.Member{}, fmt.Errorf("%w: user is already a member", domain.ErrConflict)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return domain.Member{}, err
	}

	now := s.clock.Now()
	var member domain.Member
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		created, err := s.boards.AddMember(txCtx, domain.Membership{
			BoardID:   boardID,
			UserID:    user.ID,
			Role:      role,
			CreatedAt: now,
		})
		if err != nil {
			return err
		}
		member = created
		return s.boards.BumpVersion(txCtx, boardID, now)
	})
	if err != nil {
		return domain.Member{}, err
	}
	if board, err := s.boards.BoardByID(ctx, boardID); err == nil {
		s.publishBoardEvent(ctx, actor, board, EventBoardMembersUpdated, map[string]any{
			"user_id": member.UserID.String(),
		})
		if s.notifications != nil {
			s.notifications.NotifyBoardAdded(ctx, actor, boardID, member.UserID, board.Name)
		}
	}
	return member, nil
}

// RemoveMember removes a non-owner member. Owners cannot remove themselves.
func (s *BoardService) RemoveMember(ctx context.Context, actor Identity, boardID, userID uuid.UUID) error {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return err
	}
	if userID == actor.UserID {
		return domain.Invalid("user_id", "owners cannot remove themselves")
	}

	now := s.clock.Now()
	err := s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.boards.RemoveMember(txCtx, boardID, userID); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, boardID, now)
	})
	if err != nil {
		return err
	}
	if board, err := s.boards.BoardByID(ctx, boardID); err == nil {
		s.publishBoardEvent(ctx, actor, board, EventBoardMembersUpdated, map[string]any{
			"user_id": userID.String(),
		})
	}
	return nil
}
