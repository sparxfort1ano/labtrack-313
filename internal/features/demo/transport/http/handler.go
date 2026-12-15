package http

import (
	"context"
	"net/http"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/logger"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/response"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/server"
	"go.uber.org/zap"
)

type DemoService interface {
	SimulateFailure(ctx context.Context) (domain.Ticket, error)
	Reset(ctx context.Context) error
}

type DemoHTTPHandler struct {
	demo DemoService
}

func NewDemoHTTPHandler(demo DemoService) *DemoHTTPHandler {
	return &DemoHTTPHandler{demo: demo}
}

func (h *DemoHTTPHandler) Routes() []server.Route {
	engineer := []middleware.Middleware{middleware.Require(domain.Role.CanManageEquipment)}
	return []server.Route{
		{Pattern: "POST /demo/simulate-failure", Handler: h.SimulateFailure, Middleware: engineer},
		{Pattern: "POST /demo/reset", Handler: h.Reset, Middleware: engineer},
	}
}

func (h *DemoHTTPHandler) SimulateFailure(w http.ResponseWriter, r *http.Request) {
	t, err := h.demo.SimulateFailure(r.Context())
	if err != nil {
		response.Error(w, r, err, "failed to simulate failure")
		return
	}
	logger.FromContext(r.Context()).Info("simulated failure",
		zap.Int("ticket_id", t.ID), zap.Int("equipment_id", t.EquipmentID))
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *DemoHTTPHandler) Reset(w http.ResponseWriter, r *http.Request) {
	if err := h.demo.Reset(r.Context()); err != nil {
		response.Error(w, r, err, "failed to reset demo data")
		return
	}
	logger.FromContext(r.Context()).Info("demo data reset")
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}
