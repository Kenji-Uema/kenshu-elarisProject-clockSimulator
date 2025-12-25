package main

import (
	"context"
	"log"
	"net"
	"time"

	clockEmuProto "github.com/Kenji-Uema/clockEmulator/internal/proto"
	"google.golang.org/grpc"
)

func main() {
	emu, err := NewClockEmulator(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), 5)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	clockEmuProto.RegisterClockServiceServer(grpcServer, NewServer(emu))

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

	<-context.Background().Done()
}
