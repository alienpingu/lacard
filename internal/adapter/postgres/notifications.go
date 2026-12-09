package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateNotification inserts one notification for one recipient.
func (s *Store) CreateNotification(ctx context.Context, notification domain.Notification) error {
	payload := notification.Payload
	if payload == nil {
		payload = map[string]any{}
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = s.q(ctx).Exec(ctx, `
		INSERT INTO notifications (id, user_id, kind, payload, read_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, notification.ID, notification.UserID, notification.Kind, raw, notification.ReadAt, notification.CreatedAt)
	return writeError(err)
}

// NotificationsByUser lists a recipient's notifications, newest first.
func (s *Store) NotificationsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.Notification, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, user_id, kind, payload, read_at, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []domain.Notification
	for rows.Next() {
		var notification domain.Notification
		var payload []byte
		if err := rows.Scan(&notification.ID, &notification.UserID, &notification.Kind,
			&payload, &notification.ReadAt, &notification.CreatedAt); err != nil {
			return nil, err
		}
		notification.Payload = map[string]any{}
		if len(payload) > 0 {
			_ = json.Unmarshal(payload, &notification.Payload)
		}
		notifications = append(notifications, notification)
	}
	return notifications, rows.Err()
}

// UnreadNotificationCount counts unread notifications for a recipient.
func (s *Store) UnreadNotificationCount(ctx context.Context, userID uuid.UUID) (int, error) {
	var count int
	err := s.q(ctx).QueryRow(ctx, `
		SELECT count(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL
	`, userID).Scan(&count)
	return count, err
}

// MarkNotificationRead marks one notification read, scoped to its recipient.
func (s *Store) MarkNotificationRead(ctx context.Context, userID, id uuid.UUID, at time.Time) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE notifications SET read_at = $3
		WHERE id = $1 AND user_id = $2 AND read_at IS NULL
	`, id, userID, at)
	if err != nil {
		return writeError(err)
	}
	if tag.RowsAffected() == 0 {
		// Either already read or not owned; both are safe no-ops for the caller.
		var exists bool
		if err := s.q(ctx).QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM notifications WHERE id = $1 AND user_id = $2)`, id, userID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return domain.ErrNotFound
		}
	}
	return nil
}

// MarkAllNotificationsRead clears a recipient's unread notifications.
func (s *Store) MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID, at time.Time) error {
	_, err := s.q(ctx).Exec(ctx, `
		UPDATE notifications SET read_at = $2 WHERE user_id = $1 AND read_at IS NULL
	`, userID, at)
	return err
}

// NotificationPreferences returns explicit preferences; missing kinds use defaults.
func (s *Store) NotificationPreferences(ctx context.Context, userID uuid.UUID) (map[string]bool, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT kind, enabled FROM notification_preferences WHERE user_id = $1
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	preferences := make(map[string]bool)
	for rows.Next() {
		var kind string
		var enabled bool
		if err := rows.Scan(&kind, &enabled); err != nil {
			return nil, err
		}
		preferences[kind] = enabled
	}
	return preferences, rows.Err()
}

// SetNotificationPreference upserts one preference.
func (s *Store) SetNotificationPreference(ctx context.Context, userID uuid.UUID, kind string, enabled bool, at time.Time) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO notification_preferences (user_id, kind, enabled, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, kind) DO UPDATE SET enabled = EXCLUDED.enabled, updated_at = EXCLUDED.updated_at
	`, userID, kind, enabled, at)
	return writeError(err)
}
