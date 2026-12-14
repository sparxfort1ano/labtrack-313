package http

import (
	"context"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/server"
)

type EquipmentService interface {
	List(ctx context.Context, f domain.EquipmentFilter) ([]domain.Equipment, error)
	Get(ctx context.Context, id int) (domain.Equipment, error)
	Events(ctx context.Context, equipmentID int) ([]domain.Event, error)
}

type LocationsService interface {
	List(ctx context.Context) ([]domain.Location, error)
}

type TicketsService interface {
	ListByEquipment(ctx context.Context, equipmentID int) ([]domain.Ticket, error)
	Kinds(ctx context.Context) ([]domain.TicketKind, error)
}

type EquipmentHTTPHandler struct {
	equipment EquipmentService
	locations LocationsService
	tickets   TicketsService
	render    *render.Renderer
}

func NewEquipmentHTTPHandler(
	equipment EquipmentService,
	locations LocationsService,
	tickets TicketsService,
	renderer *render.Renderer,
) *EquipmentHTTPHandler {
	return &EquipmentHTTPHandler{
		equipment: equipment,
		locations: locations,
		tickets:   tickets,
		render:    renderer,
	}
}

func (h *EquipmentHTTPHandler) Routes() []server.Route {
	return []server.Route{
		{
			Pattern: "GET /equipment",
			Handler: h.List,
		},
		{
			Pattern: "GET /equipment/{id}",
			Handler: h.Card,
		},
	}
}
