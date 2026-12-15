package http

import (
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/request"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
)

// cardPage is the data passed to equipment_card.html.
type cardPage struct {
	render.Base
	Equipment  domain.Equipment
	Events     []domain.Event
	Tickets    []domain.Ticket
	OpenTicket *domain.Ticket
	Kinds      []domain.TicketKind
}

func (h *EquipmentHTTPHandler) Card(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	role := middleware.RoleFromContext(ctx)

	id, err := request.PathInt(r, "id")
	if err != nil {
		response.Error(w, r, err, "failed to parse equipment id")
		return
	}

	eq, err := h.equipment.Get(ctx, id)
	if err != nil {
		response.Error(w, r, err, "failed to get equipment")
		return
	}

	events, err := h.equipment.Events(ctx, id)
	if err != nil {
		response.Error(w, r, err, "failed to list events")
		return
	}

	tickets, err := h.tickets.ListByEquipment(ctx, id)
	if err != nil {
		response.Error(w, r, err, "failed to list tickets")
		return
	}

	kinds, err := h.tickets.Kinds(ctx)
	if err != nil {
		response.Error(w, r, err, "failed to list ticket kinds")
		return
	}

	page := cardPage{
		Base:      render.Base{Role: role},
		Equipment: eq,
		Events:    events,
		Tickets:   tickets,
		Kinds:     kinds,
	}

	for i := range tickets { // at most one non-closed ticket (DB guarantees it)
		if tickets[i].Status != domain.TicketClosed {
			page.OpenTicket = &tickets[i]
			break
		}
	}

	w.Header().Add("Vary", "HX-Request")
	if r.Header.Get("HX-Request") == "true" {
		if err := h.render.Fragment(w, http.StatusOK, "equipment_card.html", "card", page); err != nil {
			response.Error(w, r, err, "failed to render fragment")
		}
		return
	}

	if err := h.render.Page(w, http.StatusOK, "equipment_card.html", page); err != nil {
		response.Error(w, r, err, "failed to render page")
	}
}
