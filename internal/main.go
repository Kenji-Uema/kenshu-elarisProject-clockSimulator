package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/app"
	"github.com/Kenji-Uema/clockEmulator/internal/config"
	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/infra/mq"
	transportGrpc "github.com/Kenji-Uema/clockEmulator/internal/transport/grpc"
	clockEmuProto "github.com/Kenji-Uema/clockEmulator/internal/transport/grpc/pb/clockEmu"

	"google.golang.org/grpc"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	rabbitMqClient, err := mq.NewRabbitMqConnection()
	if err != nil {
		log.Fatal(err)
	}

	emu, err := app.NewClockEmulator()
	if err != nil {
		log.Fatal(err)
	}

	var wg sync.WaitGroup
	startDayChangeRoutine(ctx, &wg, emu, rabbitMqClient)
	defer wg.Wait()

	grpcServer, lis := startGrpcServer(emu)
	defer func() {
		_ = lis.Close()
	}()

	<-ctx.Done()
	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	gracefulStopGrpcServer(shutdownCtx, grpcServer)
	gracefulStopRabbitMq(rabbitMqClient)
}

func startDayChangeRoutine(ctx context.Context, wg *sync.WaitGroup, emu *app.ClockEmulator, rabbitMqClient *mq.RabbitMqConnection) {
	dayChangeCh := make(chan time.Time)

	wg.Add(2)

	go func() {
		defer wg.Done()
		emu.DayChange(ctx, dayChangeCh)
		close(dayChangeCh)
	}()

	go func() {
		defer wg.Done()

		publisher, err := mq.NewRabbitMqPublisher[dto.DateChangeDto](rabbitMqClient, mq.NewDayChangeExchange())
		eventEmitter := app.NewDayChangeEventEmitter(publisher)

		if err != nil {
			log.Printf("create publisher error: %v", err)
			return
		}
		defer func() {
			if err := publisher.Close(); err != nil {
				log.Printf("close publisher error: %v", err)
			}
		}()

		eventEmitter.Emit(ctx, dayChangeCh)
	}()
}

func startGrpcServer(emu *app.ClockEmulator) (*grpc.Server, net.Listener) {
	cfg := config.LoadConfig[config.GrpcConfig]()

	grpcServer := grpc.NewServer()
	clockEmuProto.RegisterClockServiceServer(grpcServer, transportGrpc.NewServer(emu))

	lis, err := net.Listen(cfg.Network, fmt.Sprintf("%s:%d", cfg.Address, cfg.Port))
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		log.Println("gRPC listening on:", cfg.Port)

		if serveErr := grpcServer.Serve(lis); serveErr != nil {
			log.Fatal(serveErr)
		}
	}()

	return grpcServer, lis
}

func gracefulStopGrpcServer(ctx context.Context, server *grpc.Server) {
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

func gracefulStopRabbitMq(rabbitMqClient *mq.RabbitMqConnection) {
	if err := rabbitMqClient.Close(); err != nil {
		log.Printf("close rabbitmq connection: %v", err)
	}
}
