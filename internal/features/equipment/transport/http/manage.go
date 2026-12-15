package http

import (
	"fmt"
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/request"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
)

func backToCard(w http.ResponseWriter, r *http.Request, id int) {
	http.Redirect(w, r, fmt.Sprintf("/equipment/%d", id), http.StatusSeeOther)
}

func (h *EquipmentHTTPHandler) Decommission(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathInt(r, "id")
	if err != nil {
		response.Error(w, r, err, "failed to parse equipment id")
		return
	}
	if err := h.equipment.Decommission(r.Context(), id, r.PostFormValue("reason")); err != nil {
		response.Error(w, r, err, "failed to decommission equipment")
		return
	}
	backToCard(w, r, id)
}

func (h *EquipmentHTTPHandler) UpdateConfig(w http.ResponseWriter, r *http.Request) {
	id, err := request.PathInt(r, "id")
	if err != nil {
		response.Error(w, r, err, "failed to parse equipment id")
		return
	}
	software := domain.ParseSoftware(r.PostFormValue("software"))
	if err := h.equipment.UpdateConfig(r.Context(), id, r.PostFormValue("os"), software); err != nil {
		response.Error(w, r, err, "failed to update equipment config")
		return
	}
	backToCard(w, r, id)
}
