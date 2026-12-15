package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
)

type mockDeliveryOrderStore struct {
	orders      []*models.Order
	lastStatus  string
	created     *models.Order
	updated     *models.Order
	cancelledID int
	err         error
}

func (m *mockDeliveryOrderStore) CreateDeliveryOrder(ctx context.Context, dO *models.Order) (int, error) {
	if m.err != nil {
		return -1, m.err
	}
	m.created = dO
	return 1, nil
}

func (m *mockDeliveryOrderStore) SearchDeliveryOrder(ctx context.Context, id int) (*models.Order, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, o := range m.orders {
		if o.ID == id {
			return o, nil
		}
	}
	return nil, fmt.Errorf("delivery order not found")
}

func (m *mockDeliveryOrderStore) ListDeliveryOrder(ctx context.Context, statusFilter string) ([]*models.Order, error) {
	m.lastStatus = statusFilter
	if m.err != nil {
		return nil, m.err
	}
	return m.orders, nil
}

func (m *mockDeliveryOrderStore) UpdateDeliveryOrder(ctx context.Context, dO *models.Order) error {
	if m.err != nil {
		return m.err
	}
	m.updated = dO
	return nil
}

func (m *mockDeliveryOrderStore) CancelDeliveryOrder(ctx context.Context, id int) error {
	if m.err != nil {
		return m.err
	}
	m.cancelledID = id
	return nil
}

func TestServiceCreateDeliveryOrder(t *testing.T) {
	testCases := []struct {
		name       string
		order      *models.Order
		storeErr   error
		wantStatus string
		wantError  bool
	}{
		{
			name: "success | create delivery order defaults to pending",
			order: &models.Order{
				Sale: models.Sale{ID: 10},
				User: &models.User{ID: 2},
			},
			wantStatus: "pending",
			wantError:  false,
		},
		{
			name: "success | create delivery order with explicit valid status",
			order: &models.Order{
				Sale:           models.Sale{ID: 10},
				DeliveryStatus: "in_transit",
			},
			wantStatus: "in_transit",
			wantError:  false,
		},
		{
			name:      "error | nil order",
			order:     nil,
			wantError: true,
		},
		{
			name: "error | invalid sale_id",
			order: &models.Order{
				Sale: models.Sale{ID: 0},
			},
			wantError: true,
		},
		{
			name: "error | invalid delivery status",
			order: &models.Order{
				Sale:           models.Sale{ID: 10},
				DeliveryStatus: "invalid_status",
			},
			wantError: true,
		},
		{
			name: "error | datastore failure",
			order: &models.Order{
				Sale: models.Sale{ID: 10},
			},
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockDeliveryOrderStore{err: tc.storeErr}
			saleMock := &mockSaleStore{
				sales: []models.Sale{{ID: 10, SaleType: "delivery", Status: "pending"}},
			}
			svc := NewDeliveryOrderService(mock, saleMock)

			id, err := svc.CreateDeliveryOrder(context.Background(), tc.order)
			if (err != nil) != tc.wantError {
				t.Fatalf("CreateDeliveryOrder() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError {
				if id != 1 {
					t.Fatalf("CreateDeliveryOrder() id = %d, want 1", id)
				}
				if mock.created.DeliveryStatus != tc.wantStatus {
					t.Fatalf("CreateDeliveryOrder() status = %q, want %q", mock.created.DeliveryStatus, tc.wantStatus)
				}
			}
		})
	}
}

func TestServiceSearchDeliveryOrder(t *testing.T) {
	testCases := []struct {
		name      string
		id        int
		storeErr  error
		wantError bool
	}{
		{
			name:      "success | get existing delivery order",
			id:        5,
			wantError: false,
		},
		{
			name:      "error | invalid order id",
			id:        0,
			wantError: true,
		},
		{
			name:      "error | delivery order not found in datastore",
			id:        999,
			wantError: true,
		},
		{
			name:      "error | datastore failure",
			id:        5,
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockDeliveryOrderStore{
				orders: []*models.Order{{ID: 5, DeliveryStatus: "pending"}},
				err:    tc.storeErr,
			}
			svc := NewDeliveryOrderService(mock, &mockSaleStore{})

			order, err := svc.SearchDeliveryOrder(context.Background(), tc.id)
			if (err != nil) != tc.wantError {
				t.Fatalf("SearchDeliveryOrder() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && (order == nil || order.ID != tc.id) {
				t.Fatalf("SearchDeliveryOrder() got = %+v, want ID = %d", order, tc.id)
			}
		})
	}
}

func TestServiceListDeliveryOrder(t *testing.T) {
	testCases := []struct {
		name         string
		statusFilter string
		storeErr     error
		wantError    bool
	}{
		{
			name:         "success | list all delivery orders",
			statusFilter: "",
			wantError:    false,
		},
		{
			name:         "success | filter delivery orders by status",
			statusFilter: "pending",
			wantError:    false,
		},
		{
			name:         "error | invalid status filter",
			statusFilter: "unknown",
			wantError:    true,
		},
		{
			name:         "error | datastore failure",
			statusFilter: "delivered",
			storeErr:     fmt.Errorf("db error"),
			wantError:    true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockDeliveryOrderStore{
				orders: []*models.Order{{ID: 1, DeliveryStatus: "pending"}},
				err:    tc.storeErr,
			}
			svc := NewDeliveryOrderService(mock, &mockSaleStore{})

			_, err := svc.ListDeliveryOrder(context.Background(), tc.statusFilter)
			if (err != nil) != tc.wantError {
				t.Fatalf("ListDeliveryOrder() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && mock.lastStatus != tc.statusFilter {
				t.Fatalf("ListDeliveryOrder() statusFilter = %q, want %q", mock.lastStatus, tc.statusFilter)
			}
		})
	}
}

func TestServiceUpdateDeliveryOrder(t *testing.T) {
	testCases := []struct {
		name      string
		order     *models.Order
		storeErr  error
		wantError bool
	}{
		{
			name: "success | update delivery order",
			order: &models.Order{
				ID:             10,
				DeliveryStatus: "delivered",
				User:           &models.User{ID: 3},
			},
			wantError: false,
		},
		{
			name:      "error | nil order",
			order:     nil,
			wantError: true,
		},
		{
			name: "error | invalid order id",
			order: &models.Order{
				ID:             0,
				DeliveryStatus: "delivered",
			},
			wantError: true,
		},
		{
			name: "error | invalid delivery status",
			order: &models.Order{
				ID:             10,
				DeliveryStatus: "invalid",
			},
			wantError: true,
		},
		{
			name: "error | datastore failure",
			order: &models.Order{
				ID:             10,
				DeliveryStatus: "in_transit",
			},
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockDeliveryOrderStore{err: tc.storeErr}
			saleMock := &mockSaleStore{
				sales: []models.Sale{{ID: 10, SaleType: "delivery", Status: "pending"}},
			}
			svc := NewDeliveryOrderService(mock, saleMock)

			err := svc.UpdateDeliveryOrder(context.Background(), tc.order)
			if (err != nil) != tc.wantError {
				t.Fatalf("UpdateDeliveryOrder() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && mock.updated.ID != tc.order.ID {
				t.Fatalf("UpdateDeliveryOrder() updated ID = %d, want %d", mock.updated.ID, tc.order.ID)
			}
		})
	}
}

func TestServiceCancelDeliveryOrder(t *testing.T) {
	testCases := []struct {
		name      string
		id        int
		storeErr  error
		wantError bool
	}{
		{
			name:      "success | cancel delivery order",
			id:        7,
			wantError: false,
		},
		{
			name:      "error | invalid order id",
			id:        -1,
			wantError: true,
		},
		{
			name:      "error | datastore failure",
			id:        7,
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockDeliveryOrderStore{err: tc.storeErr}
			saleMock := &mockSaleStore{
				sales: []models.Sale{{ID: 10, SaleType: "delivery", Status: "pending"}},
			}
			svc := NewDeliveryOrderService(mock, saleMock)

			err := svc.CancelDeliveryOrder(context.Background(), tc.id)
			if (err != nil) != tc.wantError {
				t.Fatalf("CancelDeliveryOrder() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && mock.cancelledID != tc.id {
				t.Fatalf("CancelDeliveryOrder() cancelledID = %d, want %d", mock.cancelledID, tc.id)
			}
		})
	}
}
