package store

import (
	"context"
	"errors"
	"strconv"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
)

type InvetoryStore interface {
	CreateProduct(ctx context.Context, p models.Product) (int, error)
	SearchProducts(ctx context.Context, search string) ([]models.Product, error)
	ViewProduct(ctx context.Context, id int) (*models.Product, error)
	UpdateProduct(ctx context.Context, id int, p models.Product) error
	DeleteProduct(ctx context.Context, id int) (bool, error)
}

type inventoryStore struct {
	db DBTX
}

func NewInventory(db DBTX) InvetoryStore {
	return &inventoryStore{
		db: db,
	}
}

func (s *inventoryStore) CreateProduct(ctx context.Context, p models.Product) (int, error) {
	var id int

	query := `INSERT INTO products (cut_name, price_per_kilo, available_stock) VALUES ($1, $2, $3) RETURNING id`

	err := s.db.QueryRow(ctx, query, p.CutName, p.PricePerKilo, p.AvailableStock).Scan(&id)
	if err != nil {
		return -1, &DBError{
			Operation: "CreateProduct",
			Input:     p.CutName,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return id, nil
}

func (s *inventoryStore) SearchProducts(ctx context.Context, search string) ([]models.Product, error) {
	query := `SELECT id, cut_name, price_per_kilo, available_stock, is_active FROM products WHERE is_active = TRUE`
	var args []any

	if search != "" {
		if id, err := strconv.Atoi(search); err == nil {
			query += ` AND (cut_name ILIKE $1 OR id = $2)`
			args = append(args, "%"+search+"%", id)
		} else {
			query += ` AND cut_name ILIKE $1`
			args = append(args, "%"+search+"%")
		}
	}

	query += ` ORDER BY id ASC`

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, &DBError{
			Operation: "SearchProducts",
			Input:     search,
			Err:       ErrDBQuery,
			Cause:     err,
		}
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(&p.ID, &p.CutName, &p.PricePerKilo, &p.AvailableStock, &p.IsActive)
		if err != nil {
			return nil, &DBError{
				Operation: "SearchProducts",
				Input:     p.ID,
				Err:       ErrDBScan,
				Cause:     err,
			}
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, &DBError{
			Operation: "SearchProducts",
			Input:     search,
			Err:       ErrDBIt,
			Cause:     err,
		}
	}

	return products, nil
}

func (s *inventoryStore) ViewProduct(ctx context.Context, id int) (*models.Product, error) {
	query := `SELECT id, cut_name, price_per_kilo, available_stock, is_active FROM products WHERE  id = $1 AND is_active = TRUE`

	var p models.Product
	err := s.db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.CutName,
		&p.PricePerKilo,
		&p.AvailableStock,
		&p.IsActive,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &DBError{
				Operation: "ViewProduct",
				Input:     id,
				Err:       ErrProductNotFound,
				Cause:     err,
			}
		}
		return nil, &DBError{
			Operation: "ViewProduct",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return &p, nil
}

func (s *inventoryStore) UpdateProduct(ctx context.Context, id int, p models.Product) error {
	query := `UPDATE products SET cut_name = $1, price_per_kilo = $2, available_stock = $3 WHERE id = $4 AND is_active = TRUE`

	result, err := s.db.Exec(ctx, query, p.CutName, p.PricePerKilo, p.AvailableStock, id)

	if err != nil {
		return &DBError{
			Operation: "UpdateProduct",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	if result.RowsAffected() == 0 {
		return &DBError{
			Operation: "UpdateProduct",
			Input:     id,
			Err:       ErrProductNotFound,
			Cause:     err,
		}
	}

	return nil
}

func (s *inventoryStore) DeleteProduct(ctx context.Context, id int) (bool, error) {
	query := `UPDATE products SET is_active = FALSE WHERE id = $1 AND is_active = TRUE`

	result, err := s.db.Exec(ctx, query, id)
	if err != nil {
		return false, &DBError{
			Operation: "DeleteProduct",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	if result.RowsAffected() == 0 {
		return false, &DBError{
			Operation: "DeleteProduct",
			Input:     id,
			Err:       ErrProductNotFound,
			Cause:     err,
		}
	}

	return true, nil
}
