-- +goose Up

ALTER TABLE boards ADD COLUMN meet_url text;

-- +goose Down

ALTER TABLE boards DROP COLUMN IF EXISTS meet_url;
