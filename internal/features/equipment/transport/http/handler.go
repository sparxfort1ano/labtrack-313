package http

import (
	"context"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/server"
)

type EquipmentService interface {
	List(ctx context.Context, f domain.EquipmentFilter) ([]domain.Equipment, error)
}

type LocationsService interface {
	List(ctx context.Context) ([]domain.Location, error)
}

type EquipmentHTTPHandler struct {
	equipment EquipmentService
	locations LocationsService
	render    *render.Renderer
}

func NewEquipmentHTTPHandler(
	equipment EquipmentService,
	locations LocationsService,
	renderer *render.Renderer,
) *EquipmentHTTPHandler {
	return &EquipmentHTTPHandler{equipment: equipment, locations: locations, render: renderer}
}

func (h *EquipmentHTTPHandler) Routes() []server.Route {
	return []server.Route{
		{
			Pattern: "GET /equipment",
			Handler: h.List,
		},
	}
}
