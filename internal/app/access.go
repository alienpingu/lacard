package app

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// Access centralizes board permission checks.
type Access struct {
	boards BoardRepository
}

func NewAccess(boards BoardRepository) Access {
	return Access{boards: boards}
}

// Reader requires a member (or owner) who may read.
func (a Access) Reader(ctx context.Context, actor Identity, boardID uuid.UUID) (domain.Role, error) {
	if !actor.CanRead() {
		return "", domain.ErrForbidden
	}
	role, err := a.boards.Role(ctx, boardID, actor.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			// Do not reveal whether the board exists.
			return "", domain.ErrForbidden
		}
		return "", err
	}
	return role, nil
}

// Writer requires a member who may mutate board content.
func (a Access) Writer(ctx context.Context, actor Identity, boardID uuid.UUID) (domain.Role, error) {
	if !actor.CanWrite() {
		return "", domain.ErrForbidden
	}
	return a.Reader(ctx, actor, boardID)
}

// Owner requires the board owner.
func (a Access) Owner(ctx context.Context, actor Identity, boardID uuid.UUID) (domain.Role, error) {
	role, err := a.Writer(ctx, actor, boardID)
	if err != nil {
		return "", err
	}
	if !role.CanManage() {
		return "", domain.ErrForbidden
	}
	return role, nil
}
