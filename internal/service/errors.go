package service

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidUserData    = errors.New("invalid user data")
	ErrUserNotFound       = errors.New("user not found")
	ErrPasswordTooShort   = errors.New("password too short")
	ErrPasswordTooLong    = errors.New("password too long")
	ErrInvalidEmail       = errors.New("invalid email")

	ErrSaleNotFound         = errors.New("sale not found")
	ErrSaleAlreadyCancelled = errors.New("sale already cancelled")
	ErrInsufficientStock    = errors.New("insufficient stock")
	ErrProductNotFound      = errors.New("product not found")

	ErrCustomerNotFound        = errors.New("customer not found")
	ErrInvalidCustomerData     = errors.New("invalid customer data")
	ErrCustomerFullNameTooLong = errors.New("customer full name too long")
	ErrCustomerAddressTooLong  = errors.New("customer address too long")
	ErrCustomerPhoneTooLong    = errors.New("customer phone too long")
)
