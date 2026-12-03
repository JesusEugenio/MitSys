package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
)

var ErrSaleNotFound = errors.New("sale not found")

type SaleStore interface {
	CreateSale(ctx context.Context, sale models.Sale) (*int, error)
	GetSaleByID(ctx context.Context, id int) (*models.Sale, error)
	ListSales(ctx context.Context, status string, date string) (*[]models.Sale, error)
	UpdateSale(ctx context.Context, sale models.Sale) error
	CancelSale(ctx context.Context, id int) error
}

type saleStore struct {
	db DBTX
}

func NewSaleStore(db DBTX) SaleStore {
	return &saleStore{
		db: db,
	}
}

func (s *saleStore) CreateSale(ctx context.Context, sale models.Sale) (*int, error) {
	var id int
	var userID any
	var customerID any

	if sale.User.ID > 0 {
		userID = sale.User.ID
	}
	if sale.Customer.ID > 0 {
		customerID = sale.Customer.ID
	}

	query := `INSERT INTO sale_transactions (total_amount, status, sale_type, user_id, customer_id) VALUES ($1, $2, $3, $4, $5) RETURNING id`

	err := s.db.QueryRow(ctx, query, sale.TotalAmount, sale.Status, sale.SaleType, userID, customerID).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("error creating a new sale: %w", err)
	}

	return &id, nil
}

func (s *saleStore) GetSaleByID(ctx context.Context, id int) (*models.Sale, error) {
	query := `SELECT id, total_amount, created_at, status, sale_type, COALESCE(user_id, 0), COALESCE(customer_id, 0) FROM sale_transactions WHERE id = $1`

	var sale models.Sale
	err := s.db.QueryRow(ctx, query, id).Scan(
		&sale.ID,
		&sale.TotalAmount,
		&sale.CreatedAt,
		&sale.Status,
		&sale.SaleType,
		&sale.User.ID,
		&sale.Customer.ID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSaleNotFound
		}
		return nil, fmt.Errorf("error getting sale by id: %w", err)
	}

	return &sale, nil
}

func (s *saleStore) ListSales(ctx context.Context, status string, date string) (*[]models.Sale, error) {
	query := `SELECT id, total_amount, created_at, status, sale_type, COALESCE(user_id, 0), COALESCE(customer_id, 0) FROM sale_transactions WHERE 1=1`
	var args []any
	argIndex := 1

	if status != "" {
		query += fmt.Sprintf(` AND status = $%d`, argIndex)
		args = append(args, status)
		argIndex++
	}

	if date != "" {
		query += fmt.Sprintf(` AND created_at::date = $%d::date`, argIndex)
		args = append(args, date)
		argIndex++
	}

	query += ` ORDER BY created_at DESC, id DESC`

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error querying sales: %w", err)
	}
	defer rows.Close()

	var sales []models.Sale
	for rows.Next() {
		var sale models.Sale
		err := rows.Scan(
			&sale.ID,
			&sale.TotalAmount,
			&sale.CreatedAt,
			&sale.Status,
			&sale.SaleType,
			&sale.User.ID,
			&sale.Customer.ID,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning sale row: %w", err)
		}
		sales = append(sales, sale)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating sale rows: %w", err)
	}

	return &sales, nil
}

func (s *saleStore) UpdateSale(ctx context.Context, sale models.Sale) error {
	var userID any
	var customerID any

	if sale.User.ID > 0 {
		userID = sale.User.ID
	}
	if sale.Customer.ID > 0 {
		customerID = sale.Customer.ID
	}

	query := `UPDATE sale_transactions SET total_amount = $1, status = $2, sale_type = $3, user_id = $4, customer_id = $5 WHERE id = $6`

	result, err := s.db.Exec(ctx, query, sale.TotalAmount, sale.Status, sale.SaleType, userID, customerID, sale.ID)
	if err != nil {
		return fmt.Errorf("error updating sale: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrSaleNotFound
	}

	return nil
}

func (s *saleStore) CancelSale(ctx context.Context, id int) error {
	query := `UPDATE sale_transactions SET status = 'cancelled' WHERE id = $1`

	result, err := s.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("error cancelling sale: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrSaleNotFound
	}

	return nil
}