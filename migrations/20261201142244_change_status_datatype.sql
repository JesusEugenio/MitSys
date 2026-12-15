-- +goose Up
ALTER TABLE delivery_orders 
    ALTER COLUMN delivery_status DROP DEFAULT,
    ALTER COLUMN delivery_status TYPE VARCHAR(20) USING CASE 
        WHEN delivery_status IS TRUE THEN 'delivered' 
        ELSE 'pending' 
    END,
    ALTER COLUMN delivery_status SET DEFAULT 'pending',
    ADD CONSTRAINT check_delivery_status CHECK (delivery_status IN ('pending', 'in_transit', 'delivered','cancelled'));

-- +goose Down
ALTER TABLE delivery_orders 
    DROP CONSTRAINT IF EXISTS check_delivery_status,
    ALTER COLUMN delivery_status DROP DEFAULT,
    ALTER COLUMN delivery_status TYPE BOOLEAN USING (COALESCE(delivery_status = 'delivered', FALSE)),
    ALTER COLUMN delivery_status SET DEFAULT FALSE;