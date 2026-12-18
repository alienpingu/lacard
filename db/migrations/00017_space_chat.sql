-- +goose Up

CREATE TABLE space_chat_messages (
    id         uuid PRIMARY KEY,
    space_id   uuid NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    author_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    body       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX space_chat_messages_space_created_idx ON space_chat_messages (space_id, created_at, id);

ALTER TABLE chat_reads DROP CONSTRAINT IF EXISTS chat_reads_conversation_kind_check;
ALTER TABLE chat_reads
    ADD CONSTRAINT chat_reads_conversation_kind_check CHECK (conversation_kind IN ('board', 'space'));

-- +goose Down

DROP TABLE IF EXISTS space_chat_messages;
ALTER TABLE chat_reads DROP CONSTRAINT IF EXISTS chat_reads_conversation_kind_check;
ALTER TABLE chat_reads
    ADD CONSTRAINT chat_reads_conversation_kind_check CHECK (conversation_kind IN ('board'));
