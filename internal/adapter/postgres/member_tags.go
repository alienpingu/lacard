package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// MemberTagsByBoard lists a board's member labels.
func (s *Store) MemberTagsByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.MemberTag, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, board_id, name, color, created_at
		FROM member_tags WHERE board_id = $1
		ORDER BY lower(name), id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []domain.MemberTag
	for rows.Next() {
		var tag domain.MemberTag
		if err := rows.Scan(&tag.ID, &tag.BoardID, &tag.Name, &tag.Color, &tag.CreatedAt); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

// MemberTagByID loads one member label.
func (s *Store) MemberTagByID(ctx context.Context, id uuid.UUID) (domain.MemberTag, error) {
	var tag domain.MemberTag
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, board_id, name, color, created_at FROM member_tags WHERE id = $1
	`, id).Scan(&tag.ID, &tag.BoardID, &tag.Name, &tag.Color, &tag.CreatedAt)
	if err != nil {
		return domain.MemberTag{}, readError(err)
	}
	return tag, nil
}

// CreateMemberTag inserts a member label.
func (s *Store) CreateMemberTag(ctx context.Context, tag domain.MemberTag) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO member_tags (id, board_id, name, color, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, tag.ID, tag.BoardID, tag.Name, tag.Color, tag.CreatedAt)
	return writeError(err)
}

// UpdateMemberTag renames and/or recolors a member label.
func (s *Store) UpdateMemberTag(ctx context.Context, id uuid.UUID, name, color string) (domain.MemberTag, error) {
	var tag domain.MemberTag
	err := s.q(ctx).QueryRow(ctx, `
		UPDATE member_tags SET name = $2, color = $3
		WHERE id = $1
		RETURNING id, board_id, name, color, created_at
	`, id, name, color).Scan(&tag.ID, &tag.BoardID, &tag.Name, &tag.Color, &tag.CreatedAt)
	if err != nil {
		return domain.MemberTag{}, readError(err)
	}
	return tag, nil
}

// DeleteMemberTag removes a member label and its assignments.
func (s *Store) DeleteMemberTag(ctx context.Context, id uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM member_tags WHERE id = $1`, id)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// MemberTagAssignmentsByBoard lists every assignment on a board.
func (s *Store) MemberTagAssignmentsByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.MemberTagAssignment, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT board_id, tag_id, user_id, created_at
		FROM member_tag_assignments WHERE board_id = $1
		ORDER BY user_id, tag_id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assignments []domain.MemberTagAssignment
	for rows.Next() {
		var assignment domain.MemberTagAssignment
		if err := rows.Scan(&assignment.BoardID, &assignment.TagID, &assignment.UserID, &assignment.CreatedAt); err != nil {
			return nil, err
		}
		assignments = append(assignments, assignment)
	}
	return assignments, rows.Err()
}

// ReplaceMemberTags replaces one member's label set.
func (s *Store) ReplaceMemberTags(ctx context.Context, boardID, userID uuid.UUID, tagIDs []uuid.UUID) error {
	if _, err := s.q(ctx).Exec(ctx, `
		DELETE FROM member_tag_assignments WHERE board_id = $1 AND user_id = $2
	`, boardID, userID); err != nil {
		return writeError(err)
	}
	for _, tagID := range tagIDs {
		if _, err := s.q(ctx).Exec(ctx, `
			INSERT INTO member_tag_assignments (board_id, tag_id, user_id)
			VALUES ($1, $2, $3)
		`, boardID, tagID, userID); err != nil {
			return writeError(err)
		}
	}
	return nil
}
