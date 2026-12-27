package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// BoardServiceConfig wires the board use cases.
type BoardServiceConfig struct {
	Boards    BoardRepository
	Spaces    SpaceRepository
	Users     UserRepository
	Tx        TxManager
	IDs       IDGenerator
	Clock     Clock
	Publisher Publisher
	// Notifications receives membership events; nil disables them.
	Notifications BoardNotifications
}

// BoardService implements board lifecycle and membership.
type BoardService struct {
	boards        BoardRepository
	spaces        SpaceRepository
	users         UserRepository
	tx            TxManager
	ids           IDGenerator
	clock         Clock
	access        Access
	publisher     Publisher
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
		spaces:        cfg.Spaces,
		users:         cfg.Users,
		tx:            cfg.Tx,
		ids:           cfg.IDs,
		clock:         cfg.Clock,
		access:        NewAccess(cfg.Boards),
		publisher:     cfg.Publisher,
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

// Create makes a standalone board and its owner membership in one transaction.
func (s *BoardService) Create(ctx context.Context, actor Identity, name string) (domain.Board, error) {
	return s.CreateWithSpace(ctx, actor, name, nil)
}

// CreateWithSpace makes a board, optionally inside a space owned by the caller.
func (s *BoardService) CreateWithSpace(ctx context.Context, actor Identity, name string, spaceID *uuid.UUID) (domain.Board, error) {
	if !actor.CanWrite() {
		return domain.Board{}, domain.ErrForbidden
	}

	name = domain.NormalizeBoardName(name)
	if err := domain.ValidateBoardName(name); err != nil {
		return domain.Board{}, err
	}
	var spacePosition int64
	if spaceID != nil {
		if s.spaces == nil {
			return domain.Board{}, domain.Invalid("space_id", "spaces are not available")
		}
		role, err := s.spaces.SpaceRole(ctx, *spaceID, actor.UserID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.Board{}, domain.ErrForbidden
			}
			return domain.Board{}, err
		}
		if !role.CanManage() {
			return domain.Board{}, domain.ErrForbidden
		}
		existing, err := s.boards.BoardsBySpace(ctx, *spaceID)
		if err != nil {
			return domain.Board{}, err
		}
		spacePosition = int64(len(existing)+1) * 1024
	}

	boardID, err := s.ids.New()
	if err != nil {
		return domain.Board{}, fmt.Errorf("generate board id: %w", err)
	}

	now := s.clock.Now()
	board := domain.Board{
		ID:            boardID,
		Name:          name,
		Version:       0,
		SpaceID:       spaceID,
		SpacePosition: spacePosition,
		CreatedAt:     now,
		UpdatedAt:     now,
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

// Reorder stores the caller's sidebar order. Every id must be a board the
// caller belongs to; unknown ids are rejected so a stale client cannot move
// boards it does not see.
func (s *BoardService) Reorder(ctx context.Context, actor Identity, boardIDs []uuid.UUID) error {
	if !actor.CanRead() {
		return domain.ErrForbidden
	}
	if len(boardIDs) == 0 {
		return nil
	}

	boards, err := s.boards.ListBoards(ctx, actor.UserID)
	if err != nil {
		return err
	}
	allowed := make(map[uuid.UUID]struct{}, len(boards))
	for _, access := range boards {
		allowed[access.Board.ID] = struct{}{}
	}
	seen := make(map[uuid.UUID]struct{}, len(boardIDs))
	for _, id := range boardIDs {
		if _, ok := allowed[id]; !ok {
			return domain.ErrNotFound
		}
		if _, duplicate := seen[id]; duplicate {
			return domain.Invalid("board_ids", "must not contain duplicates")
		}
		seen[id] = struct{}{}
	}

	return s.boards.ReorderBoards(ctx, actor.UserID, boardIDs)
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

// SetMeetURL updates the optional call link. Owner only.
func (s *BoardService) SetMeetURL(ctx context.Context, actor Identity, boardID uuid.UUID, meetURL string) (domain.Board, error) {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return domain.Board{}, err
	}
	meetURL = domain.NormalizeMeetURL(meetURL)
	if err := domain.ValidateMeetURL(meetURL); err != nil {
		return domain.Board{}, err
	}
	board, err := s.boards.UpdateBoardMeetURL(ctx, boardID, meetURL, s.clock.Now())
	if err != nil {
		return domain.Board{}, err
	}
	s.publishBoardEvent(ctx, actor, board, EventBoardUpdated, map[string]any{"meet_url": board.MeetURL})
	return board, nil
}

// SetIssueURL updates the optional issue link. Owner only.
func (s *BoardService) SetIssueURL(ctx context.Context, actor Identity, boardID uuid.UUID, issueURL string) (domain.Board, error) {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return domain.Board{}, err
	}
	issueURL = domain.NormalizeIssueURL(issueURL)
	if err := domain.ValidateIssueURL(issueURL); err != nil {
		return domain.Board{}, err
	}
	board, err := s.boards.UpdateBoardIssueURL(ctx, boardID, issueURL, s.clock.Now())
	if err != nil {
		return domain.Board{}, err
	}
	s.publishBoardEvent(ctx, actor, board, EventBoardUpdated, map[string]any{"issue_url": board.IssueURL})
	return board, nil
}

// SearchUsersForInvite returns non-member account suggestions for board owners.
func (s *BoardService) SearchUsersForInvite(ctx context.Context, actor Identity, boardID uuid.UUID, query string) ([]domain.User, error) {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return nil, err
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return []domain.User{}, nil
	}
	users, err := s.users.ListUsers(ctx, query, 20)
	if err != nil {
		return nil, err
	}
	members, err := s.boards.Members(ctx, boardID)
	if err != nil {
		return nil, err
	}
	memberSet := make(map[uuid.UUID]bool, len(members))
	for _, member := range members {
		memberSet[member.UserID] = true
	}
	result := make([]domain.User, 0, 8)
	for _, user := range users {
		if memberSet[user.ID] || !user.Active() {
			continue
		}
		result = append(result, user)
		if len(result) == 8 {
			break
		}
	}
	return result, nil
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
