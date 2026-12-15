package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/shopspring/decimal"
)

func TestCreateSale(t *testing.T) {
	testCases := []struct {
		name       string
		weightSold decimal.Decimal
		status     string
		saleType   string
		wantError  bool
	}{
		{
			name:       "success | create in_store sale",
			weightSold: decimal.NewFromFloat(2.0),
			status:     "paid",
			saleType:   "in_store",
			wantError:  false,
		},
		{
			name:       "success | create delivery sale",
			weightSold: decimal.NewFromFloat(1.5),
			status:     "pending",
			saleType:   "delivery",
			wantError:  false,
		},
		{
			name:       "error | insufficient stock",
			weightSold: decimal.NewFromFloat(20.0),
			status:     "paid",
			saleType:   "in_store",
			wantError:  true,
		},
		{
			name:       "error | invalid status violates check constraint",
			weightSold: decimal.NewFromFloat(1.0),
			status:     "invalid_status",
			saleType:   "in_store",
			wantError:  true,
		},
		{
			name:       "error | invalid sale_type violates check constraint",
			weightSold: decimal.NewFromFloat(1.0),
			status:     "paid",
			saleType:   "online",
			wantError:  true,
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

			invStore := NewInventory(tx)
			productID, err := invStore.CreateProduct(context.Background(), models.Product{
				CutName:        "Arrachera Test",
				PricePerKilo:   decimal.NewFromFloat(200.00),
				AvailableStock: decimal.NewFromFloat(10.0),
			})
			if err != nil {
				t.Fatalf("error seeding product: %v", err)
			}

			sale := models.Sale{
				Status:   tc.status,
				SaleType: tc.saleType,
				SaleProducts: []models.SaleProduct{
					{
						Product:    models.Product{ID: productID},
						WeightSold: tc.weightSold,
					},
				},
			}

			store := NewSaleStore(tx)
			id, err := store.CreateSale(context.Background(), sale)

			if (err != nil) != tc.wantError {
				t.Fatalf("CreateSale() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && (id == nil || *id == 0) {
				t.Fatal("CreateSale() returned nil or zero ID")
			}
		})
	}
}

func TestGetSaleByID(t *testing.T) {
	createdAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	testCases := []struct {
		name      string
		seed      bool
		id        int
		wantError bool
	}{
		{
			name:      "success | get existing sale",
			seed:      true,
			id:        100,
			wantError: false,
		},
		{
			name:      "error | sale not found",
			seed:      false,
			id:        999,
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

			if tc.seed {
				seedSale(t, tx, tc.id, decimal.NewFromFloat(250.00), "paid", "in_store", createdAt)
			}

			store := NewSaleStore(tx)
			sale, err := store.GetSaleByID(context.Background(), tc.id)
			if (err != nil) != tc.wantError {
				t.Fatalf("GetSaleByID() error = %v, wantErr = %v", err, tc.wantError)
			}

			if tc.wantError && !errors.Is(err, ErrSaleNotFound) {
				t.Fatalf("GetSaleByID() error = %v, want ErrSaleNotFound", err)
			}

			if !tc.wantError && (sale == nil || sale.ID != tc.id) {
				t.Fatalf("GetSaleByID() got = %+v, want ID = %d", sale, tc.id)
			}
		})
	}
}

func TestListSales(t *testing.T) {
	day1 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 12, 2, 14, 30, 0, 0, time.UTC)

	testCases := []struct {
		name      string
		status    string
		date      string
		wantCount int
	}{
		{
			name:      "success | list all sales",
			status:    "",
			date:      "",
			wantCount: 2,
		},
		{
			name:      "success | filter sales by status",
			status:    "paid",
			date:      "",
			wantCount: 1,
		},
		{
			name:      "success | filter sales by date",
			status:    "",
			date:      "2026-12-01",
			wantCount: 1,
		},
		{
			name:      "success | filter sales by status and date",
			status:    "pending",
			date:      "2026-12-02",
			wantCount: 1,
		},
		{
			name:      "success | filter sales by date with no results",
			status:    "",
			date:      "2000-01-01",
			wantCount: 0,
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

			seedSale(t, tx, 201, decimal.NewFromFloat(150.00), "paid", "in_store", day1)
			seedSale(t, tx, 202, decimal.NewFromFloat(400.00), "pending", "delivery", day2)

			store := NewSaleStore(tx)
			list, err := store.ListSales(context.Background(), tc.status, tc.date)
			if err != nil {
				t.Fatalf("ListSales() unexpected error: %v", err)
			}

			if list == nil || len(*list) != tc.wantCount {
				t.Fatalf("ListSales() len = %v, want %d", list, tc.wantCount)
			}
		})
	}
}

func TestUpdateSale(t *testing.T) {
	createdAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	testCases := []struct {
		name      string
		seed      bool
		id        int
		wantError bool
	}{
		{
			name:      "success | update existing sale",
			seed:      true,
			id:        300,
			wantError: false,
		},
		{
			name:      "error | sale not found",
			seed:      false,
			id:        999,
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

			if tc.seed {
				seedSale(t, tx, tc.id, decimal.NewFromFloat(100.00), "pending", "in_store", createdAt)
			}

			store := NewSaleStore(tx)
			err = store.UpdateSaleStatus(context.Background(), tc.id, "paid")

			if (err != nil) != tc.wantError {
				t.Fatalf("UpdateSale() error = %v, wantErr = %v", err, tc.wantError)
			}
		})
	}
}

func TestCancelSale(t *testing.T) {
	testCases := []struct {
		name      string
		seed      bool
		id        int
		wantError bool
	}{
		{
			name:      "success | soft cancel existing sale and restore stock",
			seed:      true,
			wantError: false,
		},
		{
			name:      "error | sale not found",
			seed:      false,
			id:        999,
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

			store := NewSaleStore(tx)
			invStore := NewInventory(tx)
			saleID := tc.id
			var productID int

			if tc.seed {
				productID, err = invStore.CreateProduct(context.Background(), models.Product{
					CutName:        "Costilla Test",
					PricePerKilo:   decimal.NewFromFloat(180.00),
					AvailableStock: decimal.NewFromFloat(10.0),
				})
				if err != nil {
					t.Fatalf("error seeding product: %v", err)
				}

				createdID, err := store.CreateSale(context.Background(), models.Sale{
					Status:   "paid",
					SaleType: "in_store",
					SaleProducts: []models.SaleProduct{
						{Product: models.Product{ID: productID}, WeightSold: decimal.NewFromFloat(2.0)},
					},
				})
				if err != nil {
					t.Fatalf("error creating sale for cancel test: %v", err)
				}
				saleID = *createdID
			}

			err = store.CancelSale(context.Background(), saleID)
			if (err != nil) != tc.wantError {
				t.Fatalf("CancelSale() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError {
				sale, err := store.GetSaleByID(context.Background(), saleID)
				if err != nil {
					t.Fatalf("GetSaleByID() after cancel unexpected error: %v", err)
				}
				if sale == nil || sale.Status != "cancelled" {
					t.Fatalf("CancelSale() status = %+v, want %q", sale, "cancelled")
				}
			}
		})
	}
}