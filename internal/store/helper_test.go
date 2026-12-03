package store

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
)

func seedUser(t *testing.T, tx pgx.Tx, email string, fullname string) {
	t.Helper()
	query := `INSERT INTO users (email, full_name, password) VALUES ($1,$2,$3)`
	_, err := tx.Exec(context.Background(), query, email, fullname, "32904u02jr34hh349fu89h34uy")
	if err != nil {
		t.Fatalf("error creating seed user: %v", err)
	}
}
