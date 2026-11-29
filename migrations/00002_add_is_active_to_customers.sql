-- +goose Up
ALTER TABLE customers
ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE;

-- +goose Down
ALTER TABLE customers
DROP COLUMN IF EXISTS is_active;