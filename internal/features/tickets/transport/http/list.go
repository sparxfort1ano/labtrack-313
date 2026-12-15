package http

import (
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
)

type statusOption struct {
	Value, Label string
}

type ticketsPage struct {
	render.Base
	Items    []domain.TicketListItem
	Statuses []statusOption
	Status   string // "" = all
}

func (h *TicketsHTTPHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	status := r.URL.Query().Get("status")
	var f domain.TicketFilter
	if status != "" {
		s := domain.TicketStatus(status)
		f.Status = &s // validity is checked by the service
	}

	items, err := h.tickets.List(ctx, f)
	if err != nil {
		response.Error(w, r, err, "failed to list tickets")
		return
	}

	page := ticketsPage{
		Base:     render.Base{Role: middleware.RoleFromContext(ctx)},
		Items:    items,
		Statuses: ticketStatusOptions(),
		Status:   status,
	}
	if err := h.render.View(w, r, "tickets.html", "tickets_table", page); err != nil {
		response.Error(w, r, err, "failed to render tickets")
	}
}

func ticketStatusOptions() []statusOption {
	all := []domain.TicketStatus{domain.TicketNew, domain.TicketInProgress, domain.TicketClosed}
	opts := make([]statusOption, 0, len(all))
	for _, s := range all {
		opts = append(opts, statusOption{Value: string(s), Label: render.TicketStatusLabel(s)})
	}
	return opts
}
