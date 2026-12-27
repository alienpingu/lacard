-- +goose Up

CREATE TABLE card_assignees (
    card_id    uuid NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (card_id, user_id)
);

CREATE INDEX card_assignees_user_idx ON card_assignees (user_id);

INSERT INTO card_assignees (card_id, user_id, created_at)
SELECT id, assignee_id, updated_at
FROM cards
WHERE assignee_id IS NOT NULL
ON CONFLICT (card_id, user_id) DO NOTHING;

-- +goose Down

DROP TABLE IF EXISTS card_assignees;
