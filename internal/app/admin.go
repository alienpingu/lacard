package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// AdminCreateUserCommand creates an account from the admin section.
type AdminCreateUserCommand struct {
	Email       string
	Password    string
	DisplayName string
	IsAdmin     bool
}

// AdminUpdateUserCommand applies partial account edits. Nil leaves a field unchanged.
type AdminUpdateUserCommand struct {
	DisplayName *string
	IsAdmin     *bool
	Disabled    *bool
	Password    *string
}

func requireAdmin(actor Identity, write bool) error {
	if !actor.IsAdmin {
		return domain.ErrForbidden
	}
	if write {
		if !actor.CanWrite() {
			return domain.ErrForbidden
		}
	} else if !actor.CanRead() {
		return domain.ErrForbidden
	}
	return nil
}

// ListUsers returns accounts matching query for admins.
func (s *AuthService) ListUsers(ctx context.Context, actor Identity, query string) ([]domain.User, error) {
	if err := requireAdmin(actor, false); err != nil {
		return nil, err
	}
	return s.users.ListUsers(ctx, strings.TrimSpace(query), 200)
}

// CreateUser creates an account from the admin section.
func (s *AuthService) CreateUser(ctx context.Context, actor Identity, cmd AdminCreateUserCommand) (domain.User, error) {
	if err := requireAdmin(actor, true); err != nil {
		return domain.User{}, err
	}
	email := domain.NormalizeEmail(cmd.Email)
	if err := domain.ValidateEmail(email); err != nil {
		return domain.User{}, err
	}
	displayName := domain.NormalizeDisplayName(cmd.DisplayName)
	if err := domain.ValidateDisplayName(displayName); err != nil {
		return domain.User{}, err
	}
	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return domain.User{}, err
	}
	hash, err := s.hasher.Hash(cmd.Password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}
	id, err := s.ids.New()
	if err != nil {
		return domain.User{}, fmt.Errorf("generate user id: %w", err)
	}
	now := s.clock.Now()
	user := domain.User{
		ID:           id,
		Email:        email,
		DisplayName:  displayName,
		PasswordHash: hash,
		IsAdmin:      cmd.IsAdmin,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.users.CreateUser(ctx, user); err != nil {
		return domain.User{}, err
	}
	return user, nil
}

// UpdateUser edits, disables, promotes, or resets a user's password.
func (s *AuthService) UpdateUser(ctx context.Context, actor Identity, userID uuid.UUID, cmd AdminUpdateUserCommand) (domain.User, error) {
	if err := requireAdmin(actor, true); err != nil {
		return domain.User{}, err
	}
	target, err := s.users.UserByID(ctx, userID)
	if err != nil {
		return domain.User{}, err
	}
	if cmd.DisplayName != nil {
		name := domain.NormalizeDisplayName(*cmd.DisplayName)
		if err := domain.ValidateDisplayName(name); err != nil {
			return domain.User{}, err
		}
		target.DisplayName = name
	}
	if cmd.Disabled != nil && *cmd.Disabled && target.ID == actor.UserID {
		return domain.User{}, domain.Invalid("disabled", "you cannot disable your own account")
	}
	if cmd.IsAdmin != nil && !*cmd.IsAdmin && target.IsAdmin && target.Active() {
		count, err := s.users.CountAdmins(ctx)
		if err != nil {
			return domain.User{}, err
		}
		if count <= 1 {
			return domain.User{}, fmt.Errorf("%w: at least one active admin is required", domain.ErrConflict)
		}
	}
	if cmd.Disabled != nil && *cmd.Disabled && target.IsAdmin && target.Active() {
		count, err := s.users.CountAdmins(ctx)
		if err != nil {
			return domain.User{}, err
		}
		if count <= 1 {
			return domain.User{}, fmt.Errorf("%w: at least one active admin is required", domain.ErrConflict)
		}
	}
	passwordChanged := false
	if cmd.Password != nil {
		if err := domain.ValidatePassword(*cmd.Password); err != nil {
			return domain.User{}, err
		}
		hash, err := s.hasher.Hash(*cmd.Password)
		if err != nil {
			return domain.User{}, fmt.Errorf("hash password: %w", err)
		}
		target.PasswordHash = hash
		passwordChanged = true
	}
	if cmd.IsAdmin != nil {
		target.IsAdmin = *cmd.IsAdmin
	}
	now := s.clock.Now()
	if cmd.Disabled != nil {
		if *cmd.Disabled {
			if target.DisabledAt == nil {
				target.DisabledAt = &now
			}
		} else {
			target.DisabledAt = nil
		}
	}
	target.UpdatedAt = now
	updated, err := s.users.UpdateUser(ctx, target)
	if err != nil {
		return domain.User{}, err
	}
	if (cmd.Disabled != nil && *cmd.Disabled) || passwordChanged {
		_ = s.sessions.DeleteUserSessions(ctx, target.ID)
	}
	return updated, nil
}

// EnsureBootstrapAdmin creates the initial admin account when it does not exist.
func (s *AuthService) EnsureBootstrapAdmin(ctx context.Context, email, password, displayName string) error {
	email = domain.NormalizeEmail(email)
	if email == "" {
		return nil
	}
	if err := domain.ValidateEmail(email); err != nil {
		return err
	}
	if _, err := s.users.UserByEmail(ctx, email); err == nil {
		return s.BootstrapAdminEmails(ctx, []string{email})
	} else if !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	if err := domain.ValidatePassword(password); err != nil {
		return err
	}
	if strings.TrimSpace(displayName) == "" {
		displayName = "Admin"
	}
	if err := domain.ValidateDisplayName(displayName); err != nil {
		return err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	id, err := s.ids.New()
	if err != nil {
		return fmt.Errorf("generate user id: %w", err)
	}
	now := s.clock.Now()
	return s.users.CreateUser(ctx, domain.User{
		ID: id, Email: email, DisplayName: strings.TrimSpace(displayName),
		PasswordHash: hash, IsAdmin: true, CreatedAt: now, UpdatedAt: now,
	})
}

// BootstrapAdminEmails promotes existing accounts whose emails are configured.
func (s *AuthService) BootstrapAdminEmails(ctx context.Context, emails []string) error {
	if len(emails) == 0 {
		return nil
	}
	users, err := s.users.ListUsers(ctx, "", 200)
	if err != nil {
		return err
	}
	wanted := make(map[string]bool, len(emails))
	for _, email := range emails {
		normalized := domain.NormalizeEmail(email)
		if normalized != "" {
			wanted[normalized] = true
		}
	}
	if len(wanted) == 0 {
		return nil
	}
	for _, user := range users {
		if !wanted[user.Email] || user.IsAdmin {
			continue
		}
		user.IsAdmin = true
		user.UpdatedAt = s.clock.Now()
		if _, err := s.users.UpdateUser(ctx, user); err != nil && !errors.Is(err, domain.ErrNotFound) {
			return err
		}
	}
	return nil
}
