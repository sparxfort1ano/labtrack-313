package http

import (
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
)

type kindsPage struct {
	render.Base
	Items []domain.TicketKind
}

func (h *TicketsHTTPHandler) Kinds(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	items, err := h.tickets.Kinds(ctx)
	if err != nil {
		response.Error(w, r, err, "failed to list ticket kinds")
		return
	}
	page := kindsPage{Base: render.Base{Role: middleware.RoleFromContext(ctx)}, Items: items}
	if err := h.render.View(w, r, "ticket_kinds.html", "kinds_list", page); err != nil {
		response.Error(w, r, err, "failed to render ticket kinds")
	}
}

func (h *TicketsHTTPHandler) CreateKind(w http.ResponseWriter, r *http.Request) {
	if _, err := h.tickets.CreateKind(r.Context(), r.PostFormValue("name")); err != nil {
		response.Error(w, r, err, "failed to create ticket kind")
		return
	}
	http.Redirect(w, r, "/ticket-kinds", http.StatusSeeOther)
}
