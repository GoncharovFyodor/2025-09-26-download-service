package errors

import "errors"

var (
	ErrTaskAlreadyExists = errors.New("task already exists")
	ErrNotFound          = errors.New("not found")
)
