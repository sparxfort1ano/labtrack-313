package http

import (
	"context"
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/server"
)

type DashboardService interface {
	Get(ctx context.Context) (domain.Dashboard, error)
}

type DashboardHTTPHandler struct {
	dashboard DashboardService
	render    *render.Renderer
}

func NewDashboardHTTPHandler(dashboard DashboardService, renderer *render.Renderer) *DashboardHTTPHandler {
	return &DashboardHTTPHandler{dashboard: dashboard, render: renderer}
}

func (h *DashboardHTTPHandler) Routes() []server.Route {
	return []server.Route{{Pattern: "GET /dashboard", Handler: h.Get}}
}

type dashboardPage struct {
	render.Base
	D domain.Dashboard
}

func (h *DashboardHTTPHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	d, err := h.dashboard.Get(ctx)
	if err != nil {
		response.Error(w, r, err, "failed to get dashboard")
		return
	}
	page := dashboardPage{Base: render.Base{Role: middleware.RoleFromContext(ctx)}, D: d}
	if err := h.render.View(w, r, "dashboard.html", "dashboard_body", page); err != nil {
		response.Error(w, r, err, "failed to render dashboard")
	}
}
