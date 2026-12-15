package store

import (
	"context"
	"errors"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/shopspring/decimal"
)

func TestCreateDeliveryOrder(t *testing.T) {
	testCases := []struct {
		name    string
		order   *models.Order
		wantErr error
	}{
		{
			name: "success | create delivery order with assigned driver",
			order: &models.Order{
				Sale: models.Sale{ID: 10},
				User: &models.User{ID: 20},
			},
			wantErr: nil,
		},
		{
			name: "success | create delivery order without assigned driver",
			order: &models.Order{
				Sale: models.Sale{ID: 10},
				User: nil,
			},
			wantErr: nil,
		},
		{
			name: "success | create delivery order with zero-value user struct",
			order: &models.Order{
				Sale: models.Sale{ID: 10},
				User: &models.User{ID: 0},
			},
			wantErr: nil,
		},
		{
			name: "error | sale_id does not exist",
			order: &models.Order{
				Sale: models.Sale{ID: 9999},
				User: nil,
			},
			wantErr: ErrForeignKeyViolation,
		},
		{
			name: "error | user_id does not exist",
			order: &models.Order{
				Sale: models.Sale{ID: 10},
				User: &models.User{ID: 9999},
			},
			wantErr: ErrForeignKeyViolation,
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

			seedCustomer(t, tx, 1, "Carlos Ruiz", "Av. Universidad 123", "4581214605")
			seedTestSale(t, tx, 10, 1, decimal.NewFromFloat(250.50), "paid")
			seedTestUser(t, tx, 20, "Repartidor Uno")

			store := NewDeliveryOrder(tx)
			id, err := store.CreateDeliveryOrder(context.Background(), tc.order)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("CreateDeliveryOrder() expected error %v, got: %v", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("CreateDeliveryOrder() unexpected error: %v", err)
			}

			if id <= 0 {
				t.Fatalf("CreateDeliveryOrder() returned invalid ID: %d", id)
			}
		})
	}
}

func TestSearchDeliveryOrder(t *testing.T) {
	driverID := 200

	testCases := []struct {
		name       string
		seedData   bool
		userID     *int
		id         int
		wantDriver bool
		wantErr    error
	}{
		{
			name:       "success | get existing delivery order with driver",
			seedData:   true,
			userID:     &driverID,
			id:         100,
			wantDriver: true,
			wantErr:    nil,
		},
		{
			name:       "success | get existing delivery order without driver",
			seedData:   true,
			userID:     nil,
			id:         101,
			wantDriver: false,
			wantErr:    nil,
		},
		{
			name:     "error | delivery order not found",
			seedData: false,
			id:       999,
			wantErr:  ErrNotFound,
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

			if tc.seedData {
				seedCustomer(t, tx, 100, "Ana Liza", "Blvd. Zacatecas 500", "4581214605")
				seedTestSale(t, tx, 100, 100, decimal.NewFromFloat(480.00), "paid")
				seedTestUser(t, tx, driverID, "Mario Repartidor")
				seedDeliveryOrder(t, tx, tc.id, 100, tc.userID, "pending")
			}

			store := NewDeliveryOrder(tx)
			order, err := store.SearchDeliveryOrder(context.Background(), tc.id)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("SearchDeliveryOrder() expected error %v, got: %v", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("SearchDeliveryOrder() unexpected error: %v", err)
			}

			if order == nil || order.ID != tc.id {
				t.Fatalf("SearchDeliveryOrder() got = %+v, want ID = %d", order, tc.id)
			}
			if tc.wantDriver && (order.User == nil || order.User.ID != driverID) {
				t.Fatalf("SearchDeliveryOrder() expected driver ID %d, got %+v", driverID, order.User)
			}
			if !tc.wantDriver && order.User != nil {
				t.Fatalf("SearchDeliveryOrder() expected nil driver, got %+v", order.User)
			}
		})
	}
}

func TestListDeliveryOrder(t *testing.T) {
	testCases := []struct {
		name         string
		statusFilter string
		wantCount    int
	}{
		{
			name:         "success | list all delivery orders",
			statusFilter: "",
			wantCount:    3,
		},
		{
			name:         "success | filter delivery orders by pending status",
			statusFilter: "pending",
			wantCount:    2,
		},
		{
			name:         "success | filter delivery orders by delivered status",
			statusFilter: "delivered",
			wantCount:    1,
		},
		{
			name:         "success | filter with no matching status",
			statusFilter: "cancelled",
			wantCount:    0,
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

			driverID := 300
			seedCustomer(t, tx, 300, "Pedro Sánchez", "Calle Norte 10", "4582220002")
			seedTestSale(t, tx, 301, 300, decimal.NewFromFloat(150.00), "paid")
			seedTestSale(t, tx, 302, 300, decimal.NewFromFloat(320.00), "paid")
			seedTestSale(t, tx, 303, 300, decimal.NewFromFloat(99.00), "paid")
			seedTestUser(t, tx, driverID, "Luis Repartidor")

			seedDeliveryOrder(t, tx, 1, 301, &driverID, "pending")
			seedDeliveryOrder(t, tx, 2, 302, nil, "pending")
			seedDeliveryOrder(t, tx, 3, 303, &driverID, "delivered")

			store := NewDeliveryOrder(tx)
			list, err := store.ListDeliveryOrder(context.Background(), tc.statusFilter)
			if err != nil {
				t.Fatalf("ListDeliveryOrder() unexpected error: %v", err)
			}

			if len(list) != tc.wantCount {
				t.Fatalf("ListDeliveryOrder() len = %d, want %d", len(list), tc.wantCount)
			}
		})
	}
}

func TestUpdateDeliveryOrder(t *testing.T) {
	testCases := []struct {
		name     string
		seedData bool
		update   *models.Order
		wantErr  error
	}{
		{
			name:     "success | update status and assign driver",
			seedData: true,
			update: &models.Order{
				ID:             400,
				DeliveryStatus: "in_transit",
				User:           &models.User{ID: 400},
			},
			wantErr: nil,
		},
		{
			name:     "success | update status and unassign driver",
			seedData: true,
			update: &models.Order{
				ID:             400,
				DeliveryStatus: "pending",
				User:           nil,
			},
			wantErr: nil,
		},
		{
			name:     "success | update status with zero-value user struct",
			seedData: true,
			update: &models.Order{
				ID:             400,
				DeliveryStatus: "pending",
				User:           &models.User{ID: 0},
			},
			wantErr: nil,
		},
		{
			name:     "error | invalid delivery status",
			seedData: true,
			update: &models.Order{
				ID:             400,
				DeliveryStatus: "invalid_status",
				User:           nil,
			},
			wantErr: ErrInternal,
		},
		{
			name:     "error | delivery order not found",
			seedData: false,
			update: &models.Order{
				ID:             999,
				DeliveryStatus: "delivered",
				User:           nil,
			},
			wantErr: ErrNotFound,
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

			if tc.seedData {
				seedCustomer(t, tx, 400, "Luis Torres", "Calle Vieja", "4581214605")
				seedTestSale(t, tx, 400, 400, decimal.NewFromFloat(500.00), "paid")
				seedTestUser(t, tx, 400, "Repartidor Cuatro")
				seedDeliveryOrder(t, tx, 400, 400, nil, "pending")
			}

			store := NewDeliveryOrder(tx)
			err = store.UpdateDeliveryOrder(context.Background(), tc.update)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("UpdateDeliveryOrder() expected error %v, got: %v", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("UpdateDeliveryOrder() unexpected error: %v", err)
			}
		})
	}
}

func TestCancelDeliveryOrder(t *testing.T) {
	testCases := []struct {
		name     string
		seedData bool
		id       int
		wantErr  error
	}{
		{
			name:     "success | cancel existing delivery order",
			seedData: true,
			id:       500,
			wantErr:  nil,
		},
		{
			name:     "error | delivery order not found",
			seedData: false,
			id:       999,
			wantErr:  ErrNotFound,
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

			if tc.seedData {
				seedCustomer(t, tx, 500, "Sofía Méndez", "Calle Sur 88", "4496195622")
				seedTestSale(t, tx, 500, 500, decimal.NewFromFloat(180.00), "paid")
				seedDeliveryOrder(t, tx, tc.id, 500, nil, "pending")
			}

			store := NewDeliveryOrder(tx)
			err = store.CancelDeliveryOrder(context.Background(), tc.id)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("CancelDeliveryOrder() expected error %v, got: %v", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("CancelDeliveryOrder() unexpected error: %v", err)
			}

			updated, err := store.SearchDeliveryOrder(context.Background(), tc.id)
			if err != nil {
				t.Fatalf("SearchDeliveryOrder() after cancel unexpected error: %v", err)
			}
			if updated.DeliveryStatus != "cancelled" {
				t.Fatalf("CancelDeliveryOrder() status = %q, want %q", updated.DeliveryStatus, "cancelled")
			}
		})
	}
}
