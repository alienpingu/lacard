-- +goose Up

ALTER TABLE cards ADD COLUMN archived_at timestamptz;

CREATE INDEX cards_board_archived_idx ON cards (board_id, archived_at);

-- +goose Down

DROP INDEX IF EXISTS cards_board_archived_idx;
ALTER TABLE cards DROP COLUMN IF EXISTS archived_at;
