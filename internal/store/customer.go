package store

import (
	"context"
	"errors"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
)

type CustomerStore interface {
	ListCustomers(ctx context.Context, search string) (*[]models.Customer, error)
	GetCustomerByID(ctx context.Context, id int) (*models.Customer, error)
	CreateCustomer(ctx context.Context, c models.Customer) (*int, error)
	UpdateCustomer(ctx context.Context, c models.Customer) error
}

type customerStore struct {
	db DBTX
}

func NewCustomerStore(db DBTX) CustomerStore {
	return &customerStore{
		db: db,
	}
}

func (s *customerStore) ListCustomers(ctx context.Context, search string) (*[]models.Customer, error) {
	query := `
		SELECT id, full_name, address, phone
		FROM customers
		WHERE ($1 = '' OR full_name ILIKE '%' || $1 || '%' OR phone ILIKE '%' || $1 || '%')
		ORDER BY full_name ASC`

	rows, err := s.db.Query(ctx, query, search)
	if err != nil {
		return nil, &DBError{
			Operation: "ListCustomers",
			Input:     search,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	defer rows.Close()

	var customers []models.Customer
	for rows.Next() {
		var c models.Customer
		if err := rows.Scan(&c.ID, &c.FullName, &c.Address, &c.Phone); err != nil {
			return nil, &DBError{
				Operation: "ListCustomers",
				Input:     search,
				Err:       ErrInternal,
				Cause:     err,
			}
		}
		customers = append(customers, c)
	}

	if err := rows.Err(); err != nil {
		return nil, &DBError{
			Operation: "ListCustomers",
			Input:     search,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return &customers, nil
}

func (s *customerStore) GetCustomerByID(ctx context.Context, id int) (*models.Customer, error) {
	query := `
		SELECT id, full_name, address, phone
		FROM customers
		WHERE id = $1`

	var c models.Customer
	err := s.db.QueryRow(ctx, query, id).Scan(&c.ID, &c.FullName, &c.Address, &c.Phone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &DBError{
				Operation: "GetCustomerByID",
				Input:     id,
				Err:       ErrNotFound,
				Cause:     err,
			}
		}
		return nil, &DBError{
			Operation: "GetCustomerByID",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	return &c, nil
}

func (s *customerStore) CreateCustomer(ctx context.Context, c models.Customer) (*int, error) {
	query := `
		INSERT INTO customers (full_name, address, phone)
		VALUES ($1, $2, $3)
		RETURNING id`

	var id int
	err := s.db.QueryRow(ctx, query, c.FullName, c.Address, c.Phone).Scan(&id)
	if err != nil {
		return nil, &DBError{
			Operation: "CreateCustomer",
			Input:     c.FullName,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	return &id, nil
}

func (s *customerStore) UpdateCustomer(ctx context.Context, c models.Customer) error {
	query := `
		UPDATE customers
		SET full_name = $1, address = $2, phone = $3
		WHERE id = $4`

	res, err := s.db.Exec(ctx, query, c.FullName, c.Address, c.Phone, c.ID)
	if err != nil {
		return &DBError{
			Operation: "UpdateCustomer",
			Input:     c.ID,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	if res.RowsAffected() == 0 {
		return &DBError{
			Operation: "UpdateCustomer",
			Input:     c.ID,
			Err:       ErrNotFound,
		}
	}
	return nil
}
