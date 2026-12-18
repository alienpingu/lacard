-- +goose Up

DROP TABLE IF EXISTS dm_messages;
DROP TABLE IF EXISTS dm_conversations;
DELETE FROM chat_reads WHERE conversation_kind = 'dm';
ALTER TABLE chat_reads DROP CONSTRAINT IF EXISTS chat_reads_conversation_kind_check;
ALTER TABLE chat_reads
    ADD CONSTRAINT chat_reads_conversation_kind_check CHECK (conversation_kind IN ('board'));

-- +goose Down

ALTER TABLE chat_reads DROP CONSTRAINT IF EXISTS chat_reads_conversation_kind_check;
ALTER TABLE chat_reads
    ADD CONSTRAINT chat_reads_conversation_kind_check CHECK (conversation_kind IN ('board', 'dm'));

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
