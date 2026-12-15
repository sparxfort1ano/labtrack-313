package http

import (
	"context"
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/request"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/server"
)

type LocationsService interface {
	List(ctx context.Context) ([]domain.Location, error)
	Create(ctx context.Context, l domain.Location) (domain.Location, error)
	Update(ctx context.Context, l domain.Location) error
}

type LocationsHTTPHandler struct {
	locations LocationsService
	render    *render.Renderer
}

func NewLocationsHTTPHandler(locations LocationsService, renderer *render.Renderer) *LocationsHTTPHandler {
	return &LocationsHTTPHandler{locations: locations, render: renderer}
}

func (h *LocationsHTTPHandler) Routes() []server.Route {
	engineer := []middleware.Middleware{middleware.Require(domain.Role.CanManageEquipment)}
	return []server.Route{
		{Pattern: "GET /locations", Handler: h.List},
		{Pattern: "POST /locations", Handler: h.Create, Middleware: engineer},
		{Pattern: "POST /locations/{id}", Handler: h.Update, Middleware: engineer},
	}
}

type locationsPage struct {
	render.Base
	Items []domain.Location
}

func (h *LocationsHTTPHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	items, err := h.locations.List(ctx)
	if err != nil {
		response.Error(w, r, err, "failed to list locations")
		return
	}
	page := locationsPage{Base: render.Base{Role: middleware.RoleFromContext(ctx)}, Items: items}
	if err := h.render.View(w, r, "locations.html", "locations_list", page); err != nil {
		response.Error(w, r, err, "failed to render locations")
	}
}

func (h *LocationsHTTPHandler) Create(w http.ResponseWriter, r *http.Request) {
	_, err := h.locations.Create(r.Context(), domain.Location{
		Name:        r.PostFormValue("name"),
		Description: r.PostFormValue("description"),
	})
	if err != nil {
		response.Error(w, r, err, "failed to create location")
		return
	}
	http.Redirect(w, r, "/locations", http.StatusSeeOther)
}

func (h *LocationsHTTPHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathInt(r, "id")
	if err != nil {
		response.Error(w, r, err, "failed to parse location id")
		return
	}
	err = h.locations.Update(r.Context(), domain.Location{
		ID:          id,
		Name:        r.PostFormValue("name"),
		Description: r.PostFormValue("description"),
	})
	if err != nil {
		response.Error(w, r, err, "failed to update location")
		return
	}
	http.Redirect(w, r, "/locations", http.StatusSeeOther)
}
