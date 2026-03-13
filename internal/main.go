package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"log/slog"

	"github.com/Kenji-Uema/clockSimulator/internal/app"
	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"github.com/Kenji-Uema/clockSimulator/internal/infra/mq"
	"github.com/Kenji-Uema/clockSimulator/internal/tooling/log"
	"github.com/Kenji-Uema/clockSimulator/internal/tooling/telemetry"
	"github.com/Kenji-Uema/clockSimulator/internal/transport"
)

func exitOnError(ctx context.Context, errMsg string, err error) {
	if err != nil {
		slog.ErrorContext(ctx, errMsg, "error", err)
		os.Exit(1)
	}
}

func main() {
	startTime := time.Now()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	configs, err := config.LoadConfigs()
	exitOnError(ctx, "load configs", err)

	slog.SetDefault(log.NewLogger(configs.LogConfig))
	slog.InfoContext(ctx, "Clock Emulation Starting")

	telemetryShutdown, err := telemetry.Init(ctx, configs.TelemetryConfig, configs.AppConfig)
	exitOnError(ctx, "telemetry init", err)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := telemetryShutdown(shutdownCtx); err != nil {
			slog.ErrorContext(shutdownCtx, "telemetry shutdown", "error", err)
		}
	}()

	rabbitMqClient, err := mq.NewRabbitMqConnection(ctx, configs.RabbitMqConfig)
	exitOnError(ctx, "create rabbitmq connection", err)
	defer func() {
		if err := rabbitMqClient.Close(); err != nil {
			slog.ErrorContext(ctx, "close rabbitmq connection", "error", err)
		}
	}()

	emu, err := app.NewClockEmulator(configs.ClockEmulatorConfig)
	exitOnError(ctx, "create clock emulator", err)

	grpcServer, lis, err := transport.StartGrpcServer(emu, configs.GrpcConfig)
	exitOnError(ctx, "start grpc server", err)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		transport.GracefulStopGrpcServer(shutdownCtx, grpcServer)
		_ = lis.Close()
	}()

	app.StartDayChangeRoutine(ctx, emu, rabbitMqClient, configs.TimeEventExchangeConfig)

	probeServer := transport.StartHTTPServer(rabbitMqClient, configs.ProbeConfig, configs.GrpcConfig, configs.TelemetryConfig)
	defer transport.ShutDownHTTPServer(probeServer)

	startupDuration := time.Since(startTime)
	slog.InfoContext(ctx, "Clock Emulation Started", "start_up_duration_ms", startupDuration.Milliseconds())
	telemetry.StartupHistogram.Record(ctx, startupDuration.Milliseconds())

	<-ctx.Done()
	stop()
}
