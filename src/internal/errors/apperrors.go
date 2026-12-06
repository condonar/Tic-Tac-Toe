package apperrors

import "errors"

var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidArgument = errors.New("invalid argument")
	ErrConflict        = errors.New("conflict")
	ErrValidation      = errors.New("validation")
	ErrBadRequest      = errors.New("bad request")
	ErrInternal        = errors.New("internal")
)
