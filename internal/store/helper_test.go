package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

func seedProduct(t *testing.T, tx pgx.Tx, id int, CutName string, PricePerKilo decimal.Decimal, AvailableStock decimal.Decimal, IsActive bool) {
	t.Helper()
	query := `INSERT INTO products (id, cut_name, price_per_kilo, available_stock, is_active) VALUES ($1, $2, $3, $4, $5)`
	_, err := tx.Exec(context.Background(), query, id, CutName, PricePerKilo, AvailableStock, IsActive)
	if err != nil {
		t.Fatalf("error creating seed product: %v", err)
	}
}

func seedUser(t *testing.T, tx pgx.Tx, email string, fullname string) {
	t.Helper()
	query := `INSERT INTO users (email, full_name, password) VALUES ($1,$2,$3)`
	_, err := tx.Exec(context.Background(), query, email, fullname, "32904u02jr34hh349fu89h34uy")
	if err != nil {
		t.Fatalf("error creating seed user: %v", err)
	}
}

// seedSale inserts a sale transaction with explicit sale_type and created_at for store tests
func seedSale(t *testing.T, tx pgx.Tx, id int, totalAmount decimal.Decimal, status string, saleType string, createdAt time.Time) {
	t.Helper()
	query := `INSERT INTO sale_transactions (id, total_amount, created_at, status, sale_type) VALUES ($1, $2, $3, $4, $5)`
	_, err := tx.Exec(context.Background(), query, id, totalAmount, createdAt, status, saleType)
	if err != nil {
		t.Fatalf("error creating seed sale: %v", err)
	}
}

func seedCustomer(t *testing.T, tx pgx.Tx, id int, fullName string, address string, phone string) {
	t.Helper()
	query := `INSERT INTO customers (id, full_name, address, phone) VALUES ($1, $2, $3, $4)`
	_, err := tx.Exec(context.Background(), query, id, fullName, address, phone)
	if err != nil {
		t.Fatalf("error creating seed customer: %v", err)
	}
}

func seedTestUser(t *testing.T, tx pgx.Tx, id int, fullName string) {
	t.Helper()
	query := `INSERT INTO users (id, email, full_name, password, is_delivery) VALUES ($1, $2, $3, $4, $5)`
	email := fmt.Sprintf("driver%d@test.com", id)
	_, err := tx.Exec(context.Background(), query, id, email, fullName, "hashedpass", true)
	if err != nil {
		t.Fatalf("error seeding test user: %v", err)
	}
}

func seedTestSale(t *testing.T, tx pgx.Tx, id int, customerID int, totalAmount decimal.Decimal, status string) {
	t.Helper()
	query := `INSERT INTO sale_transactions (id, total_amount, status, sale_type, customer_id) VALUES ($1, $2, $3, $4, $5)`
	_, err := tx.Exec(context.Background(), query, id, totalAmount, status, "delivery", customerID)
	if err != nil {
		t.Fatalf("error seeding test sale_transaction: %v", err)
	}
}

func seedDeliveryOrder(t *testing.T, tx pgx.Tx, id int, saleID int, userID *int, deliveryStatus string) {
	t.Helper()
	query := `INSERT INTO delivery_orders (id, sale_id, user_id, delivery_status) VALUES ($1, $2, $3, $4)`
	_, err := tx.Exec(context.Background(), query, id, saleID, userID, deliveryStatus)
	if err != nil {
		t.Fatalf("error seeding test delivery_order: %v", err)
	}
}
