package store

import (
	"context"
	"errors"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DeliveryOrderStore interface {
	CreateDeliveryOrder(ctx context.Context, dO *models.Order) (int, error)
	SearchDeliveryOrder(ctx context.Context, id int) (*models.Order, error)
	ListDeliveryOrder(ctx context.Context, statusFilter string) ([]*models.Order, error)
	UpdateDeliveryOrder(ctx context.Context, dO *models.Order) error
	CancelDeliveryOrder(ctx context.Context, id int) error
}

type deliveryOrderStore struct {
	db DBTX
}

func NewDeliveryOrder(db DBTX) DeliveryOrderStore {
	return &deliveryOrderStore{
		db: db,
	}
}

// Create POST /delivery/new
// Nota: Por default los pedidos ingresan como "pending"
func (s *deliveryOrderStore) CreateDeliveryOrder(ctx context.Context, dO *models.Order) (int, error) {
	var id int

	var deliveryId *int
	if dO.User != nil && dO.User.ID > 0 { // Por si no mandan al repartidor que el id sea nil
		deliveryId = &dO.User.ID
	}

	query := `INSERT INTO delivery_orders (sale_id, user_id) VALUES ($1, $2) RETURNING id`

	err := s.db.QueryRow(ctx, query, dO.Sale.ID, deliveryId).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return -1, &DBError{
				Operation:  "CreateDeliveryOrder",
				Constraint: pgErr.ConstraintName,
				Input:      dO.Sale.ID,
				Err:        ErrForeignKeyViolation,
				Cause:      err,
			}
		}
		return -1, &DBError{
			Operation: "CreateDeliveryOrder",
			Input:     dO.Sale.ID,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return id, nil
}

// Buscar una orden GET /delivery/{id} y GET /delivery/update/{id}
func (s *deliveryOrderStore) SearchDeliveryOrder(ctx context.Context, id int) (*models.Order, error) {
	var order models.Order

	// LEFT permite que se traigan los campos aunque el user sea nil, de lo contrario no regresaria esos registros
	query := `	SELECT
					ord.id, ord.delivery_status,
					st.id, st.total_amount, st.created_at, st.status,
					c.id, c.full_name, c.address, c.phone,
					u.id, u.full_name
				FROM delivery_orders AS ord
				INNER JOIN sale_transactions AS st ON ord.sale_id=st.id
				INNER JOIN customers AS c ON st.customer_id=c.id
				LEFT JOIN users AS u ON ord.user_id=u.id
				WHERE ord.id = $1
			`
	var driverId *int // Por si no hay repartidor asignado
	var driverName *string

	err := s.db.QueryRow(ctx, query, id).Scan(&order.ID, &order.DeliveryStatus, &order.Sale.ID, &order.Sale.TotalAmount,
		&order.Sale.CreatedAt, &order.Sale.Status, &order.Sale.Customer.ID, &order.Sale.Customer.FullName,
		&order.Sale.Customer.Address, &order.Sale.Customer.Phone, &driverId, &driverName)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &DBError{
				Operation: "SearchDeliveryOrder",
				Input:     id,
				Err:       ErrNotFound,
				Cause:     err,
			}
		}
		return nil, &DBError{
			Operation: "SearchDeliveryOrder",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	if driverId != nil { // Asegurarse que la estructura tenga repartidor, si es que tiene asignado
		order.User = &models.User{
			ID: *driverId, FullName: *driverName,
		}
	}

	return &order, nil
}

// Lista de ordenes con filtro por status GET /delivery/
func (s *deliveryOrderStore) ListDeliveryOrder(ctx context.Context, status string) ([]*models.Order, error) {
	query := `	SELECT
					ord.id, ord.delivery_status,
					st.id, st.total_amount, st.created_at,
					c.id, c.full_name, c.address, c.phone,
					u.id, u.full_name
				FROM delivery_orders AS ord
				INNER JOIN sale_transactions AS st ON ord.sale_id=st.id
				INNER JOIN customers AS c ON st.customer_id=c.id
				LEFT JOIN users AS u ON ord.user_id=u.id
				WHERE ($1 = '' OR ord.delivery_status=$1)
				ORDER BY ord.id DESC
			`

	rows, err := s.db.Query(ctx, query, status)
	if err != nil {
		return nil, &DBError{
			Operation: "ListDeliveryOrder",
			Input:     status,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var order models.Order
		var driverId *int // Por si no hay repartidor asignado
		var driverName *string

		err := rows.Scan(&order.ID, &order.DeliveryStatus, &order.Sale.ID, &order.Sale.TotalAmount,
			&order.Sale.CreatedAt, &order.Sale.Customer.ID, &order.Sale.Customer.FullName,
			&order.Sale.Customer.Address, &order.Sale.Customer.Phone, &driverId, &driverName)

		if err != nil {
			return nil, &DBError{
				Operation: "ListDeliveryOrder",
				Input:     status,
				Err:       ErrInternal,
				Cause:     err,
			}
		}

		if driverId != nil { // Asegurarse que la estructura tenga repartidor, si es que tiene asignado
			order.User = &models.User{
				ID: *driverId, FullName: *driverName,
			}
		}

		orders = append(orders, &order)
	}

	if err := rows.Err(); err != nil {
		return nil, &DBError{
			Operation: "ListDeliveryOrder",
			Input:     status,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return orders, nil
}

// Actualizar PUT /delivery/update/{id}
func (s *deliveryOrderStore) UpdateDeliveryOrder(ctx context.Context, dO *models.Order) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return &DBError{
			Operation: "UpdateDeliveryOrder",
			Input:     dO.ID,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	defer tx.Rollback(ctx)

	var driverId *int
	if dO.User != nil && dO.User.ID > 0 {
		driverId = &dO.User.ID
	}

	var saleID int
	query := `UPDATE delivery_orders SET user_id=$1, delivery_status = $2 WHERE id=$3 RETURNING sale_id`
	err = tx.QueryRow(ctx, query, driverId, dO.DeliveryStatus, dO.ID).Scan(&saleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &DBError{
				Operation: "UpdateDeliveryOrder",
				Input:     dO.ID,
				Err:       ErrNotFound,
				Cause:     err,
			}
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return &DBError{
				Operation:  "UpdateDeliveryOrder",
				Constraint: pgErr.ConstraintName,
				Input:      dO.ID,
				Err:        ErrForeignKeyViolation,
				Cause:      err,
			}
		}
		return &DBError{
			Operation: "UpdateDeliveryOrder",
			Input:     dO.ID,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	if dO.DeliveryStatus == "delivered" {
		_, err = tx.Exec(ctx, `UPDATE sale_transactions SET status = 'paid' WHERE id = $1 AND status = 'pending'`, saleID)
		if err != nil {
			return &DBError{
				Operation: "UpdateDeliveryOrder",
				Input:     saleID,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return &DBError{
			Operation: "UpdateDeliveryOrder",
			Input:     dO.ID,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return nil
}

// Cancelar pedido(baja logica) DELETE /delivery/delete/{id}
func (s *deliveryOrderStore) CancelDeliveryOrder(ctx context.Context, id int) error {
	query := `UPDATE delivery_orders SET delivery_status='cancelled' WHERE id=$1`

	cmdTag, err := s.db.Exec(ctx, query, id)
	if err != nil {
		return &DBError{
			Operation: "CancelDeliveryOrder",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	if cmdTag.RowsAffected() == 0 { // Si no se modifico nada
		return &DBError{
			Operation: "CancelDeliveryOrder",
			Input:     id,
			Err:       ErrNotFound,
		}
	}

	return nil
}
