package store

import (
	"context"
	"errors"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
)

func beginTestTx(t *testing.T) pgx.Tx {
	t.Helper()
	tx, err := testPool.Begin(t.Context())
	if err != nil {
		t.Fatalf("error initializing transaction for test: %v", err)
	}
	t.Cleanup(func() {
		if err := tx.Rollback(context.Background()); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			t.Logf("error making rollback in transaction: %v", err)
		}
	})
	return tx
}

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
			wantedError: ErrNotFound,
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

func TestGetUserByID(t *testing.T) {
	testCases := []struct {
		name        string
		seed        bool
		email       string
		fullName    string
		wantedError error
	}{
		{
			name:        "success | get existing user by ID",
			seed:        true,
			email:       "ruben@gmail.com",
			fullName:    "Ruben Altamira",
			wantedError: nil,
		},
		{
			name:        "error | user ID not found",
			seed:        false,
			wantedError: ErrNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx := beginTestTx(t)
			store := NewUserStore(tx)

			targetID := 999999
			if tc.seed {
				seedUser(t, tx, tc.email, tc.fullName)
				seeded, err := store.GetUserByEmail(t.Context(), tc.email)
				if err != nil {
					t.Fatalf("failed to fetch seeded user: %v", err)
				}
				targetID = seeded.ID
			}

			user, err := store.GetUserByID(t.Context(), targetID)
			if !errors.Is(err, tc.wantedError) {
				t.Fatalf("GetUserByID() error = %v, wantErr = %v", err, tc.wantedError)
			}
			if tc.wantedError != nil {
				return
			}
			if user.ID != targetID || user.Email != tc.email || user.FullName != tc.fullName {
				t.Errorf("GetUserByID() = %+v, want ID=%d Email=%q FullName=%q", user, targetID, tc.email, tc.fullName)
			}
		})
	}
}

func TestCreateUser(t *testing.T) {
	testCases := []struct {
		name        string
		setup       func(t *testing.T, tx pgx.Tx)
		user        models.User
		wantedError error
	}{
		{
			name:  "success | create new user",
			setup: func(t *testing.T, tx pgx.Tx) {},
			user: models.User{
				Email:    "nuevo@gmail.com",
				FullName: "Nuevo Usuario",
				Password: "hashedpassword123",
			},
			wantedError: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx := beginTestTx(t)
			tc.setup(t, tx)

			store := NewUserStore(tx)
			err := store.CreateUser(t.Context(), tc.user)
			if !errors.Is(err, tc.wantedError) {
				t.Fatalf("CreateUser() error = %v, wantErr = %v", err, tc.wantedError)
			}
			if tc.wantedError != nil {
				return
			}

			got, err := store.GetUserByEmail(t.Context(), tc.user.Email)
			if err != nil {
				t.Fatalf("expected created user to exist, got error: %v", err)
			}
			if got.FullName != tc.user.FullName {
				t.Errorf("CreateUser() stored FullName = %q, want %q", got.FullName, tc.user.FullName)
			}
		})
	}
}

func TestGetAllUsers(t *testing.T) {
	tx := beginTestTx(t)
	store := NewUserStore(tx)

	seedUser(t, tx, "uno@gmail.com", "Usuario Uno")
	seedUser(t, tx, "dos@gmail.com", "Usuario Dos")

	users, err := store.GetAllUsers(t.Context())
	if err != nil {
		t.Fatalf("GetAllUsers() unexpected error: %v", err)
	}
	if len(users) < 2 {
		t.Fatalf("GetAllUsers() len = %d, want at least 2", len(users))
	}
}

func TestUpdateUser(t *testing.T) {
	testCases := []struct {
		name        string
		seed        bool
		updated     models.User
		wantedError error
	}{
		{
			name: "success | update user fields and roles",
			seed: true,
			updated: models.User{
				Email:      "actualizado@gmail.com",
				FullName:   "Nombre Actualizado",
				IsAdmin:    true,
				IsCashier:  true,
				IsDelivery: false,
			},
			wantedError: nil,
		},
		{
			name: "error | update non-existent user",
			seed: false,
			updated: models.User{
				ID:       999999,
				Email:    "nadie@gmail.com",
				FullName: "Nadie",
			},
			wantedError: ErrNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx := beginTestTx(t)
			store := NewUserStore(tx)

			if tc.seed {
				seedUser(t, tx, "original@gmail.com", "Nombre Original")
				seeded, err := store.GetUserByEmail(t.Context(), "original@gmail.com")
				if err != nil {
					t.Fatalf("failed to fetch seeded user: %v", err)
				}
				tc.updated.ID = seeded.ID
			}

			err := store.UpdateUser(t.Context(), tc.updated)
			if !errors.Is(err, tc.wantedError) {
				t.Fatalf("UpdateUser() error = %v, wantErr = %v", err, tc.wantedError)
			}
			if tc.wantedError != nil {
				return
			}

			got, err := store.GetUserByID(t.Context(), tc.updated.ID)
			if err != nil {
				t.Fatalf("GetUserByID() after update failed: %v", err)
			}
			if got.Email != tc.updated.Email || got.FullName != tc.updated.FullName ||
				got.IsAdmin != tc.updated.IsAdmin || got.IsCashier != tc.updated.IsCashier ||
				got.IsDelivery != tc.updated.IsDelivery {
				t.Errorf("UpdateUser() got = %+v, want = %+v", got, tc.updated)
			}
		})
	}
}

func TestDeleteUser(t *testing.T) {
	testCases := []struct {
		name        string
		seed        bool
		wantedError error
	}{
		{
			name:        "success | delete existing user",
			seed:        true,
			wantedError: nil,
		},
		{
			name:        "error | delete non-existent user",
			seed:        false,
			wantedError: ErrNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx := beginTestTx(t)
			store := NewUserStore(tx)

			targetID := 999999
			if tc.seed {
				seedUser(t, tx, "borrar@gmail.com", "Para Borrar")
				seeded, err := store.GetUserByEmail(t.Context(), "borrar@gmail.com")
				if err != nil {
					t.Fatalf("failed to fetch seeded user: %v", err)
				}
				targetID = seeded.ID
			}

			err := store.DeleteUser(t.Context(), targetID)
			if !errors.Is(err, tc.wantedError) {
				t.Fatalf("DeleteUser() error = %v, wantErr = %v", err, tc.wantedError)
			}
			if tc.wantedError != nil {
				return
			}

			_, err = store.GetUserByID(t.Context(), targetID)
			if !errors.Is(err, ErrNotFound) {
				t.Errorf("expected ErrNotFound after DeleteUser, got %v", err)
			}
		})
	}
}
