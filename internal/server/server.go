package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/avito-internships/test-backend-1-ocenb/internal/api"
	"github.com/avito-internships/test-backend-1-ocenb/internal/config"
	"github.com/avito-internships/test-backend-1-ocenb/internal/logger/logattr"
	"github.com/avito-internships/test-backend-1-ocenb/internal/middlewares"
	"github.com/avito-internships/test-backend-1-ocenb/openapi"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

type Server struct {
	log        *slog.Logger
	cfg        config.ServerConfig
	httpServer *http.Server
	handler    http.Handler
}

func New(apiHandler api.Handler, secHandler api.SecurityHandler,
	log *slog.Logger, cfg config.ServerConfig) (*Server, error) {
	server, err := api.NewServer(apiHandler, secHandler)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /_info", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"status":"ok"}`)); err != nil {
			log.Error("failed to write _info response", logattr.Err(err))
		}
	})

	mux.HandleFunc("GET /api.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-yaml")
		if _, err := w.Write(openapi.Spec); err != nil {
			log.Error("failed to write openapi spec", logattr.Err(err))
		}
	})
	mux.HandleFunc("GET /docs/{path...}", func(w http.ResponseWriter, r *http.Request) {
		httpSwagger.Handler(
			httpSwagger.URL("/api.yaml"),
		).ServeHTTP(w, r)
	})
	mux.Handle("/", server)

	var h http.Handler = mux
	h = middlewares.LoggingMiddleware(log, h)
	h = middleware.RequestID(h)
	h = middleware.RealIP(h)
	h = middleware.Recoverer(h)

	return &Server{log: log, cfg: cfg, handler: h}, nil
}

func (s *Server) Start() error {
	s.log.Info("starting HTTP server", slog.String("port", s.cfg.Port))

	s.httpServer = &http.Server{
		Addr:              ":" + s.cfg.Port,
		Handler:           s.handler,
		ReadTimeout:       s.cfg.ReadTimeout,
		WriteTimeout:      s.cfg.WriteTimeout,
		IdleTimeout:       s.cfg.IdleTimeout,
		ReadHeaderTimeout: s.cfg.ReadHeaderTimeout,
	}

	if err := s.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (s *Server) Stop(ctx context.Context) error {
	s.log.Info("stopping HTTP server")

	return s.httpServer.Shutdown(ctx)
}
