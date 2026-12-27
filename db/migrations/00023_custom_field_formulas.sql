-- +goose Up

ALTER TABLE board_custom_fields
    ADD COLUMN expression text NOT NULL DEFAULT '';

ALTER TABLE board_custom_fields
    DROP CONSTRAINT IF EXISTS board_custom_fields_field_type_check;
ALTER TABLE board_custom_fields
    ADD CONSTRAINT board_custom_fields_field_type_check
    CHECK (field_type IN ('text', 'number', 'formula'));

-- +goose Down

ALTER TABLE board_custom_fields DROP COLUMN IF EXISTS expression;
