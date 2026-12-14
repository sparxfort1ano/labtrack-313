package request

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
)

// PathInt reads a positive integer path parameter, e.g. {id}.
func PathInt(r *http.Request, name string) (int, error) {
	return positiveInt(name, r.PathValue(name))
}

// FormInt reads a positive integer from a POST form field.
func FormInt(r *http.Request, name string) (int, error) {
	return positiveInt(name, r.PostFormValue(name))
}

func positiveInt(name, v string) (int, error) {
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("param %s=%q: %w", name, v, errs.ErrInvalidArgument)
	}
	return n, nil
}
