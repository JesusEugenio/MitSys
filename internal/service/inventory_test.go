package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/shopspring/decimal"
)

type mockInventoryStore struct {
	products   []models.Product
	lastSearch string
	created    models.Product
	updated    models.Product
	deleted    bool
	err        error
}

func (m *mockInventoryStore) SearchProducts(ctx context.Context, search string) ([]models.Product, error) {
	m.lastSearch = search
	if m.err != nil {
		return nil, m.err
	}
	return m.products, nil
}

func (m *mockInventoryStore) ViewProduct(ctx context.Context, id int) (*models.Product, error) {
	if m.err != nil {
		return nil, m.err
	}
	for i := range m.products {
		if m.products[i].ID == id {
			return &m.products[i], nil
		}
	}
	return nil, fmt.Errorf("product not found")
}

func (m *mockInventoryStore) CreateProduct(ctx context.Context, p models.Product) (int, error) {
	if m.err != nil {
		return 0, m.err
	}
	m.created = p
	id := 1
	return id, nil
}

func (m *mockInventoryStore) UpdateProduct(ctx context.Context, id int, p models.Product) error {
	if m.err != nil {
		return m.err
	}
	m.updated = p
	return nil
}

func (m *mockInventoryStore) DeleteProduct(ctx context.Context, id int) (bool, error) {
	if m.err != nil {
		return false, m.err
	}
	return true, nil
}

func TestServiceSearchProducts(t *testing.T) {
	allProducts := []models.Product{
		{ID: 1, CutName: "Chamorro"},
		{ID: 2, CutName: "Arrachera"},
	}

	testCases := []struct {
		name      string
		search    string
		products  []models.Product
		wantCount int
		storeErr  error
		wantError bool
	}{
		{
			name:      "success | show all actives products",
			search:    "",
			products:  allProducts,
			wantCount: 2,
			storeErr:  nil,
			wantError: false,
		},
		{
			name:      "success | show products that match the search",
			search:    "Chamorro",
			products:  []models.Product{{ID: 1, CutName: "Chamorro"}},
			wantCount: 1,
			storeErr:  nil,
			wantError: false,
		},
		{
			name:      "error | datastore failure",
			search:    "chamorro",
			products:  nil,
			wantCount: 0,
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockInventoryStore{
				products: tc.products,
				err:      tc.storeErr,
			}
			svc := NewInventoryService(mock)

			got, err := svc.SearchProducts(context.Background(), tc.search)
			if (err != nil) != tc.wantError {
				t.Fatalf("SearchProducts() error = %v, wantErr = %v", err, tc.wantError)
			}
			if mock.lastSearch != tc.search {
				t.Fatalf("SearchProducts() lastSearch = %q, want %q", mock.lastSearch, tc.search)
			}

			if !tc.wantError && len(got) != tc.wantCount {
				t.Fatalf("SearchProducts() len = %d, want %d", len(got), tc.wantCount)
			}
		})
	}
}

func TestServiceViewProduct(t *testing.T) {
	testCases := []struct {
		name    string
		id      int
		wantErr bool
	}{
		{
			name:    "success | get existing product",
			id:      2,
			wantErr: false,
		},
		{
			name:    "error | product not found",
			id:      100,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockInventoryStore{
				products: []models.Product{{ID: 2, CutName: "Chamorro"}},
			}
			svc := NewInventoryService(mock)

			_, err := svc.ViewProduct(context.Background(), tc.id)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ViewProduct() error = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

func TestServiceCreateProduct(t *testing.T) {
	testCases := []struct {
		name     string
		product  models.Product
		storeErr error
		wantErr  bool
	}{
		{
			name: "success | create product",
			product: models.Product{
				CutName:        "Tuetano",
				PricePerKilo:   decimal.RequireFromString("250.10"),
				AvailableStock: decimal.RequireFromString("25"),
				IsActive:       true,
			},
			storeErr: nil,
			wantErr:  false,
		},
		{
			name: "error | datastore failure",
			product: models.Product{
				CutName:        "Tuetano",
				PricePerKilo:   decimal.RequireFromString("250.10"),
				AvailableStock: decimal.RequireFromString("25"),
				IsActive:       true,
			},
			storeErr: fmt.Errorf("db error"),
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockInventoryStore{err: tc.storeErr}
			svc := NewInventoryService(mock)

			id, err := svc.CreateProduct(context.Background(), tc.product)
			if (err != nil) != tc.wantErr {
				t.Fatalf("CreateProduct() err = %v, wantErr = %v", err, tc.wantErr)
			}

			if !tc.wantErr && (id == 0 || id != 1) {
				t.Fatalf("CreateProduct() id = %v, want 1", id)
			}

			if !tc.wantErr && (mock.created.CutName != tc.product.CutName) {
				t.Fatalf("CreateProduct() name = %v, want = %v", mock.created.CutName, tc.product.CutName)
			}
		})
	}
}

func TestServiceUpdateProduct(t *testing.T) {
	testCases := []struct {
		name     string
		product  models.Product
		storeErr error
		wantErr  bool
	}{
		{
			name: "success | update product",
			product: models.Product{
				ID:             10,
				CutName:        "Alitas",
				PricePerKilo:   decimal.RequireFromString("92.11"),
				AvailableStock: decimal.RequireFromString("2"),
				IsActive:       true,
			},
			storeErr: nil,
			wantErr:  false,
		},
		{
			name: "error | datastore failure",
			product: models.Product{
				ID:             10,
				CutName:        "Alitas",
				PricePerKilo:   decimal.RequireFromString("92.11"),
				AvailableStock: decimal.RequireFromString("2"),
				IsActive:       true,
			},
			storeErr: fmt.Errorf("db error"),
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockInventoryStore{err: tc.storeErr}
			svc := NewInventoryService(mock)

			err := svc.UpdateProduct(context.Background(), tc.product.ID, tc.product)
			if (err != nil) != tc.wantErr {
				t.Fatalf("UpdateProduct() error = %v, wantError = %v", err, tc.wantErr)
			}
		})
	}
}

func TestServiceDeleteProduct(t *testing.T) {
	testCases := []struct {
		name     string
		product  models.Product
		deleted  bool
		storeErr error
		wantErr  bool
	}{
		{
			name: "success | delete product",
			product: models.Product{
				ID:             10,
				CutName:        "Alitas",
				PricePerKilo:   decimal.RequireFromString("92.11"),
				AvailableStock: decimal.RequireFromString("2"),
				IsActive:       true,
			},
			deleted:  true,
			storeErr: nil,
			wantErr:  false,
		},
		{
			name: "error | datastore failure",
			product: models.Product{
				ID:             10,
				CutName:        "Alitas",
				PricePerKilo:   decimal.RequireFromString("92.11"),
				AvailableStock: decimal.RequireFromString("2"),
				IsActive:       true,
			},
			deleted:  false,
			storeErr: fmt.Errorf("db error"),
			wantErr:  true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockInventoryStore{err: tc.storeErr}
			svc := NewInventoryService(mock)

			deleted, err := svc.DeleteProduct(context.Background(), tc.product.ID)
			if (err != nil) != tc.wantErr {
				t.Fatalf("DeleteProduct() error = %v, wantError = %v", err, tc.wantErr)
			}
			if !tc.wantErr && deleted != tc.deleted {
				t.Fatalf("DeleteProduct() deleted = %v, want = %v", deleted, tc.deleted)
			}
		})
	}
}
