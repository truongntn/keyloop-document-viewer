package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/truongntn/keyloop-document-viewer/internal/client"
	"github.com/truongntn/keyloop-document-viewer/internal/config"
	"github.com/truongntn/keyloop-document-viewer/internal/handler"
	"github.com/truongntn/keyloop-document-viewer/internal/mocksys"
	"github.com/truongntn/keyloop-document-viewer/internal/repository"
	"github.com/truongntn/keyloop-document-viewer/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := config.Load()
	ctx := context.Background()

	repo, err := repository.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer repo.Close()

	var mockServers []*http.Server
	if cfg.StartEmbeddedMocks {
		salesMock := mocksys.New(mocksys.Sales)
		serviceMock := mocksys.New(mocksys.Service)
		mockServers = append(mockServers,
			startMockServer(logger, "sales-mock", cfg.SalesMockAddr, salesMock),
			startMockServer(logger, "service-mock", cfg.ServiceMockAddr, serviceMock),
		)
	}

	svc := &service.Service{
		Sales:   client.NewHTTPClient("sales", cfg.SalesBaseURL, cfg.UpstreamTimeout),
		Service: client.NewHTTPClient("service", cfg.ServiceBaseURL, cfg.UpstreamTimeout),
		Repo:    repo,
		Logger:  logger,
	}
	h := &handler.Handler{Service: svc}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if err := repo.Ping(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "degraded", "error": "database unavailable"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/api/v1/vehicles/", h.GetDocuments)

	api := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           withLogging(logger, mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("api server started", "addr", cfg.HTTPAddr)
		if err := api.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("api server stopped", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	logger.Info("shutting down")
	_ = api.Shutdown(shutdownCtx)
	for _, s := range mockServers {
		_ = s.Shutdown(shutdownCtx)
	}
}

func startMockServer(logger *slog.Logger, name, addr string, handler http.Handler) *http.Server {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		logger.Info("mock system started", "name", name, "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("mock system stopped", "name", name, "error", err)
		}
	}()
	return srv
}

func withLogging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
