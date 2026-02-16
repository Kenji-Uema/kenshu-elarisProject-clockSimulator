package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"log/slog"

	"github.com/Kenji-Uema/clockEmulator/internal/app"
	"github.com/Kenji-Uema/clockEmulator/internal/config"
	"github.com/Kenji-Uema/clockEmulator/internal/infra/mq"
	"github.com/Kenji-Uema/clockEmulator/internal/tooling/log"
	"github.com/Kenji-Uema/clockEmulator/internal/tooling/telemetry"
	"github.com/Kenji-Uema/clockEmulator/internal/transport"
)

func exitOnError(ctx context.Context, errMsg string, err error) {
	if err != nil {
		slog.ErrorContext(ctx, errMsg, "error", err)
		os.Exit(1)
	}
}

func main() {
	startTime := time.Now()
	slog.SetDefault(log.NewLogger())
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	slog.InfoContext(ctx, "Clock Emulation Starting")

	appCfg, err := config.LoadConfig[config.AppConfig]()
	exitOnError(ctx, "app config load", err)
	clockEmulationCfg, err := config.LoadConfig[config.ClockEmulatorConfig]()
	exitOnError(ctx, "clock emulator config load", err)
	grpcCfg, err := config.LoadConfig[config.GrpcConfig]()
	exitOnError(ctx, "grpc config load", err)
	probeCfg, err := config.LoadConfig[config.ProbeConfig]()
	exitOnError(ctx, "probe config load", err)
	rabbitMqCfg, err := config.LoadConfig[config.RabbitMqConfig]()
	exitOnError(ctx, "rabbitmq config load", err)
	dayChangeExchangeCfg, err := config.LoadConfig[config.DayChangeExchangeConfig]()
	exitOnError(ctx, "day change exchange config load", err)
	telemetryCfg, err := config.LoadConfig[config.TelemetryConfig]()
	exitOnError(ctx, "telemetry config load", err)

	telemetryShutdown, err := telemetry.Init(ctx, telemetryCfg, appCfg)
	exitOnError(ctx, "telemetry init", err)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := telemetryShutdown(shutdownCtx); err != nil {
			slog.ErrorContext(shutdownCtx, "telemetry shutdown", "error", err)
		}
	}()

	rabbitMqClient, err := mq.NewRabbitMqConnection(rabbitMqCfg)
	exitOnError(ctx, "create rabbitmq connection", err)
	defer func() {
		if err := rabbitMqClient.Close(); err != nil {
			slog.ErrorContext(ctx, "close rabbitmq connection", "error", err)
		}
	}()

	emu, err := app.NewClockEmulator(clockEmulationCfg)
	exitOnError(ctx, "create clock emulator", err)

	grpcServer, lis, err := transport.StartGrpcServer(emu, grpcCfg)
	exitOnError(ctx, "start grpc server", err)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		transport.GracefulStopGrpcServer(shutdownCtx, grpcServer)
		_ = lis.Close()
	}()

	app.StartDayChangeRoutine(ctx, emu, rabbitMqClient, dayChangeExchangeCfg)

	probeServer := transport.StartHTTPServer(rabbitMqClient, probeCfg, grpcCfg, telemetryCfg)
	defer transport.ShutDownHTTPServer(probeServer)

	startupDuration := time.Since(startTime)
	slog.InfoContext(ctx, "Clock Emulation Started", "start_up_duration_ms", startupDuration.Milliseconds())
	telemetry.StartupHistogram.Record(ctx, startupDuration.Milliseconds())

	<-ctx.Done()
	stop()
}
