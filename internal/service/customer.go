package service

import (
	"context"
	"fmt"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/store"
)

type CustomerService interface {
	ListCustomers(ctx context.Context, search string) ([]models.Customer, error)
	GetCustomerByID(ctx context.Context, id int) (models.Customer, error)
	CreateCustomer(ctx context.Context, c models.Customer) (int, error)
	UpdateCustomer(ctx context.Context, c models.Customer) error
	DeleteCustomer(ctx context.Context, id int) error
}

type customerService struct {
	CustomerStore store.CustomerStore
}

func NewCustomerService(s store.CustomerStore) CustomerService {
	return &customerService{CustomerStore: s}
}

func (s customerService) ListCustomers(ctx context.Context, search string) ([]models.Customer, error) {
	customers, err := s.CustomerStore.ListCustomers(ctx, search)
	if err != nil {
		return nil, fmt.Errorf("error listing customers in datastore: %w", err)
	}

	return customers, nil
}

func (s customerService) GetCustomerByID(ctx context.Context, id int) (models.Customer, error) {
	customer, err := s.CustomerStore.GetCustomerByID(ctx, id)
	if err != nil {
		return models.Customer{}, fmt.Errorf("error getting customer by id in datastore: %w", err)
	}

	return customer, nil
}

func (s customerService) CreateCustomer(ctx context.Context, c models.Customer) (int, error) {
	id, err := s.CustomerStore.CreateCustomer(ctx, c)
	if err != nil {
		return -1, fmt.Errorf("error creating customer in datastore: %w", err)
	}

	return id, nil
}

func (s customerService) UpdateCustomer(ctx context.Context, c models.Customer) error {
	err := s.CustomerStore.UpdateCustomer(ctx, c)
	if err != nil {
		return fmt.Errorf("error updating customer in datastore: %w", err)
	}

	return nil
}

func (s customerService) DeleteCustomer(ctx context.Context, id int) error {
	err := s.CustomerStore.DeleteCustomer(ctx, id)
	if err != nil {
		return fmt.Errorf("error deleting customer in datastore: %w", err)
	}

	return nil
}
