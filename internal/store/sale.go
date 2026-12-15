package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

var (
	ErrSaleNotFound         = errors.New("sale not found")
	ErrInsufficientStock    = errors.New("insufficient stock")
	ErrSaleAlreadyCancelled = errors.New("sale already cancelled")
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
		return nil, fmt.Errorf("error starting sale transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	totalAmount := decimal.Zero
	for i, item := range sale.SaleProducts {
		var pricePerKilo decimal.Decimal
		priceQuery := `SELECT price_per_kilo FROM products WHERE id = $1 AND is_active = TRUE`
		err := tx.QueryRow(ctx, priceQuery, item.Product.ID).Scan(&pricePerKilo)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrProductNotFound
			}
			return nil, fmt.Errorf("error getting product price: %w", err)
		}

		stockQuery := `UPDATE products SET available_stock = available_stock - $1 WHERE id = $2 AND available_stock >= $1 AND is_active = TRUE`
		res, err := tx.Exec(ctx, stockQuery, item.WeightSold, item.Product.ID)
		if err != nil {
			return nil, fmt.Errorf("error updating product stock: %w", err)
		}
		if res.RowsAffected() == 0 {
			return nil, ErrInsufficientStock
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
		return nil, fmt.Errorf("error creating a new sale: %w", err)
	}

	itemQuery := `INSERT INTO sale_transactions_products (sale_transaction_id, product_id, weight_sold, unit_price) VALUES ($1, $2, $3, $4)`
	for _, item := range sale.SaleProducts {
		_, err := tx.Exec(ctx, itemQuery, id, item.Product.ID, item.WeightSold, item.UnitPrice)
		if err != nil {
			return nil, fmt.Errorf("error inserting sale product: %w", err)
		}
	}

	if sale.SaleType == "delivery" {
		deliveryQuery := `INSERT INTO delivery_orders (sale_id) VALUES ($1)`
		_, err := tx.Exec(ctx, deliveryQuery, id)
		if err != nil {
			return nil, fmt.Errorf("error creating delivery order for sale: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error committing sale transaction: %w", err)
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
			return nil, ErrSaleNotFound
		}
		return nil, fmt.Errorf("error getting sale by id: %w", err)
	}

	productsQuery := `
		SELECT p.id, p.cut_name, stp.weight_sold, stp.unit_price
		FROM sale_transactions_products AS stp
		INNER JOIN products AS p ON stp.product_id = p.id
		WHERE stp.sale_transaction_id = $1
		ORDER BY p.cut_name ASC`

	rows, err := s.db.Query(ctx, productsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("error querying sale products: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var sp models.SaleProduct
		err := rows.Scan(&sp.Product.ID, &sp.Product.CutName, &sp.WeightSold, &sp.UnitPrice)
		if err != nil {
			return nil, fmt.Errorf("error scanning sale product row: %w", err)
		}
		sale.SaleProducts = append(sale.SaleProducts, sp)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating sale product rows: %w", err)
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
			&sale.Customer.FullName,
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

func (s *saleStore) UpdateSaleStatus(ctx context.Context, id int, status string) error {
	query := `UPDATE sale_transactions SET status = $1 WHERE id = $2 AND status != 'cancelled'`

	result, err := s.db.Exec(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("error updating sale status: %w", err)
	}

	if result.RowsAffected() == 0 {
		var currentStatus string
		err := s.db.QueryRow(ctx, `SELECT status FROM sale_transactions WHERE id = $1`, id).Scan(&currentStatus)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrSaleNotFound
			}
			return fmt.Errorf("error checking sale status: %w", err)
		}
		if currentStatus == "cancelled" {
			return ErrSaleAlreadyCancelled
		}
		return ErrSaleNotFound
	}

	return nil
}

func (s *saleStore) CancelSale(ctx context.Context, id int) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("error starting cancel sale transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	cancelQuery := `UPDATE sale_transactions SET status = 'cancelled' WHERE id = $1 AND status != 'cancelled'`
	result, err := tx.Exec(ctx, cancelQuery, id)
	if err != nil {
		return fmt.Errorf("error cancelling sale: %w", err)
	}

	if result.RowsAffected() == 0 {
		var currentStatus string
		err := tx.QueryRow(ctx, `SELECT status FROM sale_transactions WHERE id = $1`, id).Scan(&currentStatus)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrSaleNotFound
			}
			return fmt.Errorf("error checking sale status: %w", err)
		}
		if currentStatus == "cancelled" {
			return ErrSaleAlreadyCancelled
		}
		return ErrSaleNotFound
	}

	rows, err := tx.Query(ctx, `SELECT product_id, weight_sold FROM sale_transactions_products WHERE sale_transaction_id = $1`, id)
	if err != nil {
		return fmt.Errorf("error querying sale products for cancel: %w", err)
	}

	var items []models.SaleProduct
	for rows.Next() {
		var item models.SaleProduct
		if err := rows.Scan(&item.Product.ID, &item.WeightSold); err != nil {
			rows.Close()
			return fmt.Errorf("error scanning sale product for cancel: %w", err)
		}
		items = append(items, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("error iterating sale products for cancel: %w", err)
	}

	for _, item := range items {
		_, err := tx.Exec(ctx, `UPDATE products SET available_stock = available_stock + $1 WHERE id = $2`, item.WeightSold, item.Product.ID)
		if err != nil {
			return fmt.Errorf("error restoring product stock: %w", err)
		}
	}

	_, err = tx.Exec(ctx, `UPDATE delivery_orders SET delivery_status = 'cancelled' WHERE sale_id = $1 AND delivery_status != 'cancelled'`, id)
	if err != nil {
		return fmt.Errorf("error cancelling delivery order for sale: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("error committing cancel sale transaction: %w", err)
	}

	return nil
}