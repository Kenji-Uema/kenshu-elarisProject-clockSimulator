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

func exitOnError(errMsg string, err error) {
	if err != nil {
		slog.Error(errMsg, "error", err)
		os.Exit(1)
	}
}

func main() {
	startTime := time.Now()
	slog.SetDefault(log.NewLogger())
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	slog.Info("Clock Emulation Starting")

	appCfg, err := config.LoadConfig[config.AppConfig]()
	exitOnError("app config load", err)
	clockEmulationCfg, err := config.LoadConfig[config.ClockEmulatorConfig]()
	exitOnError("clock emulator config load", err)
	grpcCfg, err := config.LoadConfig[config.GrpcConfig]()
	exitOnError("grpc config load", err)
	probeCfg, err := config.LoadConfig[config.ProbeConfig]()
	exitOnError("probe config load", err)
	rabbitMqCfg, err := config.LoadConfig[config.RabbitMqConfig]()
	exitOnError("rabbitmq config load", err)
	dayChangeExchangeCfg, err := config.LoadConfig[config.DayChangeExchangeConfig]()
	exitOnError("day change exchange config load", err)
	telemetryCfg, err := config.LoadConfig[config.TelemetryConfig]()
	exitOnError("telemetry config load", err)

	telemetryShutdown, err := telemetry.Init(ctx, telemetryCfg, appCfg)
	exitOnError("telemetry init", err)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := telemetryShutdown(shutdownCtx); err != nil {
			slog.Error("telemetry shutdown", "error", err)
		}
	}()

	rabbitMqClient, err := mq.NewRabbitMqConnection(rabbitMqCfg)
	exitOnError("create rabbitmq connection", err)
	defer func() {
		if err := rabbitMqClient.Close(); err != nil {
			slog.Error("close rabbitmq connection", "error", err)
		}
	}()

	emu, err := app.NewClockEmulator(clockEmulationCfg)
	exitOnError("create clock emulator", err)

	grpcServer, lis, err := transport.StartGrpcServer(emu, grpcCfg)
	exitOnError("start grpc server", err)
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
	slog.Info("Clock Emulation Started", "start_up_duration_ms", startupDuration.Milliseconds())
	telemetry.StartupHistogram.Record(ctx, startupDuration.Milliseconds())

	<-ctx.Done()
	stop()
}
