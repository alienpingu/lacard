-- +goose Up

ALTER TABLE cards
    ADD COLUMN start_at           timestamptz,
    ADD COLUMN estimate           numeric(10, 2),
    ADD COLUMN blocked_by_card_id uuid;

ALTER TABLE cards
    ADD CONSTRAINT cards_estimate_check
        CHECK (estimate IS NULL OR estimate >= 0),
    ADD CONSTRAINT cards_schedule_check
        CHECK (start_at IS NULL OR due_at IS NULL OR start_at <= due_at),
    ADD CONSTRAINT cards_not_blocked_by_self_check
        CHECK (blocked_by_card_id IS NULL OR blocked_by_card_id <> id),
    -- The composite key keeps the blocker on the same board. The column list
    -- makes ON DELETE SET NULL clear only blocked_by_card_id, not board_id.
    ADD CONSTRAINT cards_blocked_by_fk
        FOREIGN KEY (board_id, blocked_by_card_id)
        REFERENCES cards (board_id, id)
        ON DELETE SET NULL (blocked_by_card_id);

CREATE INDEX cards_blocked_by_idx ON cards (blocked_by_card_id)
    WHERE blocked_by_card_id IS NOT NULL;

-- +goose Down

DROP INDEX IF EXISTS cards_blocked_by_idx;

ALTER TABLE cards
    DROP CONSTRAINT IF EXISTS cards_blocked_by_fk,
    DROP CONSTRAINT IF EXISTS cards_not_blocked_by_self_check,
    DROP CONSTRAINT IF EXISTS cards_schedule_check,
    DROP CONSTRAINT IF EXISTS cards_estimate_check,
    DROP COLUMN IF EXISTS blocked_by_card_id,
    DROP COLUMN IF EXISTS estimate,
    DROP COLUMN IF EXISTS start_at;
