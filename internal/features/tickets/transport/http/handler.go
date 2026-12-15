package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/request"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/server"
)

type TicketsService interface {
	Create(ctx context.Context, t domain.Ticket) (domain.Ticket, error)
	Start(ctx context.Context, id int) error
	Close(ctx context.Context, id int, resolution string) error
	Kinds(ctx context.Context) ([]domain.TicketKind, error)
	CreateKind(ctx context.Context, name string) (domain.TicketKind, error)
	List(ctx context.Context, f domain.TicketFilter) ([]domain.TicketListItem, error)
}

type TicketsHTTPHandler struct {
	tickets TicketsService
	render  *render.Renderer
}

func NewTicketsHTTPHandler(tickets TicketsService, render *render.Renderer) *TicketsHTTPHandler {
	return &TicketsHTTPHandler{tickets: tickets, render: render}
}

func (h *TicketsHTTPHandler) Routes() []server.Route {
	engineer := []middleware.Middleware{middleware.Require(domain.Role.CanManageTickets)}
	return []server.Route{
		{
			Pattern: "POST /equipment/{id}/tickets",
			Handler: h.Create,
		},
		{
			Pattern:    "POST /equipment/{id}/tickets/{ticketID}/start",
			Handler:    h.Start,
			Middleware: engineer,
		},
		{
			Pattern:    "POST /equipment/{id}/tickets/{ticketID}/close",
			Handler:    h.Close,
			Middleware: engineer,
		},
		{
			Pattern: "GET /ticket-kinds",
			Handler: h.Kinds,
		},
		{
			Pattern:    "POST /ticket-kinds",
			Handler:    h.CreateKind,
			Middleware: engineer,
		},
		{
			Pattern: "GET /tickets",
			Handler: h.List,
		},
	}
}

// backToCard is the "Redirect" of Post/Redirect/Get: the client re-fetches the card.
func backToCard(w http.ResponseWriter, r *http.Request, equipmentID int) {
	http.Redirect(w, r, fmt.Sprintf("/equipment/%d", equipmentID), http.StatusSeeOther)
}

func (h *TicketsHTTPHandler) Create(w http.ResponseWriter, r *http.Request) {
	eqID, err := request.PathInt(r, "id")
	if err != nil {
		response.Error(w, r, err, "failed to parse equipment id")
		return
	}

	kindID, err := request.FormInt(r, "kind")
	if err != nil {
		response.Error(w, r, err, "failed to parse ticket kind")
		return
	}

	_, err = h.tickets.Create(r.Context(), domain.Ticket{
		EquipmentID: eqID,
		Kind:        domain.TicketKind{ID: kindID},
		Description: r.PostFormValue("description"),
		Priority:    domain.TicketPriority(r.PostFormValue("priority")),
	})
	if err != nil {
		response.Error(w, r, err, "failed to create ticket")
		return
	}
	backToCard(w, r, eqID)
}

func (h *TicketsHTTPHandler) Start(w http.ResponseWriter, r *http.Request) {
	eqID, ticketID, err := ids(r)
	if err != nil {
		response.Error(w, r, err, "failed to parse ids")
		return
	}
	if err := h.tickets.Start(r.Context(), ticketID); err != nil {
		response.Error(w, r, err, "failed to start ticket")
		return
	}
	backToCard(w, r, eqID)
}

func (h *TicketsHTTPHandler) Close(w http.ResponseWriter, r *http.Request) {
	eqID, ticketID, err := ids(r)
	if err != nil {
		response.Error(w, r, err, "failed to parse ids")
		return
	}
	if err := h.tickets.Close(r.Context(), ticketID, r.PostFormValue("resolution")); err != nil {
		response.Error(w, r, err, "failed to close ticket")
		return
	}
	backToCard(w, r, eqID)
}

func ids(r *http.Request) (equipmentID, ticketID int, err error) {
	if equipmentID, err = request.PathInt(r, "id"); err != nil {
		return 0, 0, err
	}
	if ticketID, err = request.PathInt(r, "ticketID"); err != nil {
		return 0, 0, err
	}
	return equipmentID, ticketID, nil
}
