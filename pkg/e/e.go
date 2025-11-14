package e

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("order not found")

var (
	ErrInvalid  = errors.New("invalid")  // 400/422
	ErrConflict = errors.New("conflict") // 409
)

func Wrap(message string, err error) error {
	return fmt.Errorf("%s: %w", message, err)
}
