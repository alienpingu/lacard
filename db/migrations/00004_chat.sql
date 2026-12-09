-- +goose Up

CREATE TABLE chat_messages (
    id         uuid PRIMARY KEY,
    board_id   uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    author_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    body       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX chat_messages_board_created_idx ON chat_messages (board_id, created_at, id);

CREATE TABLE dm_conversations (
    id         uuid PRIMARY KEY,
    user_a     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    user_b     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT dm_conversations_order_check CHECK (user_a < user_b),
    CONSTRAINT dm_conversations_pair_key UNIQUE (user_a, user_b)
);
CREATE INDEX dm_conversations_user_a_idx ON dm_conversations (user_a);
CREATE INDEX dm_conversations_user_b_idx ON dm_conversations (user_b);

CREATE TABLE dm_messages (
    id              uuid PRIMARY KEY,
    conversation_id uuid NOT NULL REFERENCES dm_conversations (id) ON DELETE CASCADE,
    author_id       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    body            text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX dm_messages_conversation_created_idx ON dm_messages (conversation_id, created_at, id);

-- A single table tracks read cursors for board chat and direct messages.
CREATE TABLE chat_reads (
    user_id           uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    conversation_kind text NOT NULL CHECK (conversation_kind IN ('board', 'dm')),
    conversation_id   uuid NOT NULL,
    last_read_at      timestamptz NOT NULL,
    PRIMARY KEY (user_id, conversation_kind, conversation_id)
);

-- +goose Down

DROP TABLE IF EXISTS chat_reads;
DROP TABLE IF EXISTS dm_messages;
DROP TABLE IF EXISTS dm_conversations;
DROP TABLE IF EXISTS chat_messages;
