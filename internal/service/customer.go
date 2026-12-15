package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/store"
)

type CustomerService interface {
	ListCustomers(ctx context.Context, search string) (*[]models.Customer, error)
	GetCustomerByID(ctx context.Context, id int) (*models.Customer, error)
	CreateCustomer(ctx context.Context, c models.Customer) (*int, error)
	UpdateCustomer(ctx context.Context, c models.Customer) error
}

type customerService struct {
	CustomerStore store.CustomerStore
}

func NewCustomerService(s store.CustomerStore) CustomerService {
	return &customerService{CustomerStore: s}
}

func (s *customerService) ListCustomers(ctx context.Context, search string) (*[]models.Customer, error) {
	customers, err := s.CustomerStore.ListCustomers(ctx, search)
	if err != nil {
		return nil, fmt.Errorf("customerService.ListCustomers : %w", err)
	}

	return customers, nil
}

func (s *customerService) GetCustomerByID(ctx context.Context, id int) (*models.Customer, error) {
	customer, err := s.CustomerStore.GetCustomerByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("%w : %w", ErrCustomerNotFound, err)
		}
		return nil, fmt.Errorf("customerService.GetCustomerByID : %w", err)
	}

	return customer, nil
}

func (s *customerService) CreateCustomer(ctx context.Context, c models.Customer) (*int, error) {
	fullName := strings.TrimSpace(c.FullName)
	address := strings.TrimSpace(c.Address)
	phone := strings.TrimSpace(c.Phone)

	switch {
	case fullName == "" || address == "" || phone == "":
		return nil, ErrInvalidCustomerData
	case utf8.RuneCountInString(fullName) > 60:
		return nil, ErrCustomerFullNameTooLong
	case utf8.RuneCountInString(address) > 255:
		return nil, ErrCustomerAddressTooLong
	case utf8.RuneCountInString(phone) > 20:
		return nil, ErrCustomerPhoneTooLong
	}

	id, err := s.CustomerStore.CreateCustomer(ctx, c)
	if err != nil {
		return nil, fmt.Errorf("customerService.CreateCustomer : %w", err)
	}

	return id, nil
}

func (s *customerService) UpdateCustomer(ctx context.Context, c models.Customer) error {
	fullName := strings.TrimSpace(c.FullName)
	address := strings.TrimSpace(c.Address)
	phone := strings.TrimSpace(c.Phone)

	switch {
	case fullName == "" || address == "" || phone == "":
		return ErrInvalidCustomerData
	case utf8.RuneCountInString(fullName) > 60:
		return ErrCustomerFullNameTooLong
	case utf8.RuneCountInString(address) > 255:
		return ErrCustomerAddressTooLong
	case utf8.RuneCountInString(phone) > 20:
		return ErrCustomerPhoneTooLong
	}

	err := s.CustomerStore.UpdateCustomer(ctx, c)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w : %w", ErrCustomerNotFound, err)
		}
		return fmt.Errorf("customerService.UpdateCustomer : %w", err)
	}

	return nil
}
