package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/store"
)

type DeliveryOrderService interface {
	CreateDeliveryOrder(ctx context.Context, dO *models.Order) (int, error)
	SearchDeliveryOrder(ctx context.Context, id int) (*models.Order, error)
	ListDeliveryOrder(ctx context.Context, statusFilter string) ([]*models.Order, error)
	UpdateDeliveryOrder(ctx context.Context, dO *models.Order) error
	CancelDeliveryOrder(ctx context.Context, id int) error
}

type deliveryOrderService struct {
	DeliveryOrderStore store.DeliveryOrderStore
	SaleStore          store.SaleStore
}

func NewDeliveryOrderService(s store.DeliveryOrderStore, saleStore store.SaleStore) DeliveryOrderService {
	return &deliveryOrderService{
		DeliveryOrderStore: s,
		SaleStore:          saleStore,
	}
}

func isValidDeliveryStatus(status string) bool {
	switch status {
	case "pending", "in_transit", "delivered", "cancelled":
		return true
	default:
		return false
	}
}

func (s *deliveryOrderService) CreateDeliveryOrder(ctx context.Context, dO *models.Order) (int, error) {
	if dO == nil || dO.Sale.ID <= 0 {
		return -1, ErrInvalidSaleID
	}

	sale, err := s.SaleStore.GetSaleByID(ctx, dO.Sale.ID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return -1, fmt.Errorf("%w : %w", ErrSaleNotFound, err)
		}
		return -1, fmt.Errorf("deliveryOrderService.CreateDeliveryOrder : %w", err)
	}
	if sale.SaleType != "delivery" {
		return -1, ErrSaleNotDelivery
	}
	if sale.Status == "cancelled" {
		return -1, ErrSaleCancelled
	}

	if dO.DeliveryStatus == "" {
		dO.DeliveryStatus = "pending"
	} else if !isValidDeliveryStatus(dO.DeliveryStatus) {
		return -1, ErrInvalidDeliveryStatus
	}

	id, err := s.DeliveryOrderStore.CreateDeliveryOrder(ctx, dO)
	if err != nil {
		if errors.Is(err, store.ErrForeignKeyViolation) {
			return -1, fmt.Errorf("%w : %w", ErrInvalidDeliveryData, err)
		}
		return -1, fmt.Errorf("deliveryOrderService.CreateDeliveryOrder : %w", err)
	}

	return id, nil
}

func (s *deliveryOrderService) SearchDeliveryOrder(ctx context.Context, id int) (*models.Order, error) {
	if id <= 0 {
		return nil, ErrInvalidDeliveryOrderID
	}

	order, err := s.DeliveryOrderStore.SearchDeliveryOrder(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("%w : %w", ErrDeliveryOrderNotFound, err)
		}
		return nil, fmt.Errorf("deliveryOrderService.SearchDeliveryOrder : %w", err)
	}

	return order, nil
}

func (s *deliveryOrderService) ListDeliveryOrder(ctx context.Context, statusFilter string) ([]*models.Order, error) {
	if statusFilter != "" && !isValidDeliveryStatus(statusFilter) {
		return nil, ErrInvalidDeliveryStatus
	}

	orders, err := s.DeliveryOrderStore.ListDeliveryOrder(ctx, statusFilter)
	if err != nil {
		return nil, fmt.Errorf("deliveryOrderService.ListDeliveryOrder : %w", err)
	}

	return orders, nil
}

func (s *deliveryOrderService) UpdateDeliveryOrder(ctx context.Context, dO *models.Order) error {
	if dO == nil || dO.ID <= 0 {
		return ErrInvalidDeliveryOrderID
	}

	if !isValidDeliveryStatus(dO.DeliveryStatus) {
		return ErrInvalidDeliveryStatus
	}

	if (dO.DeliveryStatus == "in_transit" || dO.DeliveryStatus == "delivered") && (dO.User == nil || dO.User.ID <= 0) {
		return ErrDeliveryDriverRequired
	}

	err := s.DeliveryOrderStore.UpdateDeliveryOrder(ctx, dO)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w : %w", ErrDeliveryOrderNotFound, err)
		}
		if errors.Is(err, store.ErrForeignKeyViolation) {
			return fmt.Errorf("%w : %w", ErrInvalidDeliveryData, err)
		}
		return fmt.Errorf("deliveryOrderService.UpdateDeliveryOrder : %w", err)
	}

	return nil
}

func (s *deliveryOrderService) CancelDeliveryOrder(ctx context.Context, id int) error {
	if id <= 0 {
		return ErrInvalidDeliveryOrderID
	}

	err := s.DeliveryOrderStore.CancelDeliveryOrder(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w : %w", ErrDeliveryOrderNotFound, err)
		}
		return fmt.Errorf("deliveryOrderService.CancelDeliveryOrder : %w", err)
	}

	return nil
}
