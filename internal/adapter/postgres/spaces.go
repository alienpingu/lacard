package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateSpace inserts a space.
func (s *Store) CreateSpace(ctx context.Context, space domain.Space) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO spaces (id, name, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
	`, space.ID, space.Name, space.CreatedBy, space.CreatedAt, space.UpdatedAt)
	return writeError(err)
}

// SpaceByID loads one space.
func (s *Store) SpaceByID(ctx context.Context, id uuid.UUID) (domain.Space, error) {
	var space domain.Space
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, name, created_by, created_at, updated_at FROM spaces WHERE id = $1
	`, id).Scan(&space.ID, &space.Name, &space.CreatedBy, &space.CreatedAt, &space.UpdatedAt)
	if err != nil {
		return domain.Space{}, readError(err)
	}
	return space, nil
}

// ListSpaces returns spaces the user belongs to.
func (s *Store) ListSpaces(ctx context.Context, userID uuid.UUID) ([]domain.SpaceAccess, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT sp.id, sp.name, sp.created_by, sp.created_at, sp.updated_at, sm.role
		FROM spaces sp
		JOIN space_members sm ON sm.space_id = sp.id AND sm.user_id = $1
		ORDER BY sp.created_at, sp.id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var spaces []domain.SpaceAccess
	for rows.Next() {
		var (
			access domain.SpaceAccess
			role   string
		)
		if err := rows.Scan(
			&access.Space.ID, &access.Space.Name, &access.Space.CreatedBy,
			&access.Space.CreatedAt, &access.Space.UpdatedAt, &role,
		); err != nil {
			return nil, err
		}
		access.Role = domain.Role(role)
		spaces = append(spaces, access)
	}
	return spaces, rows.Err()
}

// SpaceRole returns a user's role in a space.
func (s *Store) SpaceRole(ctx context.Context, spaceID, userID uuid.UUID) (domain.Role, error) {
	var role string
	err := s.q(ctx).QueryRow(ctx, `
		SELECT role FROM space_members WHERE space_id = $1 AND user_id = $2
	`, spaceID, userID).Scan(&role)
	if err != nil {
		return "", readError(err)
	}
	return domain.Role(role), nil
}

// UpdateSpace renames a space.
func (s *Store) UpdateSpace(ctx context.Context, id uuid.UUID, name string, updatedAt time.Time) (domain.Space, error) {
	var space domain.Space
	err := s.q(ctx).QueryRow(ctx, `
		UPDATE spaces SET name = $2, updated_at = $3 WHERE id = $1
		RETURNING id, name, created_by, created_at, updated_at
	`, id, name, updatedAt).Scan(&space.ID, &space.Name, &space.CreatedBy, &space.CreatedAt, &space.UpdatedAt)
	if err != nil {
		return domain.Space{}, readError(err)
	}
	return space, nil
}

// DeleteSpace removes a space. Boards are detached by the FK.
func (s *Store) DeleteSpace(ctx context.Context, id uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM spaces WHERE id = $1`, id)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// AddSpaceMember adds a user to a space.
func (s *Store) AddSpaceMember(ctx context.Context, spaceID, userID uuid.UUID, role domain.Role, at time.Time) (domain.SpaceMember, error) {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO space_members (space_id, user_id, role, created_at)
		VALUES ($1, $2, $3, $4)
	`, spaceID, userID, role, at)
	if err != nil {
		return domain.SpaceMember{}, writeError(err)
	}
	return s.spaceMember(ctx, spaceID, userID)
}

func (s *Store) spaceMember(ctx context.Context, spaceID, userID uuid.UUID) (domain.SpaceMember, error) {
	var member domain.SpaceMember
	var role string
	err := s.q(ctx).QueryRow(ctx, `
		SELECT u.id, u.email, u.display_name, COALESCE(u.avatar_url, ''), sm.role, sm.created_at
		FROM space_members sm JOIN users u ON u.id = sm.user_id
		WHERE sm.space_id = $1 AND sm.user_id = $2
	`, spaceID, userID).Scan(&member.UserID, &member.Email, &member.DisplayName, &member.AvatarURL, &role, &member.JoinedAt)
	if err != nil {
		return domain.SpaceMember{}, readError(err)
	}
	member.Role = domain.Role(role)
	return member, nil
}

// UpdateSpaceMemberRole changes a space member's role.
func (s *Store) UpdateSpaceMemberRole(ctx context.Context, spaceID, userID uuid.UUID, role domain.Role) (domain.SpaceMember, error) {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE space_members SET role = $3 WHERE space_id = $1 AND user_id = $2
	`, spaceID, userID, role)
	if err != nil {
		return domain.SpaceMember{}, writeError(err)
	}
	if err := requireAffected(tag); err != nil {
		return domain.SpaceMember{}, err
	}
	return s.spaceMember(ctx, spaceID, userID)
}

// SpaceMembers lists a space's members, owner first, then admins.
func (s *Store) SpaceMembers(ctx context.Context, spaceID uuid.UUID) ([]domain.SpaceMember, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT u.id, u.email, u.display_name, COALESCE(u.avatar_url, ''), sm.role, sm.created_at
		FROM space_members sm JOIN users u ON u.id = sm.user_id
		WHERE sm.space_id = $1
		ORDER BY CASE sm.role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END, u.display_name, u.id
	`, spaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var members []domain.SpaceMember
	for rows.Next() {
		var member domain.SpaceMember
		var role string
		if err := rows.Scan(&member.UserID, &member.Email, &member.DisplayName, &member.AvatarURL, &role, &member.JoinedAt); err != nil {
			return nil, err
		}
		member.Role = domain.Role(role)
		members = append(members, member)
	}
	return members, rows.Err()
}

// RemoveSpaceMember removes a non-owner member from a space.
func (s *Store) RemoveSpaceMember(ctx context.Context, spaceID, userID uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `
		DELETE FROM space_members WHERE space_id = $1 AND user_id = $2
	`, spaceID, userID)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// CountSpaceBoards returns how many boards belong to a space.
func (s *Store) CountSpaceBoards(ctx context.Context, spaceID uuid.UUID) (int, error) {
	var count int
	err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM boards WHERE space_id = $1`, spaceID).Scan(&count)
	return count, err
}
