package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateBoardInvite inserts a pending invitation.
func (s *Store) CreateBoardInvite(ctx context.Context, invite domain.BoardInvite) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO board_invites (id, board_id, email, role, token_hash, created_by, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, invite.ID, invite.BoardID, invite.Email, invite.Role, invite.TokenHash, invite.CreatedBy, invite.ExpiresAt, invite.CreatedAt)
	return writeError(err)
}

// BoardInvitesByBoard lists invitations for a board, newest first.
func (s *Store) BoardInvitesByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.BoardInvite, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, board_id, email, role, token_hash, created_by, expires_at,
		       accepted_at, accepted_by, revoked_at, created_at
		FROM board_invites WHERE board_id = $1
		ORDER BY created_at DESC, id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var invites []domain.BoardInvite
	for rows.Next() {
		invite, err := scanInvite(rows)
		if err != nil {
			return nil, err
		}
		invites = append(invites, invite)
	}
	return invites, rows.Err()
}

// BoardInviteByTokenHash resolves an invite by the hash of its raw token.
func (s *Store) BoardInviteByTokenHash(ctx context.Context, hash []byte) (domain.BoardInvite, error) {
	return s.scanInviteRow(ctx, `
		SELECT id, board_id, email, role, token_hash, created_by, expires_at,
		       accepted_at, accepted_by, revoked_at, created_at
		FROM board_invites WHERE token_hash = $1
	`, hash)
}

// BoardInviteByID loads one invite.
func (s *Store) BoardInviteByID(ctx context.Context, id uuid.UUID) (domain.BoardInvite, error) {
	return s.scanInviteRow(ctx, `
		SELECT id, board_id, email, role, token_hash, created_by, expires_at,
		       accepted_at, accepted_by, revoked_at, created_at
		FROM board_invites WHERE id = $1
	`, id)
}

// RevokeBoardInvite marks a pending invite as revoked.
func (s *Store) RevokeBoardInvite(ctx context.Context, boardID, inviteID uuid.UUID, at time.Time) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE board_invites SET revoked_at = $3
		WHERE id = $1 AND board_id = $2 AND accepted_at IS NULL AND revoked_at IS NULL
	`, inviteID, boardID, at)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// AcceptBoardInvite marks a pending invite as accepted.
func (s *Store) AcceptBoardInvite(ctx context.Context, inviteID, userID uuid.UUID, at time.Time) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE board_invites SET accepted_at = $2, accepted_by = $3
		WHERE id = $1 AND accepted_at IS NULL AND revoked_at IS NULL
	`, inviteID, at, userID)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanInvite(row rowScanner) (domain.BoardInvite, error) {
	var invite domain.BoardInvite
	var role string
	err := row.Scan(
		&invite.ID, &invite.BoardID, &invite.Email, &role, &invite.TokenHash,
		&invite.CreatedBy, &invite.ExpiresAt, &invite.AcceptedAt, &invite.AcceptedBy,
		&invite.RevokedAt, &invite.CreatedAt,
	)
	if err != nil {
		return domain.BoardInvite{}, readError(err)
	}
	invite.Role = domain.Role(role)
	return invite, nil
}

func (s *Store) scanInviteRow(ctx context.Context, sql string, args ...any) (domain.BoardInvite, error) {
	return scanInvite(s.q(ctx).QueryRow(ctx, sql, args...))
}
