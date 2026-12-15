package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/store"
	//"github.com/shopspring/decimal"
)

type InventoryService interface {
	CreateProduct(ctx context.Context, p models.Product) (int, error)
	SearchProducts(ctx context.Context, search string) ([]models.Product, error)
	ViewProduct(ctx context.Context, id int) (*models.Product, error)
	UpdateProduct(ctx context.Context, id int, p models.Product) error
	DeleteProduct(ctx context.Context, id int) (bool, error)
}

type inventoryService struct {
	InventoryStore store.InvetoryStore
}

func NewInventoryService(s store.InvetoryStore) InventoryService {
	return &inventoryService{InventoryStore: s}
}

func (s inventoryService) CreateProduct(ctx context.Context, p models.Product) (int, error) {

	//
	// Validations ..
	//

	id, err := s.InventoryStore.CreateProduct(ctx, p)
	if err != nil {
		return -1, fmt.Errorf("inventoryService.CreateProduct: %w", err)
	}

	return id, nil
}

func (s inventoryService) SearchProducts(ctx context.Context, search string) ([]models.Product, error) {
	products, err := s.InventoryStore.SearchProducts(ctx, search)
	if err != nil {
		return nil, fmt.Errorf("inventoryService.SearchProducts: %w", err)
	}

	return products, nil
}

func (s inventoryService) ViewProduct(ctx context.Context, id int) (*models.Product, error) {
	product, err := s.InventoryStore.ViewProduct(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("%w : %w", ErrProductNotFound, err)
		}
		return nil, fmt.Errorf("inventoryService.ViewProduct: %w", err)
	}

	return product, nil
}

func (s inventoryService) UpdateProduct(ctx context.Context, id int, p models.Product) error {
	err := s.InventoryStore.UpdateProduct(ctx, id, p)

	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w : %w", ErrProductNotFound, err)
		}
		return fmt.Errorf("inventoryService.UpdateProduct: %w", err)
	}

	return nil
}

func (s inventoryService) DeleteProduct(ctx context.Context, id int) (bool, error) {
	result, err := s.InventoryStore.DeleteProduct(ctx, id)

	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return false, fmt.Errorf("%w : %w", ErrProductNotFound, err)
		}
		return false, fmt.Errorf("inventoryService.DeleteProduct: %w", err)
	}

	return result, nil
}
