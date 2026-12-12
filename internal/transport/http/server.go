package transport_http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Server struct {
	mux        *http.ServeMux
	log        *slog.Logger
	middleware []Middleware
	cfg        Config
}

type route struct {
	Method  string
	Path    string
	Handler http.HandlerFunc
}

func NewServer(
	cfg Config,
	log *slog.Logger,
	middleware ...Middleware,
) *Server {
	return &Server{
		mux:        http.NewServeMux(),
		cfg:        cfg,
		log:        log,
		middleware: middleware,
	}
}

func (s *Server) Run(ctx context.Context) error {
	mux := ChainMiddleware(s.mux, s.middleware...)
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", s.cfg.Port),
		Handler: mux,
	}

	ch := make(chan error, 1)
	go func() {
		defer close(ch)
		s.log.Info("Start HTTP server", slog.Int("port", s.cfg.Port))
		err := server.ListenAndServe()

		if !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()
	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("listen and server HTTP: %w", err)
		}
	case <-ctx.Done():
		s.log.Info("shutdown HTTP server...")
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			s.cfg.ShutdownTimeout,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()

			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
		s.log.Info("HTTP server stopped!")
	}
	return nil
}

func (s *Server) MustRun(ctx context.Context) {
	if err := s.Run(ctx); err != nil {
		panic(err)
	}
}

func (s *Server) RegisterRoutes(routes ...route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)

		s.mux.Handle(pattern, route.Handler)
	}

	s.mux.Handle("GET /metrics", promhttp.Handler())
}
