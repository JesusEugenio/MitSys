package store

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestGetUserByEmail(t *testing.T) {
	testCases := []struct {
		name        string
		setup       func(t *testing.T, tx pgx.Tx, email string, fullname string)
		email       string
		fullName    string
		wantedError error
	}{
		{
			name:        "succes | get user by email 'laura@gmail.com'",
			setup:       seedUser,
			email:       "laura@gmail.com",
			fullName:    "Laura Alvarez",
			wantedError: nil,
		},
		{
			name:        "error | user not found",
			setup:       func(t *testing.T, tx pgx.Tx, email string, fullname string) {},
			email:       "missing@gmail.com",
			wantedError: pgx.ErrNoRows,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := testPool.Begin(t.Context())
			if err != nil {
				t.Fatalf("error initializing transaction for test: %v", err)
			}
			t.Cleanup(func() {
				err = tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			// Create user in DB
			tc.setup(t, tx, tc.email, tc.fullName)

			// Get created user from DB
			store := NewUserStore(tx)
			user, err := store.GetUserByEmail(t.Context(), tc.email)

			if !errors.Is(err, tc.wantedError) {
				t.Fatalf("GetUserByEmail() error = %v, wantErr = %v", err, tc.wantedError)
			}

			if tc.wantedError != nil {
				return
			}

			if user == nil {
				t.Fatal("GetUserByEmail() returned nil user without error")
			}

			if user.Email != tc.email {
				t.Errorf("GetUserByEmail() email = %q, want %q", user.Email, tc.email)
			}

			if user.FullName != tc.fullName {
				t.Errorf("GetUserByEmail() fullname = %q, want %q", user.FullName, tc.fullName)
			}
		})
	}
}
