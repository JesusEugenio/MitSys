package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"unicode/utf8"

	"github.com/JesusEugenio/MitSys/internal/models"
	"github.com/JesusEugenio/MitSys/internal/store"
	"golang.org/x/crypto/bcrypt"
)

type UsersService interface {
	SearchUserByID(ctx context.Context, id int) (*models.User, error)
	SearchAllUsers(ctx context.Context) ([]models.User, error)
	CreateUser(ctx context.Context, user models.User) error
	UpdateUser(ctx context.Context, user models.User) error
	DeleteUser(ctx context.Context, id int) error
}

type usersService struct {
	UsersStore store.UsersStore
}

func NewUsersService(store store.UsersStore) UsersService {
	return &usersService{UsersStore: store}
}

func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return addr.Address == email
}

func (s *usersService) SearchUserByID(ctx context.Context, id int) (*models.User, error) {
	user, err := s.UsersStore.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("%w : %w", ErrUserNotFound, err)
		}
		return nil, fmt.Errorf("usersService.SearchUserByID : %w", err)
	}

	return user, nil
}

func (s *usersService) SearchAllUsers(ctx context.Context) ([]models.User, error) {
	users, err := s.UsersStore.GetAllUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("usersService.SearchAllUsers : %w", err)
	}

	return users, nil
}

func (s *usersService) CreateUser(ctx context.Context, user models.User) error {
	switch {
	case utf8.RuneCountInString(user.Password) < 8:
		return ErrPasswordTooShort
	case len(user.Password) > 72:
		return ErrPasswordTooLong
	case !isValidEmail(user.Email):
		return ErrInvalidEmail
	}

	byteHash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		if errors.Is(err, bcrypt.ErrPasswordTooLong) {
			return fmt.Errorf("%w : password exceeds 72 bytes", ErrPasswordTooLong)
		}
		return fmt.Errorf("usersService.CreateUser hashing password: %w", err)
	}

	user.Password = string(byteHash)

	err = s.UsersStore.CreateUser(ctx, user)
	if err != nil {
		return fmt.Errorf("usersService.CreateUser : %w", err)
	}
	return nil
}

func (s *usersService) UpdateUser(ctx context.Context, user models.User) error {
	switch {
	case !isValidEmail(user.Email):
		return ErrInvalidEmail
	}
	err := s.UsersStore.UpdateUser(ctx, user)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w : %w", ErrUserNotFound, err)
		}
		return fmt.Errorf("usersService.UpdateUser : %w", err)
	}
	return nil
}

func (s *usersService) DeleteUser(ctx context.Context, id int) error {
	err := s.UsersStore.DeleteUser(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("%w : %w", ErrUserNotFound, err)
		}
		return fmt.Errorf("usersService.DeleteUser : %w", err)
	}
	return nil
}
