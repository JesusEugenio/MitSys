package service

import (
	"context"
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
}

func NewDeliveryOrderService(s store.DeliveryOrderStore) DeliveryOrderService {
	return &deliveryOrderService{DeliveryOrderStore: s}
}

func isValidDeliveryStatus(status string) bool {
	switch status {
	case "pending", "in_transit", "delivered", "cancelled":
		return true
	default:
		return false
	}
}

func (s deliveryOrderService) CreateDeliveryOrder(ctx context.Context, dO *models.Order) (int, error) {
	if dO == nil || dO.Sale.ID <= 0 {
		return -1, fmt.Errorf("invalid sale_id: must be greater than 0")
	}

	if dO.DeliveryStatus == "" {
		dO.DeliveryStatus = "pending"
	} else if !isValidDeliveryStatus(dO.DeliveryStatus) {
		return -1, fmt.Errorf("invalid delivery status: must be pending, in_transit, delivered, or cancelled")
	}

	id, err := s.DeliveryOrderStore.CreateDeliveryOrder(ctx, dO)
	if err != nil {
		return -1, fmt.Errorf("error creating delivery order in datastore: %w", err)
	}

	return id, nil
}

func (s deliveryOrderService) SearchDeliveryOrder(ctx context.Context, id int) (*models.Order, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid order id: must be greater than 0")
	}

	order, err := s.DeliveryOrderStore.SearchDeliveryOrder(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error searching delivery order in datastore: %w", err)
	}

	return order, nil
}

func (s deliveryOrderService) ListDeliveryOrder(ctx context.Context, statusFilter string) ([]*models.Order, error) {
	if statusFilter != "" && !isValidDeliveryStatus(statusFilter) {
		return nil, fmt.Errorf("invalid delivery status: must be pending, in_transit, delivered, or cancelled")
	}

	orders, err := s.DeliveryOrderStore.ListDeliveryOrder(ctx, statusFilter)
	if err != nil {
		return nil, fmt.Errorf("error listing delivery orders in datastore: %w", err)
	}

	return orders, nil
}

func (s deliveryOrderService) UpdateDeliveryOrder(ctx context.Context, dO *models.Order) error {
	if dO == nil || dO.ID <= 0 {
		return fmt.Errorf("invalid order id: must be greater than 0")
	}

	if !isValidDeliveryStatus(dO.DeliveryStatus) {
		return fmt.Errorf("invalid delivery status: must be pending, in_transit, delivered, or cancelled")
	}

	err := s.DeliveryOrderStore.UpdateDeliveryOrder(ctx, dO)
	if err != nil {
		return fmt.Errorf("error updating delivery order in datastore: %w", err)
	}

	return nil
}

func (s deliveryOrderService) CancelDeliveryOrder(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid order id: must be greater than 0")
	}

	err := s.DeliveryOrderStore.CancelDeliveryOrder(ctx, id)
	if err != nil {
		return fmt.Errorf("error cancelling delivery order in datastore: %w", err)
	}

	return nil
}
