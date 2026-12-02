package store

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
)

func seedCustomer(t *testing.T, tx pgx.Tx, id int, fullName string, address string, phone string) {
	t.Helper()
	query := `INSERT INTO customers (id, full_name, address, phone) VALUES ($1, $2, $3, $4)`
	_, err := tx.Exec(context.Background(), query, id, fullName, address, phone)
	if err != nil {
		t.Fatalf("error creating seed customer: %v", err)
	}
}
