package service

import (
	"context"
	"fmt"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/store"
	"github.com/shopspring/decimal"
)

var ErrSaleNotFound = store.ErrSaleNotFound

type SaleService interface {
	ListSales(ctx context.Context, status string, date string) (*[]models.Sale, error)
	GetSaleByID(ctx context.Context, id int) (*models.Sale, error)
	CreateSale(ctx context.Context, sale models.Sale) (*int, error)
	UpdateSale(ctx context.Context, sale models.Sale) error
	CancelSale(ctx context.Context, id int) error
}

type saleService struct {
	SaleStore store.SaleStore
}

func NewSaleService(s store.SaleStore) SaleService {
	return &saleService{SaleStore: s}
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
		return nil, fmt.Errorf("error getting sale by id in datastore: %w", err)
	}

	return sale, nil
}

func (s saleService) CreateSale(ctx context.Context, sale models.Sale) (*int, error) {
	if sale.TotalAmount.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("total amount must be greater than 0")
	}

	if sale.SaleType != "in_store" && sale.SaleType != "delivery" {
		return nil, fmt.Errorf("invalid sale type: %s", sale.SaleType)
	}

	if sale.Status == "" {
		sale.Status = "paid"
	}

	if sale.Status != "pending" && sale.Status != "paid" {
		return nil, fmt.Errorf("invalid initial sale status: %s", sale.Status)
	}

	id, err := s.SaleStore.CreateSale(ctx, sale)
	if err != nil {
		return nil, fmt.Errorf("error creating sale in datastore: %w", err)
	}

	return id, nil
}

func (s saleService) UpdateSale(ctx context.Context, sale models.Sale) error {
	if sale.TotalAmount.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("total amount must be greater than 0")
	}

	if sale.SaleType != "in_store" && sale.SaleType != "delivery" {
		return fmt.Errorf("invalid sale type: %s", sale.SaleType)
	}

	if sale.Status != "pending" && sale.Status != "paid" && sale.Status != "cancelled" {
		return fmt.Errorf("invalid sale status: %s", sale.Status)
	}

	err := s.SaleStore.UpdateSale(ctx, sale)
	if err != nil {
		return fmt.Errorf("error updating sale in datastore: %w", err)
	}

	return nil
}

func (s saleService) CancelSale(ctx context.Context, id int) error {
	err := s.SaleStore.CancelSale(ctx, id)
	if err != nil {
		return fmt.Errorf("error cancelling sale in datastore: %w", err)
	}

	return nil
}