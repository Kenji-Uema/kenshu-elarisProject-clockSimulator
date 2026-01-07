package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	clockEmuProto "github.com/Kenji-Uema/clockEmulator/internal/transport/grpc/pb/clockEmu"
	"github.com/testcontainers/testcontainers-go/modules/rabbitmq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestMain_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	containerCtx, containerCancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(containerCancel)

	rabbitContainer, err := rabbitmq.Run(containerCtx, "rabbitmq:3.13-alpine",
		rabbitmq.WithAdminUsername("test"),
		rabbitmq.WithAdminPassword("test"),
	)
	if err != nil {
		t.Fatalf("start rabbitmq container: %v", err)
	}
	t.Cleanup(func() { _ = rabbitContainer.Terminate(context.Background()) })

	grpcPort, err := findFreePort()
	if err != nil {
		t.Fatalf("find free port: %v", err)
	}

	amqpURL, err := rabbitContainer.AmqpURL(containerCtx)
	if err != nil {
		t.Fatalf("container amqp url: %v", err)
	}
	cacheDir := t.TempDir()

	cmd := exec.Command("go", "run", "./internal")
	cmd.Env = append(os.Environ(),
		"RABBITMQ_URL="+amqpURL,
		"GRPC_ADDRESS=127.0.0.1",
		fmt.Sprintf("GRPC_PORT=%d", grpcPort),
		"START_TIME=2025-01-01",
		"TIME_UNIT=1",
		"GOCACHE="+cacheDir,
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("start main: %v", err)
	}

	conn, err := waitForGrpcReady(grpcPort, 5*time.Second)
	if err != nil {
		_ = cmd.Process.Signal(syscall.SIGINT)
		_ = cmd.Wait()
		t.Fatalf("grpc ready: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	t.Cleanup(func() { _ = conn.Close() })

	client := clockEmuProto.NewClockServiceClient(conn)
	callCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	t.Cleanup(cancel)

	resp, err := client.Now(callCtx, &emptypb.Empty{})
	if err != nil {
		_ = cmd.Process.Signal(syscall.SIGINT)
		_ = cmd.Wait()
		t.Fatalf("Now: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
	}
	if resp.GetTime() == nil {
		t.Fatalf("Now response time is nil\nstdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}

	if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatalf("signal main: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("main exit: %v\nstdout:\n%s\nstderr:\n%s", err, stdout.String(), stderr.String())
		}
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatalf("timed out waiting for main to exit\nstdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}
}

func waitForGrpcReady(port int, timeout time.Duration) (*grpc.ClientConn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	target := fmt.Sprintf("passthrough:///127.0.0.1:%d", port)
	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial: %w", err)
	}

	conn.Connect()
	state := conn.GetState()
	for state != connectivity.Ready {
		if !conn.WaitForStateChange(ctx, state) {
			_ = conn.Close()
			return nil, fmt.Errorf("dial: %w (last state: %s)", ctx.Err(), state.String())
		}
		state = conn.GetState()
	}

	return conn, nil
}

func findFreePort() (int, error) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func(lis net.Listener) {
		err := lis.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(lis)

	addr, ok := lis.Addr().(*net.TCPAddr)
	if !ok {
		return 0, fmt.Errorf("unexpected addr type: %T", lis.Addr())
	}
	return addr.Port, nil
}
