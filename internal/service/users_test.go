package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/store"
	"golang.org/x/crypto/bcrypt"
)

type mockUsersStore struct {
	users     []models.User
	created   models.User
	updated   models.User
	deletedID int
	err       error
}

func (m *mockUsersStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	for i := range m.users {
		if m.users[i].Email == email {
			return &m.users[i], nil
		}
	}
	return nil, store.ErrNotFound
}

func (m *mockUsersStore) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	for i := range m.users {
		if m.users[i].ID == id {
			return &m.users[i], nil
		}
	}
	return nil, store.ErrNotFound
}

func (m *mockUsersStore) GetAllUsers(ctx context.Context) ([]models.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.users, nil
}

func (m *mockUsersStore) CreateUser(ctx context.Context, user models.User) error {
	if m.err != nil {
		return m.err
	}
	m.created = user
	return nil
}

func (m *mockUsersStore) UpdateUser(ctx context.Context, user models.User) error {
	if m.err != nil {
		return m.err
	}
	m.updated = user
	return nil
}

func (m *mockUsersStore) DeleteUser(ctx context.Context, id int) error {
	if m.err != nil {
		return m.err
	}
	m.deletedID = id
	return nil
}

func TestServiceCreateUser(t *testing.T) {
	testCases := []struct {
		name      string
		user      models.User
		storeErr  error
		wantedErr error
	}{
		{
			name: "success | create valid user and hash password",
			user: models.User{
				Email:    "laura@gmail.com",
				FullName: "Laura Alvarez",
				Password: "password123",
			},
			wantedErr: nil,
		},
		{
			name: "error | password too short",
			user: models.User{
				Email:    "laura@gmail.com",
				FullName: "Laura Alvarez",
				Password: "1234567",
			},
			wantedErr: ErrPasswordTooShort,
		},
		{
			name: "error | password too long (> 72 bytes)",
			user: models.User{
				Email:    "laura@gmail.com",
				FullName: "Laura Alvarez",
				Password: strings.Repeat("a", 73),
			},
			wantedErr: ErrPasswordTooLong,
		},
		{
			name: "error | invalid email format",
			user: models.User{
				Email:    "correo-invalido",
				FullName: "Laura Alvarez",
				Password: "password123",
			},
			wantedErr: ErrInvalidEmail,
		},
		{
			name: "error | datastore failure",
			user: models.User{
				Email:    "laura@gmail.com",
				FullName: "Laura Alvarez",
				Password: "password123",
			},
			storeErr:  store.ErrInternal,
			wantedErr: store.ErrInternal,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockUsersStore{err: tc.storeErr}
			svc := NewUsersService(mock)

			err := svc.CreateUser(context.Background(), tc.user)
			if !errors.Is(err, tc.wantedErr) {
				t.Fatalf("CreateUser() error = %v, wantErr = %v", err, tc.wantedErr)
			}

			if tc.wantedErr == nil {
				if mock.created.Password == tc.user.Password {
					t.Fatal("CreateUser() stored plain text password instead of bcrypt hash")
				}
				if err := bcrypt.CompareHashAndPassword([]byte(mock.created.Password), []byte(tc.user.Password)); err != nil {
					t.Fatalf("CreateUser() stored invalid bcrypt hash: %v", err)
				}
			}
		})
	}
}

func TestServiceSearchUserByID(t *testing.T) {
	dbErr := fmt.Errorf("db error")

	testCases := []struct {
		name      string
		id        int
		storeErr  error
		wantedErr error
	}{
		{
			name:      "success | get existing user",
			id:        2,
			wantedErr: nil,
		},
		{
			name:      "error | user not found",
			id:        999,
			wantedErr: ErrUserNotFound,
		},
		{
			name:      "error | datastore failure",
			id:        2,
			storeErr:  dbErr,
			wantedErr: dbErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockUsersStore{
				users: []models.User{{ID: 2, Email: "laura@gmail.com", FullName: "Laura Alvarez"}},
				err:   tc.storeErr,
			}
			svc := NewUsersService(mock)

			user, err := svc.SearchUserByID(context.Background(), tc.id)
			if !errors.Is(err, tc.wantedErr) {
				t.Fatalf("SearchUserByID() error = %v, wantErr = %v", err, tc.wantedErr)
			}
			if tc.wantedErr == nil && (user == nil || user.ID != tc.id) {
				t.Fatalf("SearchUserByID() user = %+v, want ID %d", user, tc.id)
			}
		})
	}
}

func TestServiceSearchAllUsers(t *testing.T) {
	dbErr := fmt.Errorf("db error")

	testCases := []struct {
		name      string
		storeErr  error
		wantedErr error
	}{
		{
			name:      "success | list all users",
			wantedErr: nil,
		},
		{
			name:      "error | datastore failure",
			storeErr:  dbErr,
			wantedErr: dbErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockUsersStore{
				users: []models.User{{ID: 1, Email: "a@gmail.com"}, {ID: 2, Email: "b@gmail.com"}},
				err:   tc.storeErr,
			}
			svc := NewUsersService(mock)

			users, err := svc.SearchAllUsers(context.Background())
			if !errors.Is(err, tc.wantedErr) {
				t.Fatalf("SearchAllUsers() error = %v, wantErr = %v", err, tc.wantedErr)
			}
			if tc.wantedErr == nil && len(users) != 2 {
				t.Fatalf("SearchAllUsers() len = %d, want 2", len(users))
			}
		})
	}
}

func TestServiceUpdateUser(t *testing.T) {
	dbErr := fmt.Errorf("db error")

	testCases := []struct {
		name      string
		user      models.User
		storeErr  error
		wantedErr error
	}{
		{
			name: "success | update valid user",
			user: models.User{
				ID:       2,
				Email:    "laura@gmail.com",
				FullName: "Laura Alvarez",
				IsAdmin:  true,
			},
			wantedErr: nil,
		},
		{
			name: "error | invalid email",
			user: models.User{
				ID:       2,
				Email:    "no-es-correo",
				FullName: "Laura Alvarez",
			},
			wantedErr: ErrInvalidEmail,
		},
		{
			name: "error | user not found",
			user: models.User{
				ID:       999,
				Email:    "laura@gmail.com",
				FullName: "Laura Alvarez",
			},
			storeErr:  store.ErrNotFound,
			wantedErr: ErrUserNotFound,
		},
		{
			name: "error | datastore failure",
			user: models.User{
				ID:       2,
				Email:    "laura@gmail.com",
				FullName: "Laura Alvarez",
			},
			storeErr:  dbErr,
			wantedErr: dbErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockUsersStore{err: tc.storeErr}
			svc := NewUsersService(mock)

			err := svc.UpdateUser(context.Background(), tc.user)
			if !errors.Is(err, tc.wantedErr) {
				t.Fatalf("UpdateUser() error = %v, wantErr = %v", err, tc.wantedErr)
			}
		})
	}
}

func TestServiceDeleteUser(t *testing.T) {
	dbErr := fmt.Errorf("db error")

	testCases := []struct {
		name      string
		id        int
		storeErr  error
		wantedErr error
	}{
		{
			name:      "success | delete user",
			id:        5,
			wantedErr: nil,
		},
		{
			name:      "error | user not found",
			id:        999,
			storeErr:  store.ErrNotFound,
			wantedErr: ErrUserNotFound,
		},
		{
			name:      "error | datastore failure",
			id:        5,
			storeErr:  dbErr,
			wantedErr: dbErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockUsersStore{err: tc.storeErr}
			svc := NewUsersService(mock)

			err := svc.DeleteUser(context.Background(), tc.id)
			if !errors.Is(err, tc.wantedErr) {
				t.Fatalf("DeleteUser() error = %v, wantErr = %v", err, tc.wantedErr)
			}
			if tc.wantedErr == nil && mock.deletedID != tc.id {
				t.Fatalf("DeleteUser() deletedID = %d, want %d", mock.deletedID, tc.id)
			}
		})
	}
}
