package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
)

var ErrCustomerNotFound = errors.New("cliente no encontrado")

type CustomerStore interface {
	ListCustomers(ctx context.Context, search string) ([]models.Customer, error)
	GetCustomerByID(ctx context.Context, id int) (models.Customer, error)
	CreateCustomer(ctx context.Context, c models.Customer) (int, error)
	UpdateCustomer(ctx context.Context, c models.Customer) error
	DeleteCustomer(ctx context.Context, id int) error
}

type customerStore struct {
	db DBTX
}

func NewCustomerStore(db DBTX) CustomerStore {
	return &customerStore{
		db: db,
	}
}

func (s *customerStore) ListCustomers(ctx context.Context, search string) ([]models.Customer, error) {
	query := `
		SELECT id, full_name, address, phone, is_active
		FROM customers
		WHERE is_active = TRUE
		  AND ($1 = '' OR full_name ILIKE '%' || $1 || '%' OR phone ILIKE '%' || $1 || '%')
		ORDER BY full_name ASC`

	rows, err := s.db.Query(ctx, query, search)
	if err != nil {
		return nil, fmt.Errorf("error listing customers: %w", err)
	}
	defer rows.Close()

	var customers []models.Customer
	for rows.Next() {
		var c models.Customer
		if err := rows.Scan(&c.ID, &c.FullName, &c.Address, &c.Phone, &c.IsActive); err != nil {
			return nil, fmt.Errorf("error scanning customer: %w", err)
		}
		customers = append(customers, c)
	}
	return customers, rows.Err()
}

func (s *customerStore) GetCustomerByID(ctx context.Context, id int) (models.Customer, error) {
	query := `
		SELECT id, full_name, address, phone, is_active
		FROM customers
		WHERE id = $1 AND is_active = TRUE`

	var c models.Customer
	err := s.db.QueryRow(ctx, query, id).Scan(&c.ID, &c.FullName, &c.Address, &c.Phone, &c.IsActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return models.Customer{}, ErrCustomerNotFound
		}
		return models.Customer{}, fmt.Errorf("error getting customer: %w", err)
	}
	return c, nil
}

func (s *customerStore) CreateCustomer(ctx context.Context, c models.Customer) (int, error) {
	query := `
		INSERT INTO customers (full_name, address, phone, is_active)
		VALUES ($1, $2, $3, TRUE)
		RETURNING id`

	var id int
	err := s.db.QueryRow(ctx, query, c.FullName, c.Address, c.Phone).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error creating customer: %w", err)
	}
	return id, nil
}

func (s *customerStore) UpdateCustomer(ctx context.Context, c models.Customer) error {
	query := `
		UPDATE customers
		SET full_name = $1, address = $2, phone = $3
		WHERE id = $4 AND is_active = TRUE`

	res, err := s.db.Exec(ctx, query, c.FullName, c.Address, c.Phone, c.ID)
	if err != nil {
		return fmt.Errorf("error updating customer: %w", err)
	}
	if res.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

func (s *customerStore) DeleteCustomer(ctx context.Context, id int) error {
	query := `UPDATE customers SET is_active = FALSE WHERE id = $1 AND is_active = TRUE`

	res, err := s.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("error deactivating customer: %w", err)
	}
	if res.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}
