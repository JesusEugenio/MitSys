package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/shopspring/decimal"
)

type mockSaleStore struct {
	sales       []models.Sale
	lastStatus  string
	lastDate    string
	created     models.Sale
	updated     models.Sale
	cancelledID int
	err         error
}

func (m *mockSaleStore) ListSales(ctx context.Context, status string, date string) (*[]models.Sale, error) {
	m.lastStatus = status
	m.lastDate = date
	if m.err != nil {
		return nil, m.err
	}
	return &m.sales, nil
}

func (m *mockSaleStore) GetSaleByID(ctx context.Context, id int) (*models.Sale, error) {
	if m.err != nil {
		return nil, m.err
	}
	for i := range m.sales {
		if m.sales[i].ID == id {
			return &m.sales[i], nil
		}
	}
	return nil, ErrSaleNotFound
}

func (m *mockSaleStore) CreateSale(ctx context.Context, sale models.Sale) (*int, error) {
	if m.err != nil {
		return nil, m.err
	}
	m.created = sale
	id := 1
	return &id, nil
}

func (m *mockSaleStore) UpdateSale(ctx context.Context, sale models.Sale) error {
	if m.err != nil {
		return m.err
	}
	m.updated = sale
	return nil
}

func (m *mockSaleStore) CancelSale(ctx context.Context, id int) error {
	if m.err != nil {
		return m.err
	}
	m.cancelledID = id
	return nil
}

func TestServiceCreateSale(t *testing.T) {
	testCases := []struct {
		name      string
		sale      models.Sale
		storeErr  error
		wantError bool
	}{
		{
			name: "success | create valid in_store sale",
			sale: models.Sale{
				TotalAmount: decimal.NewFromFloat(150.00),
				Status:      "paid",
				SaleType:    "in_store",
			},
			wantError: false,
		},
		{
			name: "error | total_amount is zero",
			sale: models.Sale{
				TotalAmount: decimal.Zero,
				Status:      "paid",
				SaleType:    "in_store",
			},
			wantError: true,
		},
		{
			name: "error | invalid sale_type",
			sale: models.Sale{
				TotalAmount: decimal.NewFromFloat(150.00),
				Status:      "paid",
				SaleType:    "pickup",
			},
			wantError: true,
		},
		{
			name: "error | datastore failure",
			sale: models.Sale{
				TotalAmount: decimal.NewFromFloat(150.00),
				Status:      "paid",
				SaleType:    "delivery",
			},
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockSaleStore{err: tc.storeErr}
			svc := NewSaleService(mock)

			id, err := svc.CreateSale(context.Background(), tc.sale)
			if (err != nil) != tc.wantError {
				t.Fatalf("CreateSale() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && (id == nil || *id != 1) {
				t.Fatalf("CreateSale() id = %v, want 1", id)
			}
		})
	}
}

func TestServiceUpdateSale(t *testing.T) {
	testCases := []struct {
		name      string
		sale      models.Sale
		storeErr  error
		wantError bool
	}{
		{
			name: "success | update valid sale",
			sale: models.Sale{
				ID:          10,
				TotalAmount: decimal.NewFromFloat(200.50),
				Status:      "paid",
				SaleType:    "delivery",
			},
			wantError: false,
		},
		{
			name: "error | negative total_amount",
			sale: models.Sale{
				ID:          10,
				TotalAmount: decimal.NewFromFloat(-50.00),
				Status:      "paid",
				SaleType:    "in_store",
			},
			wantError: true,
		},
		{
			name: "error | invalid status",
			sale: models.Sale{
				ID:          10,
				TotalAmount: decimal.NewFromFloat(200.50),
				Status:      "unknown",
				SaleType:    "in_store",
			},
			wantError: true,
		},
		{
			name: "error | datastore failure",
			sale: models.Sale{
				ID:          10,
				TotalAmount: decimal.NewFromFloat(200.50),
				Status:      "paid",
				SaleType:    "in_store",
			},
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockSaleStore{err: tc.storeErr}
			svc := NewSaleService(mock)

			err := svc.UpdateSale(context.Background(), tc.sale)
			if (err != nil) != tc.wantError {
				t.Fatalf("UpdateSale() error = %v, wantErr = %v", err, tc.wantError)
			}
		})
	}
}

func TestServiceListSales(t *testing.T) {
	testCases := []struct {
		name      string
		status    string
		date      string
		storeErr  error
		wantError bool
	}{
		{
			name:      "success | list sales with filters",
			status:    "paid",
			date:      "2026-12-01",
			wantError: false,
		},
		{
			name:      "error | invalid status filter",
			status:    "invalid",
			date:      "",
			wantError: true,
		},
		{
			name:      "error | datastore failure",
			status:    "paid",
			date:      "",
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockSaleStore{
				sales: []models.Sale{{ID: 1, Status: "paid", SaleType: "in_store"}},
				err:   tc.storeErr,
			}
			svc := NewSaleService(mock)

			_, err := svc.ListSales(context.Background(), tc.status, tc.date)
			if (err != nil) != tc.wantError {
				t.Fatalf("ListSales() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && (mock.lastStatus != tc.status || mock.lastDate != tc.date) {
				t.Fatalf("ListSales() filters = (%q, %q), want (%q, %q)", mock.lastStatus, mock.lastDate, tc.status, tc.date)
			}
		})
	}
}

func TestServiceGetSaleByID(t *testing.T) {
	testCases := []struct {
		name      string
		id        int
		wantError bool
	}{
		{
			name:      "success | get existing sale",
			id:        5,
			wantError: false,
		},
		{
			name:      "error | sale not found in datastore",
			id:        999,
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockSaleStore{
				sales: []models.Sale{{ID: 5, Status: "paid", SaleType: "in_store"}},
			}
			svc := NewSaleService(mock)

			_, err := svc.GetSaleByID(context.Background(), tc.id)
			if (err != nil) != tc.wantError {
				t.Fatalf("GetSaleByID() error = %v, wantErr = %v", err, tc.wantError)
			}
		})
	}
}

func TestServiceCancelSale(t *testing.T) {
	testCases := []struct {
		name      string
		id        int
		storeErr  error
		wantError bool
	}{
		{
			name:      "success | cancel sale",
			id:        7,
			wantError: false,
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
			mock := &mockSaleStore{err: tc.storeErr}
			svc := NewSaleService(mock)

			err := svc.CancelSale(context.Background(), tc.id)
			if (err != nil) != tc.wantError {
				t.Fatalf("CancelSale() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && mock.cancelledID != tc.id {
				t.Fatalf("CancelSale() cancelledID = %d, want %d", mock.cancelledID, tc.id)
			}
		})
	}
}