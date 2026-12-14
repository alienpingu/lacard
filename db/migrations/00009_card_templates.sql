-- +goose Up

CREATE TABLE card_templates (
    id         uuid PRIMARY KEY,
    board_id   uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    name       text NOT NULL,
    payload    jsonb NOT NULL,
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (board_id, id)
);
CREATE INDEX card_templates_board_name_idx ON card_templates (board_id, lower(name));

-- +goose Down

DROP TABLE IF EXISTS card_templates;
