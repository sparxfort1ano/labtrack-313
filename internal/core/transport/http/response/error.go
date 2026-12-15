package response

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
	"github.com/sparxfort1ano/labtrack-313/internal/core/logger"
	"go.uber.org/zap"
)

// Error maps a domain error to an HTTP status and logs it.
// For HTMX requests it answers with a small HTML message routed into #flash.
func Error(w http.ResponseWriter, r *http.Request, err error, msg string) {
	log := logger.FromContext(r.Context())

	code := http.StatusInternalServerError
	text := "Внутренняя ошибка сервера"
	switch {
	case errors.Is(err, errs.ErrInvalidArgument):
		code, text = http.StatusBadRequest, "Некорректные данные запроса"
		log.Warn(msg, zap.Error(err))
	case errors.Is(err, errs.ErrNotFound):
		code, text = http.StatusNotFound, "Объект не найден"
		log.Warn(msg, zap.Error(err))
	case errors.Is(err, errs.ErrConflict):
		code, text = http.StatusConflict, "Действие недоступно: состояние уже изменилось. Обновите страницу"
		log.Warn(msg, zap.Error(err))
	case errors.Is(err, errs.ErrForbidden):
		code, text = http.StatusForbidden, "Недостаточно прав для этого действия"
		log.Warn(msg, zap.Error(err))
	case errors.Is(err, errs.ErrAlreadyExists):
		code, text = http.StatusConflict, "Такая запись уже существует"
		log.Warn(msg, zap.Error(err))
	default:
		log.Error(msg, zap.Error(err))
	}

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Retarget", "#flash")
		w.Header().Set("HX-Reswap", "innerHTML")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(code)
		fmt.Fprintf(w, `<article class="flash-error">%s</article>`, text)
		return
	}

	http.Error(w, http.StatusText(code), code)
}
