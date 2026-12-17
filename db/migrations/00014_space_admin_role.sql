-- +goose Up

ALTER TABLE space_members DROP CONSTRAINT IF EXISTS space_members_role_check;
UPDATE space_members SET role = 'member' WHERE role NOT IN ('owner', 'admin', 'member');
ALTER TABLE space_members
    ADD CONSTRAINT space_members_role_check CHECK (role IN ('owner', 'admin', 'member'));

-- +goose Down

UPDATE space_members SET role = 'member' WHERE role = 'admin';
ALTER TABLE space_members DROP CONSTRAINT IF EXISTS space_members_role_check;
ALTER TABLE space_members
    ADD CONSTRAINT space_members_role_check CHECK (role IN ('owner', 'member'));
