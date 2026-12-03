-- +goose Up
ALTER TABLE delivery_orders RENAME COLUMN delivery_id TO user_id;

-- +goose Down
SELECT 'down SQL query';
ALTER TABLE delivery_orders RENAME COLUMN user_id TO delivery_id;
