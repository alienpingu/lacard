-- +goose Up

CREATE TABLE board_custom_fields (
    id         uuid PRIMARY KEY,
    board_id   uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    label      text NOT NULL,
    field_type text NOT NULL CHECK (field_type IN ('text', 'number')),
    required   boolean NOT NULL DEFAULT false,
    position   bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX board_custom_fields_board_idx ON board_custom_fields (board_id, position, created_at);
CREATE UNIQUE INDEX board_custom_fields_board_label_key
    ON board_custom_fields (board_id, lower(label));

CREATE TABLE card_custom_field_values (
    card_id    uuid NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    field_id   uuid NOT NULL REFERENCES board_custom_fields (id) ON DELETE CASCADE,
    value      text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (card_id, field_id)
);

-- +goose Down

DROP TABLE IF EXISTS card_custom_field_values;
DROP TABLE IF EXISTS board_custom_fields;
