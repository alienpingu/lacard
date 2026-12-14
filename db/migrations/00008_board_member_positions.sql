-- +goose Up

ALTER TABLE board_members ADD COLUMN position bigint NOT NULL DEFAULT 0;

-- Backfill per-user order from the previous creation-date order.
WITH ranked AS (
    SELECT board_id,
           user_id,
           row_number() OVER (PARTITION BY user_id ORDER BY created_at DESC, board_id) * 1024 AS pos
    FROM board_members
)
UPDATE board_members m
SET position = r.pos
FROM ranked r
WHERE m.board_id = r.board_id AND m.user_id = r.user_id;

CREATE INDEX board_members_user_position_idx ON board_members (user_id, position, board_id);

-- +goose Down

DROP INDEX IF EXISTS board_members_user_position_idx;
ALTER TABLE board_members DROP COLUMN IF EXISTS position;
