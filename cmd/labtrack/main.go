package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/sparxfort1ano/labtrack-313/internal/core/config"
	"github.com/sparxfort1ano/labtrack-313/internal/core/healthcheck"
	"github.com/sparxfort1ano/labtrack-313/internal/core/logger"
	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
	"github.com/sparxfort1ano/labtrack-313/internal/core/timeutil"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/render"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/server"
	dashboardPostgres "github.com/sparxfort1ano/labtrack-313/internal/features/dashboard/repository/postgres"
	dashboardService "github.com/sparxfort1ano/labtrack-313/internal/features/dashboard/service"
	dashboardHTTP "github.com/sparxfort1ano/labtrack-313/internal/features/dashboard/transport/http"
	demoService "github.com/sparxfort1ano/labtrack-313/internal/features/demo/service"
	demoHTTP "github.com/sparxfort1ano/labtrack-313/internal/features/demo/transport/http"
	equipmentPostgres "github.com/sparxfort1ano/labtrack-313/internal/features/equipment/repository/postgres"
	equipmentService "github.com/sparxfort1ano/labtrack-313/internal/features/equipment/service"
	equipmentHTTP "github.com/sparxfort1ano/labtrack-313/internal/features/equipment/transport/http"
	locationsPostgres "github.com/sparxfort1ano/labtrack-313/internal/features/locations/repository/postgres"
	locationsService "github.com/sparxfort1ano/labtrack-313/internal/features/locations/service"
	locationsHTTP "github.com/sparxfort1ano/labtrack-313/internal/features/locations/transport/http"
	sessionHTTP "github.com/sparxfort1ano/labtrack-313/internal/features/session/transport/http"
	ticketsPostgres "github.com/sparxfort1ano/labtrack-313/internal/features/tickets/repository/postgres"
	ticketsService "github.com/sparxfort1ano/labtrack-313/internal/features/tickets/service"
	ticketsHTTP "github.com/sparxfort1ano/labtrack-313/internal/features/tickets/transport/http"
	"github.com/sparxfort1ano/labtrack-313/internal/seed"
	"github.com/sparxfort1ano/labtrack-313/migrations"
	"github.com/sparxfort1ano/labtrack-313/web"
	"go.uber.org/zap"
)

func main() {
	healthcheckMode := flag.Bool("healthcheck", false, "probe /health and exit (for Docker healthcheck)")
	flag.Parse()

	cfg := config.NewConfigMust()

	if *healthcheckMode {
		if err := healthcheck.Probe(cfg.HTTPConfig.Addr); err != nil {
			fmt.Fprintln(os.Stderr, "healthcheck failed:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	log, err := logger.NewLogger(cfg.LoggerConfig)
	if err != nil {
		fmt.Println("failed to init app logger:", err)
		os.Exit(1)
	}
	defer log.Close()

	log.Debug("display time zone", zap.Any("zone", cfg.TimeZone.String()))

	log.Debug("initializing postgres connection pool")
	pool, err := postgres.NewPool(ctx, cfg.PostgresConfig)
	if err != nil {
		log.Fatal("failed to initialize postgres pool", zap.Error(err))
	}
	defer pool.Close()

	log.Debug("applying migrations")
	if err := postgres.Migrate(ctx, pool, migrations.FS); err != nil {
		log.Fatal("failed tp apply migrations", zap.Error(err))
	}

	if cfg.SeedOnStart {
		seeded, err := seed.Seed(ctx, pool)
		if err != nil {
			log.Fatal("failed to seed database", zap.Error(err))
		}
		log.Info("demo data", zap.Bool("seeded", seeded))
	}

	locationsSvc := locationsService.NewLocationsService(
		locationsPostgres.NewLocationsRepository(pool),
	)
	equipmentSvc := equipmentService.NewEquipmentService(
		equipmentPostgres.NewEquipmentRepository(pool),
	)
	ticketsSvc := ticketsService.NewTicketsService(
		ticketsPostgres.NewTicketsRepository(pool),
	)

	renderer, err := render.New(web.FS, timeutil.NewFormatter(cfg.TimeZone))
	if err != nil {
		log.Fatal("failed to init templates", zap.Error(err))
	}

	equipmentHandler := equipmentHTTP.NewEquipmentHTTPHandler(
		equipmentSvc,
		locationsSvc,
		ticketsSvc,
		renderer,
	)
	locationsHandler := locationsHTTP.NewLocationsHTTPHandler(locationsSvc, renderer)
	ticketsHandler := ticketsHTTP.NewTicketsHTTPHandler(ticketsSvc, renderer)
	dashboardHandler := dashboardHTTP.NewDashboardHTTPHandler(
		dashboardService.NewDashboardService(dashboardPostgres.NewDashboardRepository(pool)),
		renderer,
	)
	demoHandler := demoHTTP.NewDemoHTTPHandler(
		demoService.NewDemoService(equipmentSvc, ticketsSvc, func(ctx context.Context) error {
			return seed.Reset(ctx, pool)
		}),
	)

	log.Debug("initializing HTTP server")
	httpServer := server.NewHTTPServer(
		cfg.HTTPConfig, log,
		middleware.RequestID(),
		middleware.Logger(log),
		middleware.Trace(),
		middleware.Panic(),
		middleware.Role(),
	)

	httpServer.RegisterRoutes(equipmentHandler.Routes()...)
	httpServer.RegisterRoutes(ticketsHandler.Routes()...)
	httpServer.RegisterRoutes(sessionHTTP.NewSessionHTTPHandler().Routes()...)
	httpServer.RegisterRoutes(locationsHandler.Routes()...)
	httpServer.RegisterRoutes(dashboardHandler.Routes()...)
	httpServer.RegisterRoutes(demoHandler.Routes()...)

	staticFS, err := fs.Sub(web.FS, "static")
	if err != nil {
		log.Fatal("failed to open static fs", zap.Error(err))
	}
	httpServer.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticFS)))

	httpServer.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/equipment", http.StatusSeeOther)
	})
	httpServer.HandleFunc("GET "+healthcheck.Path, healthcheck.Handler)

	if err := httpServer.Run(ctx); err != nil {
		log.Error("HTTP server run error", zap.Error(err))
	}
}
