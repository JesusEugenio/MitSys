package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
)

type mockCustomerStore struct {
	customers  []models.Customer
	lastSearch string
	created    models.Customer
	updated    models.Customer
	deletedID  int
	err        error
}

func (m *mockCustomerStore) ListCustomers(ctx context.Context, search string) ([]models.Customer, error) {
	m.lastSearch = search
	if m.err != nil {
		return nil, m.err
	}
	return m.customers, nil
}

func (m *mockCustomerStore) GetCustomerByID(ctx context.Context, id int) (models.Customer, error) {
	if m.err != nil {
		return models.Customer{}, m.err
	}
	for _, c := range m.customers {
		if c.ID == id {
			return c, nil
		}
	}
	return models.Customer{}, fmt.Errorf("customer not found")
}

func (m *mockCustomerStore) CreateCustomer(ctx context.Context, c models.Customer) (int, error) {
	if m.err != nil {
		return -1, m.err
	}
	m.created = c
	return 1, nil
}

func (m *mockCustomerStore) UpdateCustomer(ctx context.Context, c models.Customer) error {
	if m.err != nil {
		return m.err
	}
	m.updated = c
	return nil
}

func (m *mockCustomerStore) DeleteCustomer(ctx context.Context, id int) error {
	if m.err != nil {
		return m.err
	}
	m.deletedID = id
	return nil
}

func TestServiceCreateCustomer(t *testing.T) {
	testCases := []struct {
		name      string
		customer  models.Customer
		storeErr  error
		wantError bool
	}{
		{
			name: "success | create customer",
			customer: models.Customer{
				FullName: "Juan De Los Juanes",
				Address:  "Av. Universidad 123",
				Phone:    "4581214605",
			},
			wantError: false,
		},
		{
			name: "error | datastore failure",
			customer: models.Customer{
				FullName: "Juan De Los Juanes",
				Address:  "Av. Universidad 123",
				Phone:    "4581214605",
			},
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCustomerStore{err: tc.storeErr}
			svc := NewCustomerService(mock)

			id, err := svc.CreateCustomer(context.Background(), tc.customer)
			if (err != nil) != tc.wantError {
				t.Fatalf("CreateCustomer() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && id != 1 {
				t.Fatalf("CreateCustomer() id = %d, want 1", id)
			}
		})
	}
}

func TestServiceUpdateCustomer(t *testing.T) {
	testCases := []struct {
		name      string
		customer  models.Customer
		storeErr  error
		wantError bool
	}{
		{
			name: "success | update customer",
			customer: models.Customer{
				ID:       10,
				FullName: "Ana Liza",
				Address:  "Francisco Villa 206",
				Phone:    "4581214605",
			},
			wantError: false,
		},
		{
			name: "error | datastore failure",
			customer: models.Customer{
				ID:       10,
				FullName: "Ana Liza",
				Address:  "Francisco Villa 206",
				Phone:    "4581214605",
			},
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCustomerStore{err: tc.storeErr}
			svc := NewCustomerService(mock)

			err := svc.UpdateCustomer(context.Background(), tc.customer)
			if (err != nil) != tc.wantError {
				t.Fatalf("UpdateCustomer() error = %v, wantErr = %v", err, tc.wantError)
			}
		})
	}
}

func TestServiceListCustomers(t *testing.T) {
	testCases := []struct {
		name      string
		search    string
		storeErr  error
		wantError bool
	}{
		{
			name:      "success | list customers",
			search:    "Luis",
			wantError: false,
		},
		{
			name:      "error | datastore failure",
			search:    "Luis",
			storeErr:  fmt.Errorf("db error"),
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCustomerStore{
				customers: []models.Customer{{ID: 1, FullName: "Luis Luisardo"}},
				err:       tc.storeErr,
			}
			svc := NewCustomerService(mock)

			_, err := svc.ListCustomers(context.Background(), tc.search)
			if (err != nil) != tc.wantError {
				t.Fatalf("ListCustomers() error = %v, wantErr = %v", err, tc.wantError)
			}

			if !tc.wantError && mock.lastSearch != "Luis" {
				t.Fatalf("ListCustomers() search = %q, want %q", mock.lastSearch, "Luis")
			}
		})
	}
}

func TestServiceGetCustomerByID(t *testing.T) {
	testCases := []struct {
		name      string
		id        int
		wantError bool
	}{
		{
			name:      "success | get existing customer",
			id:        5,
			wantError: false,
		},
		{
			name:      "error | customer not found in datastore",
			id:        999,
			wantError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockCustomerStore{
				customers: []models.Customer{{ID: 5, FullName: "Don Cocardo", IsActive: true}},
			}
			svc := NewCustomerService(mock)

			_, err := svc.GetCustomerByID(context.Background(), tc.id)
			if (err != nil) != tc.wantError {
				t.Fatalf("GetCustomerByID() error = %v, wantErr = %v", err, tc.wantError)
			}
		})
	}
}

func TestServiceDeleteCustomer(t *testing.T) {
	testCases := []struct {
		name      string
		id        int
		storeErr  error
		wantError bool
	}{
		{
			name:      "success | delete customer",
			id:        5,
			wantError: false,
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
			mock := &mockCustomerStore{err: tc.storeErr}
			svc := NewCustomerService(mock)

			err := svc.DeleteCustomer(context.Background(), tc.id)
			if (err != nil) != tc.wantError {
				t.Fatalf("DeleteCustomer() error = %v, wantErr = %v", err, tc.wantError)
			}
		})
	}
}
