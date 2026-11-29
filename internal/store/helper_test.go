package store

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
)

func seedCustomer(t *testing.T, tx pgx.Tx, id int, fullName string, address string, phone string, isActive bool) {
	t.Helper()
	query := `INSERT INTO customers (id, full_name, address, phone, is_active) VALUES ($1, $2, $3, $4, $5)`
	_, err := tx.Exec(context.Background(), query, id, fullName, address, phone, isActive)
	if err != nil {
		t.Fatalf("error creating seed customer: %v", err)
	}
}
