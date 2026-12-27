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
		INSERT INTO boards (id, name, version, space_id, space_position, meet_url, issue_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), NULLIF($7, ''), $8, $9)
	`, board.ID, board.Name, board.Version, board.SpaceID, board.SpacePosition, board.MeetURL, board.IssueURL, board.CreatedAt, board.UpdatedAt)
	return writeError(err)
}

// AddMember inserts a direct membership and returns the enriched member.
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
		SELECT u.id, u.email, u.display_name, COALESCE(u.avatar_url, ''), m.role, m.created_at
		FROM board_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.board_id = $1 AND m.user_id = $2
	`, boardID, userID).Scan(
		&member.UserID, &member.Email, &member.DisplayName, &member.AvatarURL, &role, &member.JoinedAt,
	)
	if err != nil {
		return domain.Member{}, readError(err)
	}
	member.Role = domain.Role(role)
	return member, nil
}

// ListBoards returns boards the user belongs to directly or through a space.
func (s *Store) ListBoards(ctx context.Context, userID uuid.UUID) ([]domain.BoardAccess, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT b.id, b.name, b.version, b.space_id, b.space_position, COALESCE(b.meet_url, ''), COALESCE(b.issue_url, ''),
		       b.created_at, b.updated_at,
		       CASE WHEN bm.role = 'owner' OR sm.role IN ('owner', 'admin') THEN 'owner' ELSE 'member' END AS role
		FROM boards b
		LEFT JOIN board_members bm ON bm.board_id = b.id AND bm.user_id = $1
		LEFT JOIN space_members sm ON sm.space_id = b.space_id AND sm.user_id = $1
		LEFT JOIN board_order bo ON bo.board_id = b.id AND bo.user_id = $1
		WHERE bm.user_id IS NOT NULL OR sm.user_id IS NOT NULL
		ORDER BY bo.position NULLS LAST, b.space_position, b.created_at DESC, b.id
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
			&access.Board.SpaceID, &access.Board.SpacePosition, &access.Board.MeetURL, &access.Board.IssueURL,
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
		INSERT INTO board_order (user_id, board_id, position)
		SELECT $1, data.board_id, data.position
		FROM unnest($2::uuid[], $3::bigint[]) AS data(board_id, position)
		ON CONFLICT (user_id, board_id) DO UPDATE SET position = EXCLUDED.position
	`, userID, boardIDs, positions)
	return writeError(err)
}

// BoardByID loads one board.
func (s *Store) BoardByID(ctx context.Context, boardID uuid.UUID) (domain.Board, error) {
	return s.scanBoard(ctx, `
		SELECT id, name, version, space_id, space_position, COALESCE(meet_url, ''), COALESCE(issue_url, ''), created_at, updated_at
		FROM boards WHERE id = $1
	`, boardID)
}

// Role returns a user's effective role on a board (direct or via its space).
func (s *Store) Role(ctx context.Context, boardID, userID uuid.UUID) (domain.Role, error) {
	var role string
	err := s.q(ctx).QueryRow(ctx, `
		SELECT CASE WHEN bm.role = 'owner' OR sm.role IN ('owner', 'admin') THEN 'owner' ELSE 'member' END
		FROM boards b
		LEFT JOIN board_members bm ON bm.board_id = b.id AND bm.user_id = $2
		LEFT JOIN space_members sm ON sm.space_id = b.space_id AND sm.user_id = $2
		WHERE b.id = $1 AND (bm.user_id IS NOT NULL OR sm.user_id IS NOT NULL)
	`, boardID, userID).Scan(&role)
	if err != nil {
		return "", readError(err)
	}
	return domain.Role(role), nil
}

// UpdateBoard renames a board and bumps its version.
func (s *Store) UpdateBoard(ctx context.Context, boardID uuid.UUID, name string, updatedAt time.Time) (domain.Board, error) {
	return s.scanBoard(ctx, `
		UPDATE boards
		SET name = $2, updated_at = $3, version = version + 1
		WHERE id = $1
		RETURNING id, name, version, space_id, space_position, COALESCE(meet_url, ''), COALESCE(issue_url, ''), created_at, updated_at
	`, boardID, name, updatedAt)
}

// UpdateBoardMeetURL sets or clears the call link and bumps the version.
func (s *Store) UpdateBoardMeetURL(ctx context.Context, boardID uuid.UUID, meetURL string, updatedAt time.Time) (domain.Board, error) {
	return s.scanBoard(ctx, `
		UPDATE boards
		SET meet_url = NULLIF($2, ''), updated_at = $3, version = version + 1
		WHERE id = $1
		RETURNING id, name, version, space_id, space_position, COALESCE(meet_url, ''), COALESCE(issue_url, ''), created_at, updated_at
	`, boardID, meetURL, updatedAt)
}

// UpdateBoardIssueURL sets or clears the issue link and bumps the version.
func (s *Store) UpdateBoardIssueURL(ctx context.Context, boardID uuid.UUID, issueURL string, updatedAt time.Time) (domain.Board, error) {
	return s.scanBoard(ctx, `
		UPDATE boards
		SET issue_url = NULLIF($2, ''), updated_at = $3, version = version + 1
		WHERE id = $1
		RETURNING id, name, version, space_id, space_position, COALESCE(meet_url, ''), COALESCE(issue_url, ''), created_at, updated_at
	`, boardID, issueURL, updatedAt)
}

// SetBoardSpace moves a board into a space (or detaches it).
func (s *Store) SetBoardSpace(ctx context.Context, boardID uuid.UUID, spaceID *uuid.UUID, position int64, updatedAt time.Time) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE boards SET space_id = $2, space_position = $3, updated_at = $4, version = version + 1
		WHERE id = $1
	`, boardID, spaceID, position, updatedAt)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// ReorderSpaceBoards persists the order of boards inside one space.
func (s *Store) ReorderSpaceBoards(ctx context.Context, spaceID uuid.UUID, boardIDs []uuid.UUID, updatedAt time.Time) error {
	positions := make([]int64, len(boardIDs))
	for i := range boardIDs {
		positions[i] = int64(i+1) * 1024
	}
	_, err := s.q(ctx).Exec(ctx, `
		UPDATE boards b
		SET space_position = data.position, updated_at = $4
		FROM unnest($2::uuid[], $3::bigint[]) AS data(board_id, position)
		WHERE b.id = data.board_id AND b.space_id = $1
	`, spaceID, boardIDs, positions, updatedAt)
	return writeError(err)
}

// BoardsBySpace lists the boards in a space in space order.
func (s *Store) BoardsBySpace(ctx context.Context, spaceID uuid.UUID) ([]domain.Board, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, name, version, space_id, space_position, COALESCE(meet_url, ''), COALESCE(issue_url, ''), created_at, updated_at
		FROM boards WHERE space_id = $1
		ORDER BY space_position, created_at, id
	`, spaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var boards []domain.Board
	for rows.Next() {
		var board domain.Board
		if err := rows.Scan(
			&board.ID, &board.Name, &board.Version, &board.SpaceID, &board.SpacePosition,
			&board.MeetURL, &board.IssueURL, &board.CreatedAt, &board.UpdatedAt,
		); err != nil {
			return nil, err
		}
		boards = append(boards, board)
	}
	return boards, rows.Err()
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
	return s.scanBoard(ctx, `
		SELECT id, name, version, space_id, space_position, COALESCE(meet_url, ''), COALESCE(issue_url, ''), created_at, updated_at
		FROM boards WHERE id = $1 FOR UPDATE
	`, boardID)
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

// Members returns effective board members (direct plus space), owner first.
func (s *Store) Members(ctx context.Context, boardID uuid.UUID) ([]domain.Member, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, email, display_name, avatar_url, role, created_at FROM (
			SELECT DISTINCT ON (u.id)
			       u.id AS id, u.email, u.display_name, COALESCE(u.avatar_url, '') AS avatar_url, x.role, x.created_at
			FROM (
				SELECT m.user_id, m.role, m.created_at
				FROM board_members m WHERE m.board_id = $1
				UNION ALL
				SELECT sm.user_id, CASE sm.role WHEN 'admin' THEN 'owner' ELSE sm.role END, sm.created_at
				FROM boards b JOIN space_members sm ON sm.space_id = b.space_id
				WHERE b.id = $1
			) x
			JOIN users u ON u.id = x.user_id
			ORDER BY u.id, CASE x.role WHEN 'owner' THEN 0 ELSE 1 END, x.created_at
		) dedup
		ORDER BY CASE role WHEN 'owner' THEN 0 ELSE 1 END, display_name, id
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
		if err := rows.Scan(&member.UserID, &member.Email, &member.DisplayName, &member.AvatarURL, &role, &member.JoinedAt); err != nil {
			return nil, err
		}
		member.Role = domain.Role(role)
		members = append(members, member)
	}
	return members, rows.Err()
}

// RemoveMember deletes a direct board membership.
func (s *Store) RemoveMember(ctx context.Context, boardID, userID uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `
		DELETE FROM board_members WHERE board_id = $1 AND user_id = $2
	`, boardID, userID)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

func (s *Store) scanBoard(ctx context.Context, sql string, args ...any) (domain.Board, error) {
	var board domain.Board
	err := s.q(ctx).QueryRow(ctx, sql, args...).Scan(
		&board.ID, &board.Name, &board.Version, &board.SpaceID, &board.SpacePosition,
		&board.MeetURL, &board.IssueURL, &board.CreatedAt, &board.UpdatedAt,
	)
	if err != nil {
		return domain.Board{}, readError(err)
	}
	return board, nil
}
