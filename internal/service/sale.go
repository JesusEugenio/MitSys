package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/store"
	"github.com/shopspring/decimal"
)

type SaleService interface {
	ListSales(ctx context.Context, status string, date string) (*[]models.Sale, error)
	GetSaleByID(ctx context.Context, id int) (*models.Sale, error)
	CreateSale(ctx context.Context, sale models.Sale) (*int, error)
	UpdateSaleStatus(ctx context.Context, id int, status string) error
	CancelSale(ctx context.Context, id int) error
}

type saleService struct {
	SaleStore     store.SaleStore
	CustomerStore store.CustomerStore
}

func NewSaleService(s store.SaleStore, c store.CustomerStore) SaleService {
	return &saleService{
		SaleStore:     s,
		CustomerStore: c,
	}
}

func (s saleService) ListSales(ctx context.Context, status string, date string) (*[]models.Sale, error) {
	if status != "" && status != "pending" && status != "paid" && status != "cancelled" {
		return nil, fmt.Errorf("invalid sale status: %s", status)
	}

	sales, err := s.SaleStore.ListSales(ctx, status, date)
	if err != nil {
		return nil, fmt.Errorf("error listing sales in datastore: %w", err)
	}

	return sales, nil
}

func (s saleService) GetSaleByID(ctx context.Context, id int) (*models.Sale, error) {
	sale, err := s.SaleStore.GetSaleByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("%w : %w", ErrSaleNotFound, err)
		}
		return nil, fmt.Errorf("error getting sale by id in datastore: %w", err)
	}

	return sale, nil
}

func (s saleService) CreateSale(ctx context.Context, sale models.Sale) (*int, error) {
	if sale.SaleType != "in_store" && sale.SaleType != "delivery" {
		return nil, fmt.Errorf("invalid sale type: %s", sale.SaleType)
	}

	if sale.Status == "" {
		sale.Status = "paid"
	}

	if sale.Status != "pending" && sale.Status != "paid" {
		return nil, fmt.Errorf("invalid initial sale status: %s", sale.Status)
	}

	if len(sale.SaleProducts) == 0 {
		return nil, fmt.Errorf("sale must include at least one product")
	}

	seenProducts := make(map[int]bool)
	for _, item := range sale.SaleProducts {
		if item.Product.ID <= 0 {
			return nil, fmt.Errorf("invalid product id")
		}
		if item.WeightSold.LessThanOrEqual(decimal.Zero) {
			return nil, fmt.Errorf("product weight must be greater than 0")
		}
		if seenProducts[item.Product.ID] {
			return nil, fmt.Errorf("duplicate product in sale")
		}
		seenProducts[item.Product.ID] = true
	}

	if sale.SaleType == "delivery" && sale.Customer.ID <= 0 {
		return nil, fmt.Errorf("customer is required for delivery sales")
	}

	if sale.Customer.ID > 0 {
		_, err := s.CustomerStore.GetCustomerByID(ctx, sale.Customer.ID)
		if err != nil {
			return nil, fmt.Errorf("invalid customer: %w", err)
		}
	}

	id, err := s.SaleStore.CreateSale(ctx, sale)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("%w : %w", ErrProductNotFound, err)
		}
		if errors.Is(err, store.ErrInsufficientStock) {
			return nil, fmt.Errorf("%w : %w", ErrInsufficientStock, err)
		}
		return nil, fmt.Errorf("error creating sale in datastore: %w", err)
	}

	return id, nil
}

func (s saleService) UpdateSaleStatus(ctx context.Context, id int, status string) error {
	if status != "pending" && status != "paid" {
		return fmt.Errorf("invalid sale status: %s", status)
	}

	err := s.SaleStore.UpdateSaleStatus(ctx, id, status)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w : %w", ErrSaleNotFound, err)
		}
		if errors.Is(err, store.ErrConflict) {
			return fmt.Errorf("%w : %w", ErrSaleAlreadyCancelled, err)
		}
		return fmt.Errorf("error updating sale status in datastore: %w", err)
	}

	return nil
}

func (s saleService) CancelSale(ctx context.Context, id int) error {
	err := s.SaleStore.CancelSale(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w : %w", ErrSaleNotFound, err)
		}
		if errors.Is(err, store.ErrConflict) {
			return fmt.Errorf("%w : %w", ErrSaleAlreadyCancelled, err)
		}
		return fmt.Errorf("error cancelling sale in datastore: %w", err)
	}

	return nil
}
