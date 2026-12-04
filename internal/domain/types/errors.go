package types

import "errors"

var (
	ErrFaqNotFound      = errors.New("Faq not found")
	ErrFaqAlreadyExists = errors.New("Faq already exists")
	ErrInvalidStatus    = errors.New("invalid device status")
)
