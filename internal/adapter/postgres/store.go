package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/alienpingu/lacard/internal/domain"
)

// Store implements the application repository ports on PostgreSQL.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore wraps a connection pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type txKey struct{}

// WithinTx runs fn inside a transaction bound to the returned context.
func (s *Store) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (s *Store) q(ctx context.Context) querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return s.pool
}

// readError maps the absence of a row to the domain's not-found error.
func readError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: record not found", domain.ErrNotFound)
	}
	return err
}

// writeError maps PostgreSQL constraint violations to domain errors.
func writeError(err error) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			switch pgErr.ConstraintName {
			case "users_email_lower_key":
				return fmt.Errorf("%w: email is already registered", domain.ErrConflict)
			case "board_members_pkey":
				return fmt.Errorf("%w: user is already a member", domain.ErrConflict)
			case "board_members_one_owner_idx":
				return fmt.Errorf("%w: board already has an owner", domain.ErrConflict)
			case "tags_board_name_lower_key":
				return fmt.Errorf("%w: tag name already exists", domain.ErrConflict)
			case "board_custom_fields_board_label_key":
				return fmt.Errorf("%w: custom field label already exists", domain.ErrConflict)
			default:
				return fmt.Errorf("%w: duplicate value", domain.ErrConflict)
			}
		case "23503": // foreign_key_violation
			return fmt.Errorf("%w: referenced record does not exist", domain.ErrNotFound)
		}
	}

	return err
}

func requireAffected(tag pgconn.CommandTag) error {
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: record not found", domain.ErrNotFound)
	}
	return nil
}
