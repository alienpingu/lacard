package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateBoard inserts a board.
func (s *Store) CreateBoard(ctx context.Context, board domain.Board) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO boards (id, name, version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
	`, board.ID, board.Name, board.Version, board.CreatedAt, board.UpdatedAt)
	return writeError(err)
}

// AddMember inserts a membership and returns the enriched member.
func (s *Store) AddMember(ctx context.Context, membership domain.Membership) (domain.Member, error) {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO board_members (board_id, user_id, role, created_at)
		VALUES ($1, $2, $3, $4)
	`, membership.BoardID, membership.UserID, membership.Role, membership.CreatedAt)
	if err != nil {
		return domain.Member{}, writeError(err)
	}
	return s.member(ctx, membership.BoardID, membership.UserID)
}

func (s *Store) member(ctx context.Context, boardID, userID uuid.UUID) (domain.Member, error) {
	var member domain.Member
	var role string

	err := s.q(ctx).QueryRow(ctx, `
		SELECT u.id, u.email, u.display_name, m.role, m.created_at
		FROM board_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.board_id = $1 AND m.user_id = $2
	`, boardID, userID).Scan(
		&member.UserID, &member.Email, &member.DisplayName, &role, &member.JoinedAt,
	)
	if err != nil {
		return domain.Member{}, readError(err)
	}
	member.Role = domain.Role(role)
	return member, nil
}

// ListBoards returns boards the user belongs to, with their role.
func (s *Store) ListBoards(ctx context.Context, userID uuid.UUID) ([]domain.BoardAccess, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT b.id, b.name, b.version, b.created_at, b.updated_at, m.role
		FROM boards b
		JOIN board_members m ON m.board_id = b.id
		WHERE m.user_id = $1
		ORDER BY m.position, b.created_at DESC, b.id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var boards []domain.BoardAccess
	for rows.Next() {
		var (
			access domain.BoardAccess
			role   string
		)
		if err := rows.Scan(
			&access.Board.ID, &access.Board.Name, &access.Board.Version,
			&access.Board.CreatedAt, &access.Board.UpdatedAt, &role,
		); err != nil {
			return nil, err
		}
		access.Role = domain.Role(role)
		boards = append(boards, access)
	}
	return boards, rows.Err()
}

// ReorderBoards writes the caller's sidebar order in one statement.
func (s *Store) ReorderBoards(ctx context.Context, userID uuid.UUID, boardIDs []uuid.UUID) error {
	positions := make([]int64, len(boardIDs))
	for index := range boardIDs {
		positions[index] = int64(index+1) * 1024
	}

	_, err := s.q(ctx).Exec(ctx, `
		UPDATE board_members m
		SET position = data.position
		FROM unnest($2::uuid[], $3::bigint[]) AS data(board_id, position)
		WHERE m.user_id = $1 AND m.board_id = data.board_id
	`, userID, boardIDs, positions)
	return writeError(err)
}

// BoardByID loads one board.
func (s *Store) BoardByID(ctx context.Context, boardID uuid.UUID) (domain.Board, error) {
	var board domain.Board
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, name, version, created_at, updated_at
		FROM boards
		WHERE id = $1
	`, boardID).Scan(&board.ID, &board.Name, &board.Version, &board.CreatedAt, &board.UpdatedAt)
	if err != nil {
		return domain.Board{}, readError(err)
	}
	return board, nil
}

// Role returns a user's role on a board.
func (s *Store) Role(ctx context.Context, boardID, userID uuid.UUID) (domain.Role, error) {
	var role string
	err := s.q(ctx).QueryRow(ctx, `
		SELECT role FROM board_members WHERE board_id = $1 AND user_id = $2
	`, boardID, userID).Scan(&role)
	if err != nil {
		return "", readError(err)
	}
	return domain.Role(role), nil
}

// UpdateBoard renames a board and bumps its version.
func (s *Store) UpdateBoard(ctx context.Context, boardID uuid.UUID, name string, updatedAt time.Time) (domain.Board, error) {
	var board domain.Board
	err := s.q(ctx).QueryRow(ctx, `
		UPDATE boards
		SET name = $2, updated_at = $3, version = version + 1
		WHERE id = $1
		RETURNING id, name, version, created_at, updated_at
	`, boardID, name, updatedAt).Scan(
		&board.ID, &board.Name, &board.Version, &board.CreatedAt, &board.UpdatedAt,
	)
	if err != nil {
		return domain.Board{}, readError(err)
	}
	return board, nil
}

// DeleteBoard removes a board and cascades its children.
func (s *Store) DeleteBoard(ctx context.Context, boardID uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM boards WHERE id = $1`, boardID)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// LockBoard loads a board and holds a row lock until the transaction ends.
func (s *Store) LockBoard(ctx context.Context, boardID uuid.UUID) (domain.Board, error) {
	var board domain.Board
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, name, version, created_at, updated_at
		FROM boards
		WHERE id = $1
		FOR UPDATE
	`, boardID).Scan(&board.ID, &board.Name, &board.Version, &board.CreatedAt, &board.UpdatedAt)
	if err != nil {
		return domain.Board{}, readError(err)
	}
	return board, nil
}

// BumpVersion advances the board's realtime version.
func (s *Store) BumpVersion(ctx context.Context, boardID uuid.UUID, updatedAt time.Time) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE boards SET version = version + 1, updated_at = $2 WHERE id = $1
	`, boardID, updatedAt)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// Members returns board members, owner first.
func (s *Store) Members(ctx context.Context, boardID uuid.UUID) ([]domain.Member, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT u.id, u.email, u.display_name, m.role, m.created_at
		FROM board_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.board_id = $1
		ORDER BY CASE m.role WHEN 'owner' THEN 0 ELSE 1 END, u.display_name, u.id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []domain.Member
	for rows.Next() {
		var (
			member domain.Member
			role   string
		)
		if err := rows.Scan(&member.UserID, &member.Email, &member.DisplayName, &role, &member.JoinedAt); err != nil {
			return nil, err
		}
		member.Role = domain.Role(role)
		members = append(members, member)
	}
	return members, rows.Err()
}

// RemoveMember deletes a membership.
func (s *Store) RemoveMember(ctx context.Context, boardID, userID uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `
		DELETE FROM board_members WHERE board_id = $1 AND user_id = $2
	`, boardID, userID)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}
