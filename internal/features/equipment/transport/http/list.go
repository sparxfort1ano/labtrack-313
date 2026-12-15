package http

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/errs"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
)

type statusOption struct {
	Value string
	Label string
}

// listPage is the data passed to equipment.html.
type listPage struct {
	render.Base
	Items      []domain.Equipment
	Locations  []domain.Location
	Statuses   []statusOption
	LocationID int    // 0 = all
	Status     string // "" = all
}

func (h *EquipmentHTTPHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	role := middleware.RoleFromContext(ctx)

	filter, err := filterFromQuery(r)
	if err != nil {
		response.Error(w, r, err, "failed to parse filter")
		return
	}

	items, err := h.equipment.List(ctx, filter)
	if err != nil {
		response.Error(w, r, err, "failed to list equipment")
		return
	}

	page := listPage{Base: render.Base{Role: role}, Items: items}

	w.Header().Add("Vary", "HX-Request")
	if r.Header.Get("HX-Request") == "true" {
		// HTMX asked: the table is enough, no need for locations, layout, etc.
		if err := h.render.Fragment(w, http.StatusOK, "equipment.html", "equipment_table", page); err != nil {
			response.Error(w, r, err, "failed to render fragment")
		}
		return
	}

	locations, err := h.locations.List(ctx)
	if err != nil {
		response.Error(w, r, err, "failed to list locations")
		return
	}

	page.Locations, page.Statuses = locations, statusOptions()
	if filter.LocationID != nil {
		page.LocationID = *filter.LocationID
	}
	if filter.Status != nil {
		page.Status = string(*filter.Status)
	}

	if err := h.render.Page(w, http.StatusOK, "equipment.html", page); err != nil {
		response.Error(w, r, err, "failed to render page")
		return
	}
}

func filterFromQuery(r *http.Request) (domain.EquipmentFilter, error) {
	q := r.URL.Query()
	var f domain.EquipmentFilter // an empty value means no filter

	if v := q.Get("location"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil || id <= 0 {
			return f, fmt.Errorf("location %q: %w", v, errs.ErrInvalidArgument)
		}
		f.LocationID = &id
	}
	if v := q.Get("status"); v != "" {
		s := domain.EquipmentStatus(v)
		f.Status = &s // validity is checked by the service
	}
	return f, nil
}

func statusOptions() []statusOption {
	all := []domain.EquipmentStatus{
		domain.StatusOperational, domain.StatusNeedsService,
		domain.StatusInRepair, domain.StatusDecommissioned,
	}
	opts := make([]statusOption, 0, len(all))
	for _, s := range all {
		opts = append(opts, statusOption{Value: string(s), Label: render.StatusLabel(s)})
	}
	return opts
}
