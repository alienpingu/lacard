-- +goose Up

ALTER TABLE users
    ADD COLUMN is_admin boolean NOT NULL DEFAULT false,
    ADD COLUMN disabled_at timestamptz;

CREATE TABLE board_invites (
    id          uuid PRIMARY KEY,
    board_id    uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    email       text NOT NULL,
    role        text NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'member')),
    token_hash  bytea NOT NULL UNIQUE,
    created_by  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at  timestamptz NOT NULL,
    accepted_at timestamptz,
    accepted_by uuid REFERENCES users (id) ON DELETE SET NULL,
    revoked_at  timestamptz,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX board_invites_board_created_idx ON board_invites (board_id, created_at DESC);
CREATE INDEX board_invites_pending_idx ON board_invites (board_id) WHERE accepted_at IS NULL AND revoked_at IS NULL;

-- +goose Down

DROP TABLE IF EXISTS board_invites;
ALTER TABLE users
    DROP COLUMN IF EXISTS disabled_at,
    DROP COLUMN IF EXISTS is_admin;
