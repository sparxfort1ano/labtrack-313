package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/sparxfort1ano/labtrack-313/internal/core/config"
	"github.com/sparxfort1ano/labtrack-313/internal/core/healthcheck"
	"github.com/sparxfort1ano/labtrack-313/internal/core/http/transport/middleware"
	"github.com/sparxfort1ano/labtrack-313/internal/core/http/transport/server"
	"github.com/sparxfort1ano/labtrack-313/internal/core/logger"
	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
	"github.com/sparxfort1ano/labtrack-313/internal/seed"
	"github.com/sparxfort1ano/labtrack-313/migrations"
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

	log.Debug("initializing HTTP server")
	httpServer := server.NewHTTPServer(
		cfg.HTTPConfig,
		log,
		middleware.RequestID(),
		middleware.Logger(log),
		middleware.Trace(),
		middleware.Panic(),
	)

	httpServer.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<h1>LabTrack 313</h1><p>Hello from Go!</p>")
	})
	httpServer.HandleFunc("GET "+healthcheck.Path, healthcheck.Handler)

	if err := httpServer.Run(ctx); err != nil {
		log.Error("HTTP server run error", zap.Error(err))
	}
}
