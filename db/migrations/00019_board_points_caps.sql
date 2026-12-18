-- +goose Up

CREATE TABLE board_points_settings (
    board_id            uuid PRIMARY KEY REFERENCES boards (id) ON DELETE CASCADE,
    points_cap          numeric(12,2) CHECK (points_cap IS NULL OR points_cap >= 0),
    points_cap_mode     text NOT NULL DEFAULT 'warn' CHECK (points_cap_mode IN ('warn', 'block')),
    reset_every         integer CHECK (reset_every IS NULL OR (reset_every >= 1 AND reset_every <= 3650)),
    reset_unit          text CHECK (reset_unit IS NULL OR reset_unit IN ('day', 'week', 'month')),
    reset_at            timestamptz,
    period_started_at   timestamptz,
    updated_at          timestamptz NOT NULL DEFAULT now(),
    CHECK ((reset_every IS NULL AND reset_unit IS NULL) OR (reset_every IS NOT NULL AND reset_unit IS NOT NULL))
);

CREATE TABLE column_points_caps (
    column_id  uuid PRIMARY KEY REFERENCES columns (id) ON DELETE CASCADE,
    board_id   uuid NOT NULL REFERENCES boards (id) ON DELETE CASCADE,
    points_cap numeric(12,2) NOT NULL CHECK (points_cap >= 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down

DROP TABLE IF EXISTS column_points_caps;
DROP TABLE IF EXISTS board_points_settings;
