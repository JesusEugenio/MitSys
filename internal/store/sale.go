package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

type SaleStore interface {
	CreateSale(ctx context.Context, sale models.Sale) (*int, error)
	GetSaleByID(ctx context.Context, id int) (*models.Sale, error)
	ListSales(ctx context.Context, status string, date string) (*[]models.Sale, error)
	UpdateSaleStatus(ctx context.Context, id int, status string) error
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
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, &DBError{
			Operation: "CreateSale",
			Input:     sale.SaleType,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	defer tx.Rollback(ctx)

	totalAmount := decimal.Zero
	for i, item := range sale.SaleProducts {
		var pricePerKilo decimal.Decimal
		priceQuery := `SELECT price_per_kilo FROM products WHERE id = $1 AND is_active = TRUE`
		err := tx.QueryRow(ctx, priceQuery, item.Product.ID).Scan(&pricePerKilo)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, &DBError{
					Operation: "CreateSale",
					Input:     item.Product.ID,
					Err:       ErrNotFound,
					Cause:     err,
				}
			}
			return nil, &DBError{
				Operation: "CreateSale",
				Input:     item.Product.ID,
				Err:       ErrInternal,
				Cause:     err,
			}
		}

		stockQuery := `UPDATE products SET available_stock = available_stock - $1 WHERE id = $2 AND available_stock >= $1 AND is_active = TRUE`
		res, err := tx.Exec(ctx, stockQuery, item.WeightSold, item.Product.ID)
		if err != nil {
			return nil, &DBError{
				Operation: "CreateSale",
				Input:     item.Product.ID,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
		if res.RowsAffected() == 0 {
			return nil, &DBError{
				Operation: "CreateSale",
				Input:     item.Product.ID,
				Err:       ErrInsufficientStock,
			}
		}

		sale.SaleProducts[i].UnitPrice = pricePerKilo
		totalAmount = totalAmount.Add(item.WeightSold.Mul(pricePerKilo))
	}

	var id int
	var userID any
	var customerID any

	if sale.User.ID > 0 {
		userID = sale.User.ID
	}
	if sale.Customer.ID > 0 {
		customerID = sale.Customer.ID
	}

	saleQuery := `INSERT INTO sale_transactions (total_amount, status, sale_type, user_id, customer_id) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	err = tx.QueryRow(ctx, saleQuery, totalAmount, sale.Status, sale.SaleType, userID, customerID).Scan(&id)
	if err != nil {
		return nil, &DBError{
			Operation: "CreateSale",
			Input:     sale.SaleType,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	itemQuery := `INSERT INTO sale_transactions_products (sale_transaction_id, product_id, weight_sold, unit_price) VALUES ($1, $2, $3, $4)`
	for _, item := range sale.SaleProducts {
		_, err := tx.Exec(ctx, itemQuery, id, item.Product.ID, item.WeightSold, item.UnitPrice)
		if err != nil {
			return nil, &DBError{
				Operation: "CreateSale",
				Input:     item.Product.ID,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
	}

	if sale.SaleType == "delivery" {
		deliveryQuery := `INSERT INTO delivery_orders (sale_id) VALUES ($1)`
		_, err := tx.Exec(ctx, deliveryQuery, id)
		if err != nil {
			return nil, &DBError{
				Operation: "CreateSale",
				Input:     id,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, &DBError{
			Operation: "CreateSale",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return &id, nil
}

func (s *saleStore) GetSaleByID(ctx context.Context, id int) (*models.Sale, error) {
	query := `
		SELECT
			st.id, st.total_amount, st.created_at, st.status, st.sale_type,
			COALESCE(st.user_id, 0), COALESCE(u.full_name, ''),
			COALESCE(st.customer_id, 0), COALESCE(c.full_name, '')
		FROM sale_transactions AS st
		LEFT JOIN users AS u ON st.user_id = u.id
		LEFT JOIN customers AS c ON st.customer_id = c.id
		WHERE st.id = $1`

	var sale models.Sale
	err := s.db.QueryRow(ctx, query, id).Scan(
		&sale.ID,
		&sale.TotalAmount,
		&sale.CreatedAt,
		&sale.Status,
		&sale.SaleType,
		&sale.User.ID,
		&sale.User.FullName,
		&sale.Customer.ID,
		&sale.Customer.FullName,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &DBError{
				Operation: "GetSaleByID",
				Input:     id,
				Err:       ErrNotFound,
				Cause:     err,
			}
		}
		return nil, &DBError{
			Operation: "GetSaleByID",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	productsQuery := `
		SELECT p.id, p.cut_name, stp.weight_sold, stp.unit_price
		FROM sale_transactions_products AS stp
		INNER JOIN products AS p ON stp.product_id = p.id
		WHERE stp.sale_transaction_id = $1
		ORDER BY p.cut_name ASC`

	rows, err := s.db.Query(ctx, productsQuery, id)
	if err != nil {
		return nil, &DBError{
			Operation: "GetSaleByID",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	defer rows.Close()

	for rows.Next() {
		var sp models.SaleProduct
		err := rows.Scan(&sp.Product.ID, &sp.Product.CutName, &sp.WeightSold, &sp.UnitPrice)
		if err != nil {
			return nil, &DBError{
				Operation: "GetSaleByID",
				Input:     id,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
		sale.SaleProducts = append(sale.SaleProducts, sp)
	}

	if err := rows.Err(); err != nil {
		return nil, &DBError{
			Operation: "GetSaleByID",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return &sale, nil
}

func (s *saleStore) ListSales(ctx context.Context, status string, date string) (*[]models.Sale, error) {
	query := `
		SELECT
			st.id, st.total_amount, st.created_at, st.status, st.sale_type,
			COALESCE(st.user_id, 0), COALESCE(st.customer_id, 0), COALESCE(c.full_name, '')
		FROM sale_transactions AS st
		LEFT JOIN customers AS c ON st.customer_id = c.id
		WHERE 1=1`
	var args []any
	argIndex := 1

	if status != "" {
		query += fmt.Sprintf(` AND st.status = $%d`, argIndex)
		args = append(args, status)
		argIndex++
	}

	if date != "" {
		query += fmt.Sprintf(` AND st.created_at::date = $%d::date`, argIndex)
		args = append(args, date)
		argIndex++
	}

	query += ` ORDER BY st.created_at DESC, st.id DESC`

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, &DBError{
			Operation: "ListSales",
			Input:     status,
			Err:       ErrInternal,
			Cause:     err,
		}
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
			&sale.Customer.FullName,
		)
		if err != nil {
			return nil, &DBError{
				Operation: "ListSales",
				Input:     status,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
		sales = append(sales, sale)
	}

	if err := rows.Err(); err != nil {
		return nil, &DBError{
			Operation: "ListSales",
			Input:     status,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return &sales, nil
}

func (s *saleStore) UpdateSaleStatus(ctx context.Context, id int, status string) error {
	query := `UPDATE sale_transactions SET status = $1 WHERE id = $2 AND status != 'cancelled'`

	result, err := s.db.Exec(ctx, query, status, id)
	if err != nil {
		return &DBError{
			Operation: "UpdateSaleStatus",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	if result.RowsAffected() == 0 {
		var currentStatus string
		err := s.db.QueryRow(ctx, `SELECT status FROM sale_transactions WHERE id = $1`, id).Scan(&currentStatus)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return &DBError{
					Operation: "UpdateSaleStatus",
					Input:     id,
					Err:       ErrNotFound,
					Cause:     err,
				}
			}
			return &DBError{
				Operation: "UpdateSaleStatus",
				Input:     id,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
		if currentStatus == "cancelled" {
			return &DBError{
				Operation: "UpdateSaleStatus",
				Input:     id,
				Err:       ErrConflict,
			}
		}
		return &DBError{
			Operation: "UpdateSaleStatus",
			Input:     id,
			Err:       ErrNotFound,
		}
	}

	return nil
}

func (s *saleStore) CancelSale(ctx context.Context, id int) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return &DBError{
			Operation: "CancelSale",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	defer tx.Rollback(ctx)

	result, err := tx.Exec(ctx, `UPDATE sale_transactions SET status = 'cancelled' WHERE id = $1 AND status != 'cancelled'`, id)
	if err != nil {
		return &DBError{
			Operation: "CancelSale",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	if result.RowsAffected() == 0 {
		var currentStatus string
		err := tx.QueryRow(ctx, `SELECT status FROM sale_transactions WHERE id = $1`, id).Scan(&currentStatus)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return &DBError{
					Operation: "CancelSale",
					Input:     id,
					Err:       ErrNotFound,
					Cause:     err,
				}
			}
			return &DBError{
				Operation: "CancelSale",
				Input:     id,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
		if currentStatus == "cancelled" {
			return &DBError{
				Operation: "CancelSale",
				Input:     id,
				Err:       ErrConflict,
			}
		}
		return &DBError{
			Operation: "CancelSale",
			Input:     id,
			Err:       ErrNotFound,
		}
	}

	rows, err := tx.Query(ctx, `SELECT product_id, weight_sold FROM sale_transactions_products WHERE sale_transaction_id = $1`, id)
	if err != nil {
		return &DBError{
			Operation: "CancelSale",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	var items []models.SaleProduct
	for rows.Next() {
		var item models.SaleProduct
		if err := rows.Scan(&item.Product.ID, &item.WeightSold); err != nil {
			rows.Close()
			return &DBError{
				Operation: "CancelSale",
				Input:     id,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
		items = append(items, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return &DBError{
			Operation: "CancelSale",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	for _, item := range items {
		_, err := tx.Exec(ctx, `UPDATE products SET available_stock = available_stock + $1 WHERE id = $2`, item.WeightSold, item.Product.ID)
		if err != nil {
			return &DBError{
				Operation: "CancelSale",
				Input:     item.Product.ID,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
	}

	_, err = tx.Exec(ctx, `UPDATE delivery_orders SET delivery_status = 'cancelled' WHERE sale_id = $1 AND delivery_status != 'cancelled'`, id)
	if err != nil {
		return &DBError{
			Operation: "CancelSale",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return &DBError{
			Operation: "CancelSale",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return nil
}
