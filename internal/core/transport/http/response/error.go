package response

import (
	"errors"
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
	"github.com/sparxfort1ano/labtrack-313/internal/core/logger"
	"go.uber.org/zap"
)

// Error maps a domain error to an HTTP status and logs it.
func Error(w http.ResponseWriter, r *http.Request, err error, msg string) {
	log := logger.FromContext(r.Context())

	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, errs.ErrInvalidArgument):
		code = http.StatusBadRequest
		log.Warn(msg, zap.Error(err))
	case errors.Is(err, errs.ErrNotFound):
		code = http.StatusNotFound
		log.Warn(msg, zap.Error(err))
	case errors.Is(err, errs.ErrConflict):
		code = http.StatusConflict
		log.Warn(msg, zap.Error(err))
	default:
		log.Error(msg, zap.Error(err))
	}
	http.Error(w, http.StatusText(code), code)
}
