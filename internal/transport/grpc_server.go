package transport

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/Kenji-Uema/clockSimulator/internal/app"
	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"github.com/Kenji-Uema/clockSimulator/internal/transport/grpc/clock"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

func StartGrpcServer(emu *app.ClockEmulator, cfg config.GrpcConfig) (*grpc.Server, net.Listener, error) {
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	clock.RegisterClockServiceServer(grpcServer, clock.NewClockService(emu))

	lis, err := net.Listen(cfg.Network, fmt.Sprintf("%s:%d", cfg.Address, cfg.Port))
	if err != nil {
		slog.Error("create listener", "error", err)
		return nil, nil, err
	}

	go func() {
		slog.Info("gRPC listening", "port", cfg.Port)

		if serveErr := grpcServer.Serve(lis); serveErr != nil {
			slog.Error("serve gRPC", "error", serveErr)
		}
	}()

	return grpcServer, lis, nil
}

func GracefulStopGrpcServer(ctx context.Context, server *grpc.Server) {
	stopped := make(chan struct{})
	go func() {
		server.GracefulStop()
		close(stopped)
	}()

	select {
	case <-ctx.Done():
		server.Stop()
	case <-stopped:
	}
}
