package store

import (
	"context"
	"errors"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

func TestCreateProduct(t *testing.T) {
	testCases := []struct {
		name      string
		product   models.Product
		wantError bool
	}{
		{
			name: "success | create new product 'Arrachera'",
			product: models.Product{
				CutName:        "Arrachera",
				PricePerKilo:   decimal.NewFromFloat(231.24),
				AvailableStock: decimal.NewFromFloat(30.123),
			},
			wantError: false,
		},
		{
			name: "error | not correct number in PricePerKilo",
			product: models.Product{
				CutName:        "Solomillo",
				PricePerKilo:   decimal.NewFromFloat(2132123492083213.12),
				AvailableStock: decimal.NewFromFloat(21.213),
			},
			wantError: true,
		},
		{
			name: "error | not correct number in AvailableStock",
			product: models.Product{
				CutName:        "Milanesa de Pollo",
				PricePerKilo:   decimal.NewFromFloat(123.12),
				AvailableStock: decimal.NewFromFloat(1234349482734988230.123),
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
				err := tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			store := NewInventory(tx)
			id, err := store.CreateProduct(context.Background(), tc.product)

			if (err != nil) != tc.wantError {
				t.Fatalf("CreateProduct() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && id == 0 {
				t.Fatal("CreateProduct() returned zero ID")
			}
		})
	}
}

func TestViewProduct(t *testing.T) {
	testCases := []struct {
		name      string
		setup     func(t *testing.T, tx pgx.Tx, id int, CutName string, PricePerKilo decimal.Decimal, AvailableStock decimal.Decimal, IsActive bool)
		id        int
		isActive  bool
		wantError bool
	}{
		{
			name:      "success | get existing active product",
			setup:     seedProduct,
			id:        10,
			isActive:  true,
			wantError: false,
		},
		{
			name:      "error | product is inactive",
			setup:     seedProduct,
			id:        12,
			isActive:  false,
			wantError: true,
		},
		{
			name:      "error | product not found",
			setup:     nil,
			id:        100,
			isActive:  true,
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := testPool.Begin(context.Background())
			if err != nil {
				t.Fatalf("error  initializing transaction for test: %v", err)
			}
			t.Cleanup(func() {
				err = tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			if tc.setup != nil {
				tc.setup(t, tx, tc.id, "Filete", decimal.RequireFromString("170.99"), decimal.RequireFromString("10"), tc.isActive)
			}

			store := NewInventory(tx)
			product, err := store.ViewProduct(context.Background(), tc.id)

			if (err != nil) != tc.wantError {
				t.Fatalf("ViewProduct() error = %v, wantError = %v (got ID %d, want ID %d)", err, tc.wantError, product.ID, tc.id)
			}

			if !tc.wantError {
				if product.ID != tc.id {
					t.Errorf("got product.ID = %d, want %d", product.ID, tc.id)
				}
				if product.CutName != "Filete" {
					t.Errorf("got product.CutName = %q, want %q", product.CutName, "Filete")
				}
				if !product.IsActive {
					t.Errorf("got product.IsActive = false, want true")
				}
			}
		})
	}
}

func TestSearchProducts(t *testing.T) {
	testCases := []struct {
		name      string
		setup     func(t *testing.T, tx pgx.Tx)
		search    string
		wantIDs   []int
		wantError bool
	}{
		{
			name: "success | show all active product",
			setup: func(t *testing.T, tx pgx.Tx) {
				seedProduct(t, tx, 1, "Arrachera", decimal.RequireFromString("250.10"), decimal.RequireFromString("10"), true)
				seedProduct(t, tx, 2, "Ribeye", decimal.RequireFromString("120.00"), decimal.RequireFromString("34"), true)
				seedProduct(t, tx, 3, "Tuetano", decimal.RequireFromString("213.12"), decimal.RequireFromString("18"), false)
			},
			search:    "",
			wantIDs:   []int{1, 2},
			wantError: false,
		},
		{
			name: "success | filter products by name",
			setup: func(t *testing.T, tx pgx.Tx) {
				seedProduct(t, tx, 1, "Arrachera", decimal.RequireFromString("250.10"), decimal.RequireFromString("10"), true)
				seedProduct(t, tx, 2, "Ribeye", decimal.RequireFromString("120.00"), decimal.RequireFromString("34"), true)
				seedProduct(t, tx, 3, "Tuetano", decimal.RequireFromString("213.12"), decimal.RequireFromString("18"), true)
			},
			search:    "Arrachera",
			wantIDs:   []int{1},
			wantError: false,
		},
		{
			name: "success | filter products by id",
			setup: func(t *testing.T, tx pgx.Tx) {
				seedProduct(t, tx, 1, "Arrachera", decimal.RequireFromString("250.10"), decimal.RequireFromString("10"), true)
				seedProduct(t, tx, 2, "Ribeye", decimal.RequireFromString("120.00"), decimal.RequireFromString("34"), true)
				seedProduct(t, tx, 3, "Tuetano", decimal.RequireFromString("213.12"), decimal.RequireFromString("18"), true)
			},
			search:    "2",
			wantIDs:   []int{2},
			wantError: false,
		},
		{
			name: "success | no matching products returns empty slice",
			setup: func(t *testing.T, tx pgx.Tx) {
				seedProduct(t, tx, 1, "Arrachera", decimal.RequireFromString("250.10"), decimal.RequireFromString("10"), true)
				seedProduct(t, tx, 2, "Ribeye", decimal.RequireFromString("120.00"), decimal.RequireFromString("34"), true)
				seedProduct(t, tx, 3, "Tuetano", decimal.RequireFromString("213.12"), decimal.RequireFromString("18"), false)
			},
			search:    "Inexistente",
			wantIDs:   []int{},
			wantError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := testPool.Begin(context.Background())
			if err != nil {
				t.Fatalf("error  initializing transaction for test: %v", err)
			}
			t.Cleanup(func() {
				err = tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			if tc.setup != nil {
				tc.setup(t, tx)
			}

			store := NewInventory(tx)
			got, err := store.SearchProducts(context.Background(), tc.search)

			if (err != nil) != tc.wantError {
				t.Fatalf("SearchProduct() error = %v, wantError = %v ", err, tc.wantError)
			}

			if !tc.wantError {
				if len(got) != len(tc.wantIDs) {
					t.Fatalf("got %d products, want %d (products %+v)", len(got), len(tc.wantIDs), got)
				}
				for i, wantID := range tc.wantIDs {
					if got[i].ID != wantID {
						t.Errorf("got[%d].ID = %d, want %d", i, got[i].ID, wantID)
					}
					if !got[i].IsActive {
						t.Errorf("got[%d].IsActive = false, want true", i)
					}
				}
			}
		})
	}
}

func TestUpdateProduct(t *testing.T) {
	testCases := []struct {
		name      string
		setup     func(t *testing.T, tx pgx.Tx, id int, CutName string, PricePerKilo decimal.Decimal, AvailableStock decimal.Decimal, isActive bool)
		id        int
		isActive  bool
		wantError bool
	}{
		{
			name:      "success | update existing product",
			setup:     seedProduct,
			id:        100,
			isActive:  true,
			wantError: false,
		},
		{
			name:      "error | product is inactive",
			setup:     seedProduct,
			id:        101,
			isActive:  false,
			wantError: true,
		},
		{
			name:      "error | product not found",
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
				t.Fatalf("error  initializing transaction for test: %v", err)
			}
			t.Cleanup(func() {
				err = tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			if tc.setup != nil {
				tc.setup(t, tx, tc.id, "Membrillo", decimal.RequireFromString("99"), decimal.RequireFromString("14"), tc.isActive)
			}

			store := NewInventory(tx)
			err = store.UpdateProduct(context.Background(), tc.id, models.Product{
				ID:             tc.id,
				CutName:        "Membrillo actualizado",
				PricePerKilo:   decimal.RequireFromString("100"),
				AvailableStock: decimal.RequireFromString("12"),
				IsActive:       true,
			})

			if (err != nil) != tc.wantError {
				t.Fatalf("UpdateProduct() error = %v, wantError = %v ", err, tc.wantError)
			}
		})
	}
}

func TestDeleteProduct(t *testing.T) {
	testCases := []struct {
		name      string
		setup     func(t *testing.T, tx pgx.Tx, id int, CutName string, PricePerKilo decimal.Decimal, AvailableStock decimal.Decimal, isActive bool)
		id        int
		isActive  bool
		wantError bool
	}{
		{
			name:      "success | delete existing product",
			setup:     seedProduct,
			id:        200,
			isActive:  true,
			wantError: false,
		},
		{
			name:      "error | product is already inactive",
			setup:     seedProduct,
			id:        201,
			isActive:  false,
			wantError: true,
		},
		{
			name:      "error | product not found",
			setup:     nil,
			id:        999,
			isActive:  false,
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := testPool.Begin(context.Background())
			if err != nil {
				t.Fatalf("error  initializing transaction for test: %v", err)
			}
			t.Cleanup(func() {
				err = tx.Rollback(context.Background())
				if err != nil {
					t.Logf("error making rollback in transaction: %v", err)
				}
			})

			if tc.setup != nil {
				tc.setup(t, tx, tc.id, "Membrillo", decimal.RequireFromString("99"), decimal.RequireFromString("14"), tc.isActive)
			}

			store := NewInventory(tx)
			result, err := store.DeleteProduct(context.Background(), tc.id)

			if (err != nil) != tc.wantError {
				t.Fatalf("DeleteProduct() error = %v, wantError = %v ", err, tc.wantError)
			}

			if tc.wantError {
				if !errors.Is(err, ErrProductNotFound) {
					t.Fatalf("DeleteProduct() error = %v, wantError = %v ", err, ErrProductNotFound)
				}
				return
			}

			if !result {
				t.Errorf("DeleteProduct[%d] result = false, want false", tc.id)
			}
		})
	}
}
