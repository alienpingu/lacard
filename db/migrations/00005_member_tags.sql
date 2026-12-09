-- +goose Up

CREATE TABLE member_tags (
    id         uuid PRIMARY KEY,
    board_id   uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    name       text NOT NULL,
    color      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (board_id, id)
);
CREATE UNIQUE INDEX member_tags_board_name_lower_key ON member_tags (board_id, lower(name));

CREATE TABLE member_tag_assignments (
    board_id   uuid NOT NULL,
    tag_id     uuid NOT NULL,
    user_id    uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tag_id, user_id),
    FOREIGN KEY (board_id, tag_id) REFERENCES member_tags (board_id, id) ON DELETE CASCADE,
    FOREIGN KEY (board_id, user_id) REFERENCES board_members (board_id, user_id) ON DELETE CASCADE
);
CREATE INDEX member_tag_assignments_board_user_idx ON member_tag_assignments (board_id, user_id);

-- +goose Down

DROP TABLE IF EXISTS member_tag_assignments;
DROP TABLE IF EXISTS member_tags;
