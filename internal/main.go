package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Kenji-Uema/clockSimulator/internal/app"
	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"github.com/Kenji-Uema/clockSimulator/internal/infra"
	"github.com/Kenji-Uema/clockSimulator/internal/infra/log"
	"github.com/Kenji-Uema/clockSimulator/internal/infra/telemetry"
	"github.com/Kenji-Uema/clockSimulator/internal/transport"
	"google.golang.org/grpc"
)

const shutdownTimeout = 5 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.ErrorContext(ctx, "clock simulator failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	startTime := time.Now()

	configs, err := config.LoadConfigs()
	if err != nil {
		return err
	}

	slog.SetDefault(log.NewLogger(configs.AppConfig.Log))
	slog.InfoContext(ctx, "Clock Emulation Starting")

	shutdownTelemetry, err := telemetry.Init(ctx, configs.AppConfig.Telemetry, configs.AppConfig)
	if err != nil {
		return err
	}

	rabbitmq, err := infra.InitRabbitmq(ctx, configs.RabbitMqConfig)
	if err != nil {
		return err
	}

	appRuntime, err := app.Init(configs.ClockEmulatorConfig, rabbitmq.TimeEventPublisher)
	if err != nil {
		return err
	}
	appRuntime.Start(ctx, rabbitmq.TimeEventPublisher)

	grpcServer, lis, err := transport.StartGrpcServer(appRuntime.ClockEmulator, configs.GrpcConfig)
	if err != nil {
		return err
	}

	httpServer := transport.StartHTTPServer(rabbitmq.RabbitMqClient, configs.ProbeConfig, configs.GrpcConfig, configs.AppConfig.Telemetry)

	startupDuration := time.Since(startTime)
	slog.InfoContext(ctx, "Clock Emulation Started", "start_up_duration_ms", startupDuration.Milliseconds())
	telemetry.StartupHistogram.Record(ctx, startupDuration.Milliseconds())

	<-ctx.Done()
	slog.InfoContext(ctx, "shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	shutdown(shutdownCtx, shutdownTelemetry, rabbitmq, grpcServer, lis, httpServer)

	return nil
}

func shutdown(ctx context.Context, shutdownTelemetry func(context.Context) error, rabbitmq *infra.Rabbitmq,
	grpcServer *grpc.Server, lis net.Listener, httpServer *http.Server) {

	if err := shutdownTelemetry(ctx); err != nil {
		slog.ErrorContext(ctx, "failed to shutdown telemetry", "error", err)
	}

	if err := rabbitmq.TimeEventPublisher.CloseChannel(); err != nil {
		slog.ErrorContext(ctx, "failed to close time event producer", "error", err)
	}

	if err := rabbitmq.RabbitMqClient.Close(); err != nil {
		slog.ErrorContext(ctx, "failed to close rabbitmq connection", "error", err)
	}

	transport.GracefulStopGrpcServer(ctx, grpcServer)

	if err := lis.Close(); err != nil {
		slog.ErrorContext(ctx, "failed to close grpc listener", "error", err)
	}

	transport.ShutDownHTTPServer(httpServer)
}
