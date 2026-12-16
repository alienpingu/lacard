-- +goose Up

CREATE TABLE spaces (
    id         uuid PRIMARY KEY,
    name       text NOT NULL,
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE space_members (
    space_id   uuid NOT NULL REFERENCES spaces (id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role       text NOT NULL CHECK (role IN ('owner', 'member')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (space_id, user_id)
);
CREATE UNIQUE INDEX space_members_one_owner_idx ON space_members (space_id) WHERE role = 'owner';
CREATE INDEX space_members_user_idx ON space_members (user_id);

ALTER TABLE boards
    ADD COLUMN space_id uuid REFERENCES spaces (id) ON DELETE SET NULL,
    ADD COLUMN space_position bigint NOT NULL DEFAULT 0;

CREATE INDEX boards_space_position_idx ON boards (space_id, space_position, id);

-- Sidebar order is per user and independent from direct membership so boards
-- visible through a space can be reordered too.
CREATE TABLE board_order (
    user_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    board_id uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    position bigint NOT NULL,
    PRIMARY KEY (user_id, board_id)
);

INSERT INTO board_order (user_id, board_id, position)
SELECT user_id, board_id, position FROM board_members;

CREATE INDEX board_order_user_position_idx ON board_order (user_id, position, board_id);

-- +goose Down

DROP TABLE IF EXISTS board_order;
DROP INDEX IF EXISTS boards_space_position_idx;
ALTER TABLE boards
    DROP COLUMN IF EXISTS space_position,
    DROP COLUMN IF EXISTS space_id;
DROP TABLE IF EXISTS space_members;
DROP TABLE IF EXISTS spaces;
