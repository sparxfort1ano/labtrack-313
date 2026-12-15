package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/sparxfort1ano/labtrack-313/internal/core/logger"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/middleware"
	"go.uber.org/zap"
)

type Config struct {
	Addr            string        `env:"ADDR" envDefault:":8080"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
	ReadTimeout     time.Duration `env:"READ_TIMEOUT" envDefault:"5s"`
	WriteTimeout    time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
	IdleTimeout     time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
}

type HTTPServer struct {
	cfg        Config
	log        *logger.Logger
	mux        *http.ServeMux
	middleware []middleware.Middleware
}

func NewHTTPServer(
	cfg Config,
	log *logger.Logger,
	mw ...middleware.Middleware,
) *HTTPServer {
	return &HTTPServer{
		cfg:        cfg,
		log:        log,
		mux:        http.NewServeMux(),
		middleware: mw,
	}
}

// HandleFunc registers a route.
func (s *HTTPServer) HandleFunc(pattern string, h http.HandlerFunc) {
	s.mux.HandleFunc(pattern, h)
}

type Route struct {
	Pattern    string
	Handler    http.HandlerFunc
	Middleware []middleware.Middleware
}

// RegisterRoutes registers multiple routes.
func (s *HTTPServer) RegisterRoutes(routes ...Route) {
	for _, r := range routes {
		s.mux.Handle(r.Pattern, middleware.Chain(r.Handler, r.Middleware...))
	}
}

func (s *HTTPServer) Handle(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

// Run starts the server and blocks until ctx is cancelled.
func (s *HTTPServer) Run(ctx context.Context) error {
	srv := &http.Server{
		Addr:         s.cfg.Addr,
		Handler:      middleware.Chain(s.mux, s.middleware...),
		ReadTimeout:  s.cfg.ReadTimeout,
		WriteTimeout: s.cfg.WriteTimeout,
		IdleTimeout:  s.cfg.IdleTimeout,
	}

	ch := make(chan error, 1)
	go func() {
		defer close(ch)
		s.log.Info("start HTTP server", zap.String("addr", s.cfg.Addr))

		if err := srv.ListenAndServe(); errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("listen and serve HTTP: %w", err)
		}
	case <-ctx.Done():
		s.log.Info("shutdown HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(ctx, s.cfg.ShutdownTimeout)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			_ = srv.Close()
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
		s.log.Info("HTTP server stopped")
	}

	return nil
}
