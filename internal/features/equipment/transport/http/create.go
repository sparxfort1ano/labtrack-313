package http

import (
	"fmt"
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/request"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
)

type newPage struct {
	render.Base
	Locations []domain.Location
}

func (h *EquipmentHTTPHandler) New(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	locations, err := h.locations.List(ctx)
	if err != nil {
		response.Error(w, r, err, "failed to list locations")
		return
	}
	page := newPage{Base: render.Base{Role: middleware.RoleFromContext(ctx)}, Locations: locations}
	if err := h.render.Page(w, http.StatusOK, "equipment_new.html", page); err != nil {
		response.Error(w, r, err, "failed to render page")
	}
}

func (h *EquipmentHTTPHandler) Create(w http.ResponseWriter, r *http.Request) {
	locationID, err := request.FormInt(r, "location")
	if err != nil {
		response.Error(w, r, err, "failed to parse location")
		return
	}
	created, err := h.equipment.Create(r.Context(), domain.Equipment{
		InventoryNumber: r.PostFormValue("inventory_number"),
		Name:            r.PostFormValue("name"),
		Location:        domain.Location{ID: locationID},
		OS:              r.PostFormValue("os"),
		Software:        domain.ParseSoftware(r.PostFormValue("software")),
	})
	if err != nil {
		response.Error(w, r, err, "failed to create equipment")
		return
	}

	path := fmt.Sprintf("/equipment/%d", created.ID)
	if r.Header.Get("HX-Request") == "true" {
		// Different page, not a fragment: ask htmx to navigate there.
		w.Header().Set("HX-Redirect", path)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}
