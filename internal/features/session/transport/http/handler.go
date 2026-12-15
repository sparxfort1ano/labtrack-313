package http

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/server"
)

type SessionHTTPHandler struct{}

func NewSessionHTTPHandler() *SessionHTTPHandler {
	return &SessionHTTPHandler{}
}

func (h *SessionHTTPHandler) Routes() []server.Route {
	return []server.Route{{Pattern: "POST /role", Handler: h.SetRole}}
}

func (h *SessionHTTPHandler) SetRole(w http.ResponseWriter, r *http.Request) {
	role := domain.Role(r.PostFormValue("role"))
	if !role.Valid() {
		response.Error(w, r, fmt.Errorf("role %q: %w", role, errs.ErrInvalidArgument), "invalid role")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     middleware.RoleCookie,
		Value:    string(role),
		Path:     "/",
		MaxAge:   30 * 24 * 3600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	// The page must be re-rendered for the new role: ask htmx to reload it.
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Refresh", "true")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, backPath(r), http.StatusSeeOther)
}

// backPath returns the path of the Referer; only the path, so no open redirect.
func backPath(r *http.Request) string {
	u, err := url.Parse(r.Referer())
	if err != nil {
		return "/equipment"
	}
	p := u.RequestURI()
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") {
		return "/equipment"
	}
	return p
}
