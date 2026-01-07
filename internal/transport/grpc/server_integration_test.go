package transportGrpc

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/app"
	clockEmuProto "github.com/Kenji-Uema/clockEmulator/internal/transport/grpc/pb/clockEmu"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestClockServiceNow_Integration(t *testing.T) {
	service := setupService(t)
	client := setupClient(t)

	t.Run("Get emulated time", func(t *testing.T) {
		before := service.Now()
		callCtx, callCancel := context.WithTimeout(context.Background(), 2*time.Second)
		t.Cleanup(callCancel)

		resp, err := client.Now(callCtx, &emptypb.Empty{})
		after := service.Now()

		if err != nil {
			t.Fatalf("Now: %v", err)
		}
		if resp.GetTime() == nil {
			t.Fatal("Now response time is nil")
		}

		got := resp.GetTime().AsTime()
		if got.Before(before) || got.After(after) {
			t.Fatalf("Now response time out of bounds: got %v, expected between %v and %v", got, before, after)
		}
	})
}

func setupService(t *testing.T) *app.ClockEmulator {
	t.Setenv("START_TIME", "2025-01-01")
	t.Setenv("TIME_UNIT", "1")

	server := grpc.NewServer()
	service := app.NewClockEmulator()
	clockEmuProto.RegisterClockServiceServer(server, NewServer(service))

	return service
}

func setupClient(t *testing.T) clockEmuProto.ClockServiceClient {
	const bufSize = 1024 * 1024

	listener := bufconn.Listen(bufSize)
	t.Cleanup(func() { _ = listener.Close() })

	dialCtx, dialCancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(dialCancel)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	conn.Connect()
	state := conn.GetState()
	for state != connectivity.Ready {
		if !conn.WaitForStateChange(dialCtx, state) {
			t.Fatalf("dial: %v (last state: %s)", dialCtx.Err(), state.String())
		}
		state = conn.GetState()
	}

	return clockEmuProto.NewClockServiceClient(conn)
}
