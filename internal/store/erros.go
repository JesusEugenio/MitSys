package store

import (
	"errors"
	"fmt"
	"log/slog"
)

var (
	ErrNotFound            = errors.New("element not found")
	ErrDuplicatedKey       = errors.New("element already exists")
	ErrForeignKeyViolation = errors.New("invalid reference")
	ErrConflict            = errors.New("conflict")
	ErrInsufficientStock   = errors.New("insufficient stock")
	ErrInternal            = errors.New("internal server fail")

	ErrDBQuery = errors.New("error querying products")
	ErrDBScan  = errors.New("error scanning product row")
	ErrDBIt    = errors.New("error iterating products row")

	ErrProductNotFound = errors.New("product not found")
)

type DBError struct {
	Operation  string
	Constraint string
	Input      any
	Err        error
	Cause      error
}

func (e *DBError) Error() string {
	return fmt.Sprintf("%s [%v]: %v (constraint: %s, cause: %v)", e.Operation, e.Input, e.Err, e.Constraint, e.Cause)
}

func (e *DBError) Unwrap() error {
	return e.Err
}

func (e *DBError) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("operation", e.Operation),
		slog.String("constraint", e.Constraint),
		slog.Any("input", e.Input),
		slog.String("err", e.Err.Error()),
		slog.Any("cause", e.Cause),
	)
}
