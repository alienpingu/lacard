-- +goose Up

CREATE TABLE users (
    id            uuid PRIMARY KEY,
    email         text NOT NULL,
    display_name  text NOT NULL,
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));

CREATE TABLE sessions (
    id           uuid PRIMARY KEY,
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash   bytea NOT NULL UNIQUE,
    expires_at   timestamptz NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

CREATE TABLE api_tokens (
    id           uuid PRIMARY KEY,
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text NOT NULL,
    token_hash   bytea NOT NULL UNIQUE,
    prefix       text NOT NULL,
    scopes       text[] NOT NULL DEFAULT ARRAY['read', 'write']::text[],
    expires_at   timestamptz,
    last_used_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX api_tokens_user_id_idx ON api_tokens (user_id);

CREATE TABLE boards (
    id         uuid PRIMARY KEY,
    name       text NOT NULL,
    version    bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE board_members (
    board_id   uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role       text NOT NULL CHECK (role IN ('owner', 'member')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (board_id, user_id)
);
-- A board has exactly one owner.
CREATE UNIQUE INDEX board_members_one_owner_idx ON board_members (board_id) WHERE role = 'owner';
CREATE INDEX board_members_user_id_idx ON board_members (user_id);

CREATE TABLE columns (
    id         uuid PRIMARY KEY,
    board_id   uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    title      text NOT NULL,
    position   bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    -- Enables board-consistent composite foreign keys from cards.
    UNIQUE (board_id, id)
);
CREATE INDEX columns_board_position_idx ON columns (board_id, position, id);

CREATE TABLE cards (
    id          uuid PRIMARY KEY,
    board_id    uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    column_id   uuid,
    parent_id   uuid,
    title       text NOT NULL,
    description text NOT NULL DEFAULT '',
    position    bigint NOT NULL,
    due_at      timestamptz,
    done        boolean NOT NULL DEFAULT false,
    assignee_id uuid REFERENCES users (id) ON DELETE SET NULL,
    created_by  uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),

    -- Top-level cards live in a column; sub-cards live under a parent card.
    CONSTRAINT cards_placement_check CHECK ((parent_id IS NULL) = (column_id IS NOT NULL)),

    -- The composite keys make cross-board references impossible.
    FOREIGN KEY (board_id, column_id) REFERENCES columns (board_id, id) ON DELETE CASCADE,
    FOREIGN KEY (board_id, parent_id) REFERENCES cards (board_id, id) ON DELETE CASCADE,
    UNIQUE (board_id, id)
);
CREATE INDEX cards_column_position_idx ON cards (column_id, position, id) WHERE column_id IS NOT NULL;
CREATE INDEX cards_parent_position_idx ON cards (parent_id, position, id) WHERE parent_id IS NOT NULL;
CREATE INDEX cards_assignee_due_idx ON cards (assignee_id, due_at) WHERE done = false;
CREATE INDEX cards_due_idx ON cards (due_at) WHERE due_at IS NOT NULL AND done = false;

CREATE TABLE checklist_items (
    id         uuid PRIMARY KEY,
    card_id    uuid NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    text       text NOT NULL,
    done       boolean NOT NULL DEFAULT false,
    position   bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX checklist_items_card_position_idx ON checklist_items (card_id, position, id);

CREATE TABLE tags (
    id         uuid PRIMARY KEY,
    board_id   uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    name       text NOT NULL,
    color      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (board_id, id)
);
CREATE UNIQUE INDEX tags_board_name_lower_key ON tags (board_id, lower(name));

CREATE TABLE card_tags (
    board_id uuid NOT NULL,
    card_id  uuid NOT NULL,
    tag_id   uuid NOT NULL,
    PRIMARY KEY (card_id, tag_id),
    -- Both sides must belong to the same board.
    FOREIGN KEY (board_id, card_id) REFERENCES cards (board_id, id) ON DELETE CASCADE,
    FOREIGN KEY (board_id, tag_id) REFERENCES tags (board_id, id) ON DELETE CASCADE
);
CREATE INDEX card_tags_board_tag_idx ON card_tags (board_id, tag_id);

-- +goose Down

DROP TABLE IF EXISTS card_tags;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS checklist_items;
DROP TABLE IF EXISTS cards;
DROP TABLE IF EXISTS columns;
DROP TABLE IF EXISTS board_members;
DROP TABLE IF EXISTS boards;
DROP TABLE IF EXISTS api_tokens;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
