-- +goose Up

ALTER TABLE boards ADD COLUMN issue_url text;

-- +goose Down

ALTER TABLE boards DROP COLUMN IF EXISTS issue_url;
