package service

import (
	"context"
	"errors"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type mockUserStore struct {
	getUserByEmailFn func(ctx context.Context, email string) (*models.User, error)
	getUserByIDFn    func(ctx context.Context, id int) (*models.User, error)
	GetAllUsersFn    func(ctx context.Context) ([]models.User, error)
	CreateUserFn     func(ctx context.Context, user models.User) error
	UpdateUserFn     func(ctx context.Context, user models.User) error
	DeleteUserFn     func(ctx context.Context, id int) error
}

func (m *mockUserStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return m.getUserByEmailFn(ctx, email)
}

func (m *mockUserStore) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	return m.getUserByIDFn(ctx, id)
}

func (m *mockUserStore) GetAllUsers(ctx context.Context) ([]models.User, error) {
	return m.GetAllUsersFn(ctx)
}

func (m *mockUserStore) CreateUser(ctx context.Context, user models.User) error {
	return m.CreateUserFn(ctx, user)
}

func (m *mockUserStore) UpdateUser(ctx context.Context, user models.User) error {
	return m.UpdateUserFn(ctx, user)
}

func (m *mockUserStore) DeleteUser(ctx context.Context, id int) error {
	return m.DeleteUserFn(ctx, id)
}

func TestAuthenticate(t *testing.T) {
	hashedPass, _ := bcrypt.GenerateFromPassword([]byte("contra-1234"), bcrypt.DefaultCost)

	testCases := []struct {
		name        string
		mockFn      func(ctx context.Context, email string) (*models.User, error)
		email       string
		password    string
		wantedError error
	}{
		{
			name: "succes | valid credentials",
			mockFn: func(ctx context.Context, email string) (*models.User, error) {
				return &models.User{ID: 1, Email: email, Password: string(hashedPass)}, nil
			},
			email:       "laura@gmail.com",
			password:    "contra-1234",
			wantedError: nil,
		},
		{
			name: "error | wrong password",
			mockFn: func(ctx context.Context, email string) (*models.User, error) {
				return &models.User{ID: 1, Email: email, Password: string(hashedPass)}, nil
			},
			email:       "laura@gmail.com",
			password:    "password-chafa",
			wantedError: ErrInvalidCredentials,
		},
		{
			name: "error | user not found",
			mockFn: func(ctx context.Context, email string) (*models.User, error) {
				return nil, pgx.ErrNoRows
			},
			email:       "emailchafa@gmail.com",
			password:    "sepa-la-bola",
			wantedError: ErrInvalidCredentials,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewAuthService(&mockUserStore{getUserByEmailFn: tc.mockFn})
			user, err := svc.Authenticate(t.Context(), tc.email, tc.password)
			if !errors.Is(err, tc.wantedError) {
				t.Fatalf("Authenticate() error = %v, wantedErr = %v", err, tc.wantedError)
			}
			if tc.wantedError == nil && user == nil {
				t.Fatal("expected user, got nil")
			}
		})
	}
}
