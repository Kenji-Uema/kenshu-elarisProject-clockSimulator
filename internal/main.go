package main

import (
	"context"
	"log"
	"net"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/app"
	"github.com/Kenji-Uema/clockEmulator/internal/config"
	"github.com/Kenji-Uema/clockEmulator/internal/infra/mq"
	"github.com/Kenji-Uema/clockEmulator/internal/port"
	transportGrpc "github.com/Kenji-Uema/clockEmulator/internal/transport/grpc"
	clockEmuProto "github.com/Kenji-Uema/clockEmulator/internal/transport/grpc/pb/clockEmu"

	"google.golang.org/grpc"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	clockEmuConfig := config.LoadConfig[config.ClockEmulatorConfig]()
	rabbitMqConfig := config.LoadConfig[config.RabbitMqConfig]()
	eventExchangeConfig := config.LoadConfig[config.DayChangeExchangeConfig]()

	rabbitMqClient := mq.NewRabbitMqConnection(rabbitMqConfig)
	rabbitMqPublisher := mq.NewRabbitMqPublisher(rabbitMqClient, eventExchangeConfig)

	emu := app.NewClockEmulator(clockEmuConfig)
	eventEmitter := app.NewEventEmitter(rabbitMqPublisher)

	var wg sync.WaitGroup
	startDayChangeRoutine(ctx, &wg, emu, eventEmitter)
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
	gracefulStopRabbitMq(rabbitMqClient, rabbitMqPublisher)
}

func startDayChangeRoutine(ctx context.Context, wg *sync.WaitGroup, emu *app.ClockEmulator, eventEmitter *app.EventEmitter) {
	dayChangeCh := make(chan time.Time)

	wg.Add(2)

	go func() {
		defer wg.Done()
		emu.DayChange(ctx, dayChangeCh)
		close(dayChangeCh)
	}()

	go func() {
		defer wg.Done()
		eventEmitter.DayChange(ctx, dayChangeCh)
	}()
}

func startGrpcServer(emu *app.ClockEmulator) (*grpc.Server, net.Listener) {
	grpcServer := grpc.NewServer()
	clockEmuProto.RegisterClockServiceServer(grpcServer, transportGrpc.NewServer(emu))

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		log.Println("gRPC listening on :50051")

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

func gracefulStopRabbitMq(rabbitMqClient *mq.RabbitMqConnection, eventPublisher port.MqPublisher) {
	if err := eventPublisher.Close(); err != nil {
		log.Printf("close publisher: %v", err)
	}
	if err := rabbitMqClient.Close(); err != nil {
		log.Printf("close rabbitmq connection: %v", err)
	}
}
