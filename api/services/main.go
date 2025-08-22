package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jay/gobig/foundation/logger"
	"github.com/jay/gobig/foundation/web"
	"go.opentelemetry.io/otel/trace"
)

func main() {
	// Initialize logger
	log := logger.New(os.Stdout, logger.LevelInfo, "GOBIG", nil)

	// Setup signal handling for graceful shutdown
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Start the service
	if err := run(ctx, log); err != nil {
		log.Error(ctx, "startup", "ERROR", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *logger.Logger) error {
	// Create a tracer (no-op for now)
	tracer := trace.NewNoopTracerProvider().Tracer("gobig")

	// Create web app
	app := web.NewApp(log.Info, tracer)

	// Add basic health check routes
	app.HandlerFunc(http.MethodGet, "", "/v1/liveness", livenessHandler)
	app.HandlerFunc(http.MethodGet, "", "/v1/readiness", readinessHandler)

	// Start server
	server := &http.Server{
		Addr:    ":8080",
		Handler: app,
	}

	// Start server in a goroutine
	go func() {
		log.Info(ctx, "Starting server", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error(ctx, "Server error", "ERROR", err)
		}
	}()

	// Wait for interrupt signal
	<-ctx.Done()

	// Shutdown gracefully
	log.Info(ctx, "Shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown: %w", err)
	}

	log.Info(ctx, "Server stopped")
	return nil
}

func livenessHandler(ctx context.Context, r *http.Request) web.Encoder {
	return &response{Message: "OK"}
}

func readinessHandler(ctx context.Context, r *http.Request) web.Encoder {
	return &response{Message: "Ready"}
}

type response struct {
	Message string `json:"message"`
}

func (r *response) Encode() ([]byte, string, error) {
	return []byte(fmt.Sprintf(`{"message":"%s"}`, r.Message)), "application/json", nil
}