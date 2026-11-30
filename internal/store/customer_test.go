package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
)

func TestCreateCustomer(t *testing.T) {
	testCases := []struct {
		name      string
		customer  models.Customer
		wantError bool
	}{
		{
			name: "success | create new customer",
			customer: models.Customer{
				FullName: "Juan De los Juanes",
				Address:  "Av. Universidad 123, Aguascalientes",
				Phone:    "4581214605",
			},
			wantError: false,
		},
		{
			name: "error | full_name exceeds 60 characters",
			customer: models.Customer{
				FullName: strings.Repeat("A", 61),
				Address:  "Calle Centro 45",
				Phone:    "4581214605",
			},
			wantError: true,
		},
		{
			name: "error | phone exceeds 20 characters",
			customer: models.Customer{
				FullName: "María Lopez",
				Address:  "Calle Norte 10",
				Phone:    strings.Repeat("1", 21),
			},
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := testPool.Begin(context.Background())
			if err != nil {
				t.Fatalf("error initializing transaction for test: %v", err)
			}
			t.Cleanup(func() {
				err = tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			store := NewCustomerStore(tx)
			id, err := store.CreateCustomer(context.Background(), tc.customer)

			if (err != nil) != tc.wantError {
				t.Fatalf("CreateCustomer() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && id == 0 {
				t.Fatal("CreateCustomer() returned zero ID")
			}
		})
	}
}

func TestGetCustomerByID(t *testing.T) {
	testCases := []struct {
		name      string
		setup     func(t *testing.T, tx pgx.Tx, id int, fullName string, address string, phone string, isActive bool)
		id        int
		isActive  bool
		wantError bool
	}{
		{
			name:      "success | get existing active customer",
			setup:     seedCustomer,
			id:        100,
			isActive:  true,
			wantError: false,
		},
		{
			name:      "error | customer is inactive",
			setup:     seedCustomer,
			id:        101,
			isActive:  false,
			wantError: true,
		},
		{
			name:      "error | customer not found",
			setup:     nil,
			id:        999,
			isActive:  true,
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := testPool.Begin(context.Background())
			if err != nil {
				t.Fatalf("error initializing transaction for test: %v", err)
			}
			t.Cleanup(func() {
				err = tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			if tc.setup != nil {
				tc.setup(t, tx, tc.id, "Carlos Ruiz", "Blvd. Zacatecas 500", "4581214605", tc.isActive)
			}

			store := NewCustomerStore(tx)
			customer, err := store.GetCustomerByID(context.Background(), tc.id)
			if (err != nil) != tc.wantError {
				t.Fatalf("GetCustomerByID() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && customer.ID != tc.id {
				t.Fatalf("GetCustomerByID() got ID = %d, want %d", customer.ID, tc.id)
			}
		})
	}
}

func TestListCustomers(t *testing.T) {
	testCases := []struct {
		name      string
		setup     func(t *testing.T, tx pgx.Tx, id int, fullName string, address string, phone string, isActive bool)
		search    string
		wantCount int
	}{
		{
			name:      "success | list all active customers",
			setup:     seedCustomer,
			search:    "",
			wantCount: 2,
		},
		{
			name:      "success | filter customers by name",
			setup:     seedCustomer,
			search:    "ana",
			wantCount: 1,
		},
		{
			name:      "success | filter customers by phone",
			setup:     seedCustomer,
			search:    "2220002",
			wantCount: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := testPool.Begin(context.Background())
			if err != nil {
				t.Fatalf("error initializing transaction for test: %v", err)
			}
			t.Cleanup(func() {
				err = tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			if tc.setup != nil {
				tc.setup(t, tx, 201, "Ana Liza", "Dir 1", "4581214605", true)
				tc.setup(t, tx, 202, "Pedro Sánchez", "Dir 2", "4582220002", true)
				tc.setup(t, tx, 203, "Ana Inactiva", "Dir 3", "4581214605", false)
			}

			store := NewCustomerStore(tx)
			list, err := store.ListCustomers(context.Background(), tc.search)
			if err != nil {
				t.Fatalf("ListCustomers() unexpected error: %v", err)
			}

			if len(list) != tc.wantCount {
				t.Fatalf("ListCustomers() len = %d, want %d", len(list), tc.wantCount)
			}
		})
	}
}

func TestUpdateCustomer(t *testing.T) {
	testCases := []struct {
		name      string
		setup     func(t *testing.T, tx pgx.Tx, id int, fullName string, address string, phone string, isActive bool)
		id        int
		isActive  bool
		wantError bool
	}{
		{
			name:      "success | update existing active customer",
			setup:     seedCustomer,
			id:        300,
			isActive:  true,
			wantError: false,
		},
		{
			name:      "error | customer is inactive",
			setup:     seedCustomer,
			id:        301,
			isActive:  false,
			wantError: true,
		},
		{
			name:      "error | customer not found",
			setup:     nil,
			id:        999,
			isActive:  true,
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := testPool.Begin(context.Background())
			if err != nil {
				t.Fatalf("error initializing transaction for test: %v", err)
			}
			t.Cleanup(func() {
				err = tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			if tc.setup != nil {
				tc.setup(t, tx, tc.id, "Luis Torres", "Calle Vieja", "4581214605", tc.isActive)
			}

			store := NewCustomerStore(tx)
			err = store.UpdateCustomer(context.Background(), models.Customer{
				ID:       tc.id,
				FullName: "Luis Actualizado",
				Address:  "Calle Nueva",
				Phone:    "4496195622",
			})

			if (err != nil) != tc.wantError {
				t.Fatalf("UpdateCustomer() error = %v, wantErr = %v", err, tc.wantError)
			}
		})
	}
}

func TestDeleteCustomer(t *testing.T) {
	testCases := []struct {
		name      string
		setup     func(t *testing.T, tx pgx.Tx, id int, fullName string, address string, phone string, isActive bool)
		id        int
		isActive  bool
		wantError bool
	}{
		{
			name:      "success | deactivate existing active customer",
			setup:     seedCustomer,
			id:        400,
			isActive:  true,
			wantError: false,
		},
		{
			name:      "error | customer already inactive",
			setup:     seedCustomer,
			id:        401,
			isActive:  false,
			wantError: true,
		},
		{
			name:      "error | customer not found",
			setup:     nil,
			id:        999,
			isActive:  true,
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := testPool.Begin(context.Background())
			if err != nil {
				t.Fatalf("error initializing transaction for test: %v", err)
			}
			t.Cleanup(func() {
				err = tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			if tc.setup != nil {
				tc.setup(t, tx, tc.id, "Cliente a Desactivar", "Calle Sur", "4497776655", tc.isActive)
			}

			store := NewCustomerStore(tx)
			err = store.DeleteCustomer(context.Background(), tc.id)

			if (err != nil) != tc.wantError {
				t.Fatalf("DeleteCustomer() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError {
				_, getErr := store.GetCustomerByID(context.Background(), tc.id)
				if !errors.Is(getErr, fmt.Errorf("client not found")) {
					t.Fatalf("expected deactivated customer not to be found, got err = %v", getErr)
				}
			}
		})
	}
}
