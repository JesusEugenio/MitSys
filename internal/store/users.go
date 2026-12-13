package store

import (
	"context"
	"errors"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
)

type UsersStore interface {
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id int) (*models.User, error)
	GetAllUsers(ctx context.Context) ([]models.User, error)
	CreateUser(ctx context.Context, user models.User) error
	UpdateUser(ctx context.Context, user models.User) error
	DeleteUser(ctx context.Context, id int) error
}

type userStore struct {
	db DBTX
}

func NewUserStore(db DBTX) UsersStore {
	return &userStore{db: db}
}

func (s *userStore) CreateUser(ctx context.Context, user models.User) error {
	query := `INSERT INTO users (email, full_name, password) VALUES ($1, $2, $3)`
	_, err := s.db.Exec(ctx, query, user.Email, user.FullName, user.Password)
	if err != nil {
		return &DBError{
			Operation: "CreateUser",
			Input:     user.Email,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return nil
}

func (s *userStore) UpdateUser(ctx context.Context, user models.User) error {
	query := `UPDATE users SET email = $1, full_name = $2, is_admin = $3, is_cashier = $4, is_delivery = $5 WHERE id = $6`
	cmd, err := s.db.Exec(ctx, query, user.Email, user.FullName, user.IsAdmin, user.IsCashier, user.IsDelivery, user.ID)
	if err != nil {
		return &DBError{
			Operation: "UpdateUser",
			Input:     user.ID,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	if cmd.RowsAffected() == 0 {
		return &DBError{
			Operation: "UpdateUser",
			Input:     user.ID,
			Err:       ErrNotFound,
		}
	}
	return nil
}

func (s *userStore) DeleteUser(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id = $1`
	cmd, err := s.db.Exec(ctx, query, id)
	if err != nil {
		return &DBError{
			Operation: "DeleteUser",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	if cmd.RowsAffected() == 0 {
		return &DBError{
			Operation: "DeleteUser",
			Input:     id,
			Err:       ErrNotFound,
		}
	}

	return nil
}

func (s *userStore) GetAllUsers(ctx context.Context) ([]models.User, error) {
	var users []models.User

	query := `SELECT id, email, full_name, is_admin, is_cashier, is_delivery FROM users ORDER BY id ASC`
	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, &DBError{
			Operation: "GetAllUsers",
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	defer rows.Close()

	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Email, &user.FullName, &user.IsAdmin, &user.IsCashier, &user.IsDelivery); err != nil {
			return nil, &DBError{
				Operation: "GetAllUsers",
				Err:       ErrInternal,
				Cause:     err,
			}
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, &DBError{
			Operation: "GetAllUsers",
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return users, nil
}

func (s *userStore) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	var user models.User

	query := `SELECT id, email, full_name, password, is_admin, is_cashier, is_delivery FROM users WHERE id = $1`
	err := s.db.QueryRow(ctx, query, id).Scan(&user.ID, &user.Email, &user.FullName, &user.Password, &user.IsAdmin, &user.IsCashier, &user.IsDelivery)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &DBError{
				Operation: "GetUserByID",
				Input:     id,
				Err:       ErrNotFound,
				Cause:     err,
			}
		}
		return nil, &DBError{
			Operation: "GetUserByID",
			Input:     id,
			Err:       ErrInternal,
			Cause:     err,
		}
	}
	return &user, nil
}

func (s *userStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User

	query := `SELECT id, email, full_name, password, is_admin, is_cashier, is_delivery FROM users WHERE email = $1`
	err := s.db.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.FullName, &user.Password, &user.IsAdmin, &user.IsCashier, &user.IsDelivery)
	if err != nil {

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &DBError{
				Operation: "GetUserByEmail",
				Input:     email,
				Err:       ErrNotFound,
				Cause:     err,
			}
		}

		return nil, &DBError{
			Operation: "GetUserByEmail",
			Input:     email,
			Err:       ErrInternal,
			Cause:     err,
		}
	}

	return &user, nil
}
