package http

import (
	"context"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/server"
)

type EquipmentService interface {
	List(ctx context.Context, f domain.EquipmentFilter) ([]domain.Equipment, error)
	Get(ctx context.Context, id int) (domain.Equipment, error)
	Events(ctx context.Context, equipmentID int) ([]domain.Event, error)
	Decommission(ctx context.Context, id int, reason string) error
	UpdateConfig(ctx context.Context, id int, os string, software []string) error
	Create(ctx context.Context, e domain.Equipment) (domain.Equipment, error)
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
	engineer := []middleware.Middleware{middleware.Require(domain.Role.CanManageEquipment)}
	return []server.Route{
		{
			Pattern: "GET /equipment",
			Handler: h.List,
		},
		{
			Pattern: "GET /equipment/{id}",
			Handler: h.Card,
		},
		{
			Pattern:    "POST /equipment/{id}/decommission",
			Handler:    h.Decommission,
			Middleware: engineer,
		},
		{
			Pattern:    "POST /equipment/{id}/config",
			Handler:    h.UpdateConfig,
			Middleware: engineer,
		},
		{
			Pattern:    "GET /equipment/new",
			Handler:    h.New,
			Middleware: engineer,
		},
		{
			Pattern:    "POST /equipment",
			Handler:    h.Create,
			Middleware: engineer,
		},
	}
}
