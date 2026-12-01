package store

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

func seedProduct(t *testing.T, tx pgx.Tx, id int, CutName string, PricePerKilo decimal.Decimal, AvailableStock decimal.Decimal, isActive bool) {
	t.Helper()
	query := `INSERT INTO products (id, cut_name, price_per_kilo, available_stock, is_active) VALUES ($1, $2, $3, $4, $5)`
	_, err := tx.Exec(context.Background(), query, id, CutName, PricePerKilo, AvailableStock, isActive)
	if err != nil {
		t.Fatalf("error creating seed product: %v", err)
	}
}
