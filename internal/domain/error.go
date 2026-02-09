package domain

import (
	"errors"
	"fmt"
)

var ErrValidation = errors.New("validation error")
var ErrRoomNotAvailable = errors.New("room not available")

func NewValidationError(msg string) error {
	return fmt.Errorf("%w: %s", ErrValidation, msg)
}
