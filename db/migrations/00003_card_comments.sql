-- +goose Up

CREATE TABLE card_comments (
    id         uuid PRIMARY KEY,
    board_id   uuid NOT NULL,
    card_id    uuid NOT NULL,
    author_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    body       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    -- The composite key keeps comments on cards from the same board.
    FOREIGN KEY (board_id, card_id) REFERENCES cards (board_id, id) ON DELETE CASCADE
);

CREATE INDEX card_comments_card_created_idx ON card_comments (card_id, created_at, id);
CREATE INDEX card_comments_board_idx ON card_comments (board_id);

-- +goose Down

DROP TABLE IF EXISTS card_comments;
