package transport

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"github.com/Kenji-Uema/clockSimulator/internal/infra/mq"
	"github.com/Kenji-Uema/clockSimulator/internal/transport/http/probe"
)

func StartHTTPServer(rabbitMqClient *mq.RabbitMqConnection, probeCfg config.ProbeConfig, grpcCfg config.GrpcConfig, telemetryCfg config.TelemetryConfig) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", probe.HealthHandler(grpcCfg))
	mux.HandleFunc("/readyz", probe.ReadinessHandler(rabbitMqClient, telemetryCfg))

	server := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", probeCfg.Address, probeCfg.Port),
		Handler:           mux,
		ReadHeaderTimeout: time.Duration(probeCfg.ReadHeaderTimeoutInSeconds) * time.Second,
		ReadTimeout:       time.Duration(probeCfg.ReadTimeoutInSeconds) * time.Second,
		WriteTimeout:      time.Duration(probeCfg.WriteTimeoutInSeconds) * time.Second,
		IdleTimeout:       time.Duration(probeCfg.IdleTimeoutInSeconds) * time.Second,
	}

	go func() {
		slog.Info("http health listening", "address", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http serve", "error", err)
		}
	}()

	return server
}

func ShutDownHTTPServer(server *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.ErrorContext(ctx, "http shutdown", "error", err)
	}
}
