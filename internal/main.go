package main

import (
	"context"
	"log"
	"net"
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
	clockEmuConfig := config.LoadConfig[config.ClockEmulatorConfig]()
	rabbitMqConfig := config.LoadConfig[config.RabbitMqConfig]()
	eventExchangeConfig := config.LoadConfig[config.DayChangeExchangeConfig]()

	emu := app.NewClockEmulator(clockEmuConfig)
	rabbitMqClient := mq.NewRabbitMqConnection(rabbitMqConfig)
	eventPublisher := mq.NewRabbitMqPublisher(rabbitMqClient, eventExchangeConfig)
	defer func() {
		if err := eventPublisher.Close(); err != nil {
			log.Printf("close publisher: %v", err)
		}
		if err := rabbitMqClient.Close(); err != nil {
			log.Printf("close rabbitmq connection: %v", err)
		}
	}()

	dayChangeCh := make(chan time.Time)
	go emu.DayChange(context.Background(), dayChangeCh)
	go func() {
		for newDate := range dayChangeCh {
			mqMessage := dto.NewDateChangeDto(newDate, eventExchangeConfig.Name)
			if err := eventPublisher.Publish(context.Background(), mqMessage); err != nil {
				log.Printf("publish day change: %v", err)
			}
		}
	}()

	startGrpcServer(emu)

	<-context.Background().Done()
}

func startGrpcServer(emu *app.ClockEmulator) {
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
}
