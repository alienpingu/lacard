package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// MemberTagServiceConfig wires board-scoped member labels.
type MemberTagServiceConfig struct {
	Boards    BoardRepository
	Tags      MemberTagRepository
	Tx        TxManager
	IDs       IDGenerator
	Clock     Clock
	Publisher Publisher
}

// MemberTagService implements owner-managed member labels and assignments.
type MemberTagService struct {
	boards    BoardRepository
	tags      MemberTagRepository
	tx        TxManager
	ids       IDGenerator
	clock     Clock
	publisher Publisher
	access    Access
}

// NewMemberTagService validates dependencies.
func NewMemberTagService(cfg MemberTagServiceConfig) (*MemberTagService, error) {
	if cfg.Boards == nil || cfg.Tags == nil || cfg.Tx == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("member tag service: all dependencies are required")
	}
	return &MemberTagService{
		boards:    cfg.Boards,
		tags:      cfg.Tags,
		tx:        cfg.Tx,
		ids:       cfg.IDs,
		clock:     cfg.Clock,
		publisher: cfg.Publisher,
		access:    NewAccess(cfg.Boards),
	}, nil
}

// List returns a board's member labels to any member.
func (s *MemberTagService) List(ctx context.Context, actor Identity, boardID uuid.UUID) ([]domain.MemberTag, error) {
	if _, err := s.access.Reader(ctx, actor, boardID); err != nil {
		return nil, err
	}
	return s.tags.MemberTagsByBoard(ctx, boardID)
}

// Create adds a member label. Owner only.
func (s *MemberTagService) Create(ctx context.Context, actor Identity, boardID uuid.UUID, name, color string) (domain.MemberTag, error) {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return domain.MemberTag{}, err
	}
	name = domain.NormalizeTagName(name)
	if err := domain.ValidateTagName(name); err != nil {
		return domain.MemberTag{}, err
	}
	if err := domain.ValidateTagColor(color); err != nil {
		return domain.MemberTag{}, err
	}
	id, err := s.ids.New()
	if err != nil {
		return domain.MemberTag{}, fmt.Errorf("generate member tag id: %w", err)
	}
	tag := domain.MemberTag{
		ID:        id,
		BoardID:   boardID,
		Name:      name,
		Color:     strings.ToLower(color),
		CreatedAt: s.clock.Now(),
	}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.tags.CreateMemberTag(txCtx, tag); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, boardID, tag.CreatedAt)
	})
	if err != nil {
		return domain.MemberTag{}, err
	}
	s.publish(ctx, actor, boardID, "member_tags.updated")
	return tag, nil
}

// Update renames and/or recolors a member label. Owner only.
func (s *MemberTagService) Update(ctx context.Context, actor Identity, tagID uuid.UUID, name, color *string) (domain.MemberTag, error) {
	tag, err := s.tags.MemberTagByID(ctx, tagID)
	if err != nil {
		return domain.MemberTag{}, err
	}
	if _, err := s.access.Owner(ctx, actor, tag.BoardID); err != nil {
		return domain.MemberTag{}, err
	}
	if name != nil {
		normalized := domain.NormalizeTagName(*name)
		if err := domain.ValidateTagName(normalized); err != nil {
			return domain.MemberTag{}, err
		}
		tag.Name = normalized
	}
	if color != nil {
		if err := domain.ValidateTagColor(*color); err != nil {
			return domain.MemberTag{}, err
		}
		tag.Color = strings.ToLower(*color)
	}
	now := s.clock.Now()
	var updated domain.MemberTag
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		updated, err = s.tags.UpdateMemberTag(txCtx, tag.ID, tag.Name, tag.Color)
		if err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, tag.BoardID, now)
	})
	if err != nil {
		return domain.MemberTag{}, err
	}
	s.publish(ctx, actor, tag.BoardID, "member_tags.updated")
	return updated, nil
}

// Delete removes a member label and its assignments. Owner only.
func (s *MemberTagService) Delete(ctx context.Context, actor Identity, tagID uuid.UUID) error {
	tag, err := s.tags.MemberTagByID(ctx, tagID)
	if err != nil {
		return err
	}
	if _, err := s.access.Owner(ctx, actor, tag.BoardID); err != nil {
		return err
	}
	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.tags.DeleteMemberTag(txCtx, tag.ID); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, tag.BoardID, now)
	})
	if err != nil {
		return err
	}
	s.publish(ctx, actor, tag.BoardID, "member_tags.updated")
	return nil
}

// Assign replaces one member's labels. Owner only.
func (s *MemberTagService) Assign(ctx context.Context, actor Identity, boardID, userID uuid.UUID, tagIDs []uuid.UUID) error {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return err
	}
	if _, err := s.boards.Role(ctx, boardID, userID); err != nil {
		return err
	}
	all, err := s.tags.MemberTagsByBoard(ctx, boardID)
	if err != nil {
		return err
	}
	valid := make(map[uuid.UUID]bool, len(all))
	for _, tag := range all {
		valid[tag.ID] = true
	}
	seen := make(map[uuid.UUID]bool, len(tagIDs))
	selected := make([]uuid.UUID, 0, len(tagIDs))
	for _, id := range tagIDs {
		if !valid[id] {
			return domain.Invalid("member_tag_ids", "contains a tag that does not belong to this board")
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		selected = append(selected, id)
	}
	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.tags.ReplaceMemberTags(txCtx, boardID, userID, selected); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, boardID, now)
	})
	if err != nil {
		return err
	}
	s.publish(ctx, actor, boardID, "member_tags.updated")
	return nil
}

func (s *MemberTagService) publish(ctx context.Context, actor Identity, boardID uuid.UUID, eventType string) {
	if s.publisher == nil {
		return
	}
	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return
	}
	_ = s.publisher.PublishBoard(ctx, BoardEvent{
		V:            1,
		Type:         eventType,
		BoardID:      boardID,
		BoardVersion: board.Version,
		ActorID:      actor.UserID,
		At:           s.clock.Now(),
	})
}
