package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// SpaceServiceConfig wires spaces (shared-membership board groups).
type SpaceServiceConfig struct {
	Spaces    SpaceRepository
	Boards    BoardRepository
	Users     UserRepository
	Tx        TxManager
	IDs       IDGenerator
	Clock     Clock
	Publisher Publisher
}

// SpaceService implements spaces, their members, and their boards.
type SpaceService struct {
	spaces    SpaceRepository
	boards    BoardRepository
	users     UserRepository
	tx        TxManager
	ids       IDGenerator
	clock     Clock
	access    Access
	publisher Publisher
}

// NewSpaceService validates dependencies.
func NewSpaceService(cfg SpaceServiceConfig) (*SpaceService, error) {
	if cfg.Spaces == nil || cfg.Boards == nil || cfg.Users == nil || cfg.Tx == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("space service: all dependencies are required")
	}
	return &SpaceService{
		spaces: cfg.Spaces, boards: cfg.Boards, users: cfg.Users, tx: cfg.Tx,
		ids: cfg.IDs, clock: cfg.Clock, access: NewAccess(cfg.Boards), publisher: cfg.Publisher,
	}, nil
}

// SpaceView is a space with its members and boards.
type SpaceView struct {
	Space   domain.Space
	Role    domain.Role
	Members []domain.SpaceMember
	Boards  []domain.Board
}

func (s *SpaceService) memberSpace(ctx context.Context, actor Identity, spaceID uuid.UUID) (domain.Space, domain.Role, error) {
	role, err := s.spaces.SpaceRole(ctx, spaceID, actor.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Space{}, "", domain.ErrForbidden
		}
		return domain.Space{}, "", err
	}
	space, err := s.spaces.SpaceByID(ctx, spaceID)
	if err != nil {
		return domain.Space{}, "", err
	}
	return space, role, nil
}

// ownerSpace requires the space owner.
func (s *SpaceService) ownerSpace(ctx context.Context, actor Identity, spaceID uuid.UUID) (domain.Space, error) {
	if !actor.CanWrite() {
		return domain.Space{}, domain.ErrForbidden
	}
	space, role, err := s.memberSpace(ctx, actor, spaceID)
	if err != nil {
		return domain.Space{}, err
	}
	if role != domain.RoleOwner {
		return domain.Space{}, domain.ErrForbidden
	}
	return space, nil
}

// managerSpace requires the space owner or an admin.
func (s *SpaceService) managerSpace(ctx context.Context, actor Identity, spaceID uuid.UUID) (domain.Space, error) {
	if !actor.CanWrite() {
		return domain.Space{}, domain.ErrForbidden
	}
	space, role, err := s.memberSpace(ctx, actor, spaceID)
	if err != nil {
		return domain.Space{}, err
	}
	if !role.CanManage() {
		return domain.Space{}, domain.ErrForbidden
	}
	return space, nil
}

// Create makes a space with the caller as owner.
func (s *SpaceService) Create(ctx context.Context, actor Identity, name string) (SpaceView, error) {
	if !actor.CanWrite() {
		return SpaceView{}, domain.ErrForbidden
	}
	name = domain.NormalizeSpaceName(name)
	if err := domain.ValidateSpaceName(name); err != nil {
		return SpaceView{}, err
	}
	id, err := s.ids.New()
	if err != nil {
		return SpaceView{}, fmt.Errorf("generate space id: %w", err)
	}
	now := s.clock.Now()
	space := domain.Space{ID: id, Name: name, CreatedBy: actor.UserID, CreatedAt: now, UpdatedAt: now}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.spaces.CreateSpace(txCtx, space); err != nil {
			return err
		}
		_, err := s.spaces.AddSpaceMember(txCtx, id, actor.UserID, domain.RoleOwner, now)
		return err
	})
	if err != nil {
		return SpaceView{}, err
	}
	return s.Get(ctx, actor, id)
}

// List returns spaces the caller belongs to.
func (s *SpaceService) List(ctx context.Context, actor Identity) ([]domain.SpaceAccess, error) {
	if !actor.CanRead() {
		return nil, domain.ErrForbidden
	}
	return s.spaces.ListSpaces(ctx, actor.UserID)
}

// Get returns a space with members and boards to any member.
func (s *SpaceService) Get(ctx context.Context, actor Identity, spaceID uuid.UUID) (SpaceView, error) {
	if !actor.CanRead() {
		return SpaceView{}, domain.ErrForbidden
	}
	space, role, err := s.memberSpace(ctx, actor, spaceID)
	if err != nil {
		return SpaceView{}, err
	}
	members, err := s.spaces.SpaceMembers(ctx, spaceID)
	if err != nil {
		return SpaceView{}, err
	}
	boards, err := s.boards.BoardsBySpace(ctx, spaceID)
	if err != nil {
		return SpaceView{}, err
	}
	return SpaceView{Space: space, Role: role, Members: members, Boards: boards}, nil
}

// Rename changes a space name. Owner only.
func (s *SpaceService) Rename(ctx context.Context, actor Identity, spaceID uuid.UUID, name string) (domain.Space, error) {
	if _, err := s.ownerSpace(ctx, actor, spaceID); err != nil {
		return domain.Space{}, err
	}
	name = domain.NormalizeSpaceName(name)
	if err := domain.ValidateSpaceName(name); err != nil {
		return domain.Space{}, err
	}
	return s.spaces.UpdateSpace(ctx, spaceID, name, s.clock.Now())
}

// Delete removes a space; boards are detached and keep direct membership.
func (s *SpaceService) Delete(ctx context.Context, actor Identity, spaceID uuid.UUID) error {
	if _, err := s.ownerSpace(ctx, actor, spaceID); err != nil {
		return err
	}
	return s.spaces.DeleteSpace(ctx, spaceID)
}

// AddMember adds an existing account to a space. Owner only.
func (s *SpaceService) AddMember(ctx context.Context, actor Identity, spaceID uuid.UUID, email string) (domain.SpaceMember, error) {
	if _, err := s.ownerSpace(ctx, actor, spaceID); err != nil {
		return domain.SpaceMember{}, err
	}
	email = domain.NormalizeEmail(email)
	if err := domain.ValidateEmail(email); err != nil {
		return domain.SpaceMember{}, err
	}
	user, err := s.users.UserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.SpaceMember{}, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return domain.SpaceMember{}, err
	}
	if _, err := s.spaces.SpaceRole(ctx, spaceID, user.ID); err == nil {
		return domain.SpaceMember{}, fmt.Errorf("%w: user is already a member", domain.ErrConflict)
	} else if !errors.Is(err, domain.ErrNotFound) {
		return domain.SpaceMember{}, err
	}
	now := s.clock.Now()
	var member domain.SpaceMember
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		created, err := s.spaces.AddSpaceMember(txCtx, spaceID, user.ID, domain.RoleMember, now)
		if err != nil {
			return err
		}
		member = created
		boards, err := s.boards.BoardsBySpace(txCtx, spaceID)
		if err != nil {
			return err
		}
		for _, board := range boards {
			if err := s.boards.BumpVersion(txCtx, board.ID, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.SpaceMember{}, err
	}
	s.publishMembers(ctx, actor, spaceID, user.ID, now)
	return member, nil
}

// UpdateMemberRole promotes or demotes a space member. Owner only.
func (s *SpaceService) UpdateMemberRole(ctx context.Context, actor Identity, spaceID, userID uuid.UUID, role domain.Role) (domain.SpaceMember, error) {
	if _, err := s.ownerSpace(ctx, actor, spaceID); err != nil {
		return domain.SpaceMember{}, err
	}
	if role != domain.RoleAdmin && role != domain.RoleMember {
		return domain.SpaceMember{}, domain.Invalid("role", "role must be admin or member")
	}
	targetRole, err := s.spaces.SpaceRole(ctx, spaceID, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.SpaceMember{}, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return domain.SpaceMember{}, err
	}
	if targetRole == domain.RoleOwner {
		return domain.SpaceMember{}, domain.Invalid("role", "the space owner role cannot be changed")
	}
	now := s.clock.Now()
	var member domain.SpaceMember
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		updated, err := s.spaces.UpdateSpaceMemberRole(txCtx, spaceID, userID, role)
		if err != nil {
			return err
		}
		member = updated
		boards, err := s.boards.BoardsBySpace(txCtx, spaceID)
		if err != nil {
			return err
		}
		for _, board := range boards {
			if err := s.boards.BumpVersion(txCtx, board.ID, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.SpaceMember{}, err
	}
	s.publishMembers(ctx, actor, spaceID, userID, now)
	return member, nil
}

// RemoveMember removes a member from a space. Owner only.
func (s *SpaceService) RemoveMember(ctx context.Context, actor Identity, spaceID, userID uuid.UUID) error {
	if _, err := s.ownerSpace(ctx, actor, spaceID); err != nil {
		return err
	}
	if userID == actor.UserID {
		return domain.Invalid("user_id", "owners cannot remove themselves")
	}
	now := s.clock.Now()
	err := s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.spaces.RemoveSpaceMember(txCtx, spaceID, userID); err != nil {
			return err
		}
		boards, err := s.boards.BoardsBySpace(txCtx, spaceID)
		if err != nil {
			return err
		}
		for _, board := range boards {
			if err := s.boards.BumpVersion(txCtx, board.ID, now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.publishMembers(ctx, actor, spaceID, userID, now)
	return nil
}

// AddBoard puts an owned board into a space. Space owner/admin only.
func (s *SpaceService) AddBoard(ctx context.Context, actor Identity, spaceID, boardID uuid.UUID) error {
	if _, err := s.managerSpace(ctx, actor, spaceID); err != nil {
		return err
	}
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return err
	}
	boards, err := s.boards.BoardsBySpace(ctx, spaceID)
	if err != nil {
		return err
	}
	for _, board := range boards {
		if board.ID == boardID {
			return nil
		}
	}
	position := int64(len(boards)+1) * 1024
	now := s.clock.Now()
	if err := s.boards.SetBoardSpace(ctx, boardID, &spaceID, position, now); err != nil {
		return err
	}
	if board, err := s.boards.BoardByID(ctx, boardID); err == nil {
		s.publish(ctx, actor, board, EventBoardUpdated, map[string]any{"space_id": spaceID.String()})
	}
	return nil
}

// RemoveBoard detaches a board from a space. Space owner/admin only.
func (s *SpaceService) RemoveBoard(ctx context.Context, actor Identity, spaceID, boardID uuid.UUID) error {
	if _, err := s.managerSpace(ctx, actor, spaceID); err != nil {
		return err
	}
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return err
	}
	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return err
	}
	if board.SpaceID == nil || *board.SpaceID != spaceID {
		return domain.ErrNotFound
	}
	if err := s.boards.SetBoardSpace(ctx, boardID, nil, 0, s.clock.Now()); err != nil {
		return err
	}
	if updated, err := s.boards.BoardByID(ctx, boardID); err == nil {
		s.publish(ctx, actor, updated, EventBoardUpdated, map[string]any{"space_id": ""})
	}
	return nil
}

// ReorderBoards persists the order of boards inside a space. Space owner/admin only.
func (s *SpaceService) ReorderBoards(ctx context.Context, actor Identity, spaceID uuid.UUID, boardIDs []uuid.UUID) error {
	if _, err := s.managerSpace(ctx, actor, spaceID); err != nil {
		return err
	}
	if len(boardIDs) == 0 {
		return nil
	}
	existing, err := s.boards.BoardsBySpace(ctx, spaceID)
	if err != nil {
		return err
	}
	allowed := make(map[uuid.UUID]bool, len(existing))
	for _, board := range existing {
		allowed[board.ID] = true
	}
	seen := make(map[uuid.UUID]bool, len(boardIDs))
	for _, id := range boardIDs {
		if !allowed[id] {
			return domain.ErrNotFound
		}
		if seen[id] {
			return domain.Invalid("board_ids", "must not contain duplicates")
		}
		seen[id] = true
	}
	return s.boards.ReorderSpaceBoards(ctx, spaceID, boardIDs, s.clock.Now())
}

// SearchUsers returns account suggestions for space owners.
func (s *SpaceService) SearchUsers(ctx context.Context, actor Identity, spaceID uuid.UUID, query string) ([]domain.User, error) {
	if _, err := s.ownerSpace(ctx, actor, spaceID); err != nil {
		return nil, err
	}
	return s.users.ListUsers(ctx, query, 8)
}

func (s *SpaceService) publishMembers(ctx context.Context, actor Identity, spaceID, userID uuid.UUID, at interface{ Unix() int64 }) {
	if s.publisher == nil {
		return
	}
	boards, err := s.boards.BoardsBySpace(ctx, spaceID)
	if err != nil {
		return
	}
	for _, board := range boards {
		_ = s.publisher.PublishBoard(ctx, BoardEvent{
			V: 1, Type: EventBoardMembersUpdated, BoardID: board.ID, BoardVersion: board.Version,
			ActorID: actor.UserID, At: s.clock.Now(), Data: map[string]any{"user_id": userID.String()},
		})
	}
}

func (s *SpaceService) publish(ctx context.Context, actor Identity, board domain.Board, eventType string, data map[string]any) {
	if s.publisher == nil {
		return
	}
	_ = s.publisher.PublishBoard(ctx, BoardEvent{
		V: 1, Type: eventType, BoardID: board.ID, BoardVersion: board.Version,
		ActorID: actor.UserID, At: s.clock.Now(), Data: data,
	})
}
