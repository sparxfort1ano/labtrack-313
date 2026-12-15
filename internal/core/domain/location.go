package domain

import (
	"fmt"
	"unicode/utf8"

	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

type Location struct {
	ID          int
	Name        string
	Description string
}

const (
	maxLocationNameLen = 100
	maxLocationDescLen = 300
)

func (l Location) Validate() error {
	if n := utf8.RuneCountInString(l.Name); n == 0 || n > maxLocationNameLen {
		return fmt.Errorf("location name length %d: %w", n, errs.ErrInvalidArgument)
	}
	if n := utf8.RuneCountInString(l.Description); n > maxLocationDescLen {
		return fmt.Errorf("location description length %d: %w", n, errs.ErrInvalidArgument)
	}
	return nil
}
