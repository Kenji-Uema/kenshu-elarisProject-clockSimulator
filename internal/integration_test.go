package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/Kenji-Uema/clockSimulator/internal/domain/dto"
	clockProto "github.com/Kenji-Uema/clockSimulator/internal/transport/grpc/clock"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/testcontainers/testcontainers-go/modules/rabbitmq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestMain_Integration(t *testing.T) {
	cleanup, err := prepareTestcontainersTempDir()
	if err != nil {
		t.Fatalf("prepare temp dir: %v", err)
	}
	t.Cleanup(cleanup)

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

	amqpURL, err := rabbitContainer.AmqpURL(containerCtx)
	if err != nil {
		t.Fatalf("container amqp url: %v", err)
	}
	amqpConn, amqpChannel, queueName := setupDayChangeConsumer(t, amqpURL)
	t.Cleanup(func() {
		_ = amqpChannel.Close()
		_ = amqpConn.Close()
	})
	grpcPort, done := startMain(t, amqpURL)

	conn, err := waitForGrpcReady(grpcPort, 30*time.Second)
	if err != nil {
		_ = stopMain()
		t.Fatalf("grpc ready: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	client := clockProto.NewClockServiceClient(conn)
	callCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	t.Cleanup(cancel)

	resp, err := client.Now(callCtx, &emptypb.Empty{})
	if err != nil {
		_ = stopMain()
		t.Fatalf("Now: %v", err)
	}
	if resp.GetTime() == nil {
		t.Fatalf("Now response time is nil")
	}

	if err := waitForDayChange(amqpChannel, queueName, "2025-01-02"); err != nil {
		_ = stopMain()
		t.Fatalf("day change event: %v", err)
	}

	if err := stopMain(); err != nil {
		t.Fatalf("main exit: %v", err)
	}
	<-done
}

func waitForGrpcReady(port int, timeout time.Duration) (*grpc.ClientConn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	target := fmt.Sprintf("passthrough:///localhost:%d", port)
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

func setupDayChangeConsumer(t *testing.T, amqpURL string) (*amqp.Connection, *amqp.Channel, string) {
	t.Helper()

	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		t.Fatalf("dial rabbitmq: %v", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		t.Fatalf("channel: %v", err)
	}

	if err := ch.ExchangeDeclare("ex.time.event", "fanout", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		t.Fatalf("declare exchange: %v", err)
	}

	queue, err := ch.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		t.Fatalf("declare queue: %v", err)
	}

	if err := ch.QueueBind(queue.Name, "", "ex.time.event", false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		t.Fatalf("bind queue: %v", err)
	}

	return conn, ch, queue.Name
}

func waitForDayChange(ch *amqp.Channel, queueName string, expectedDate string) error {
	msgs, err := ch.Consume(queueName, "", true, true, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	msg := <-msgs
	if len(msg.Body) == 0 {
		return fmt.Errorf("empty message body")
	}
	var payload dto.TimeEvent
	if err := proto.Unmarshal(msg.Body, &payload); err != nil {
		return fmt.Errorf("unmarshal message: %w", err)
	}
	if payload.GetTime() == nil {
		return fmt.Errorf("message time is nil")
	}
	if payload.GetTime().AsTime().UTC().Format("2006-01-02") != expectedDate {
		return fmt.Errorf("unexpected day: %s", payload.GetTime().AsTime().UTC().Format("2006-01-02"))
	}
	return nil

}

func startMain(t *testing.T, amqpURL string) (int, <-chan struct{}) {
	t.Helper()

	const port = 8080
	uri, err := amqp.ParseURI(amqpURL)
	if err != nil {
		t.Fatalf("parse amqp uri: %v", err)
	}

	t.Setenv("RABBITMQ_USERNAME", uri.Username)
	t.Setenv("RABBITMQ_PASSWORD", uri.Password)
	t.Setenv("RABBITMQ_HOST", uri.Host)
	t.Setenv("RABBITMQ_PORT", strconv.Itoa(uri.Port))
	t.Setenv("RABBITMQ_VHOST", uri.Vhost)
	t.Setenv("GRPC_NETWORK", "tcp")
	t.Setenv("GRPC_ADDRESS", "localhost")
	t.Setenv("GRPC_PORT", strconv.Itoa(port))
	t.Setenv("PROBE_HTTP_ADDRESS", "127.0.0.1")
	t.Setenv("PROBE_HTTP_PORT", "18080")
	t.Setenv("START_TIME", "2025-01-01T23:59:00Z")
	t.Setenv("TIME_UNIT", "1")
	t.Setenv("SERVICE_NAME", "clock-emulator")
	t.Setenv("VERSION", "integration-test")
	t.Setenv("TIME_EVENT_EXCHANGE_NAME", "ex.time.event")
	t.Setenv("TIME_EVENT_EXCHANGE_KIND", "fanout")
	t.Setenv("TIME_EVENT_EXCHANGE_DURABLE", "true")
	t.Setenv("TIME_EVENT_EXCHANGE_AUTO_DELETE", "false")
	t.Setenv("TIME_EVENT_EXCHANGE_INTERNAL", "false")
	t.Setenv("TIME_EVENT_EXCHANGE_NO_WAIT", "false")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "127.0.0.1")
	t.Setenv("OTEL_EXPORTER_OTLP_GRPC_PORT", "4317")
	t.Setenv("OTEL_EXPORTER_OTLP_HEALTH_PORT", "13133")
	t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "true")

	done := make(chan struct{})
	go func() {
		main()
		close(done)
	}()

	return port, done
}

func stopMain() error {
	proc, err := os.FindProcess(os.Getpid())
	if err != nil {
		return fmt.Errorf("find process: %w", err)
	}
	if err := proc.Signal(os.Interrupt); err != nil {
		return fmt.Errorf("signal main: %w", err)
	}
	return nil
}

func prepareTestcontainersTempDir() (func(), error) {
	tempDir, err := os.MkdirTemp("", "testcontainers-tmp-")
	if err != nil {
		return nil, err
	}

	originals := make(map[string]*string, 3)
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		if value, ok := os.LookupEnv(key); ok {
			v := value
			originals[key] = &v
		}
		if err := os.Setenv(key, tempDir); err != nil {
			_ = os.RemoveAll(tempDir)
			return nil, err
		}
	}

	return func() {
		for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
			if value, ok := originals[key]; ok {
				_ = os.Setenv(key, *value)
				continue
			}
			_ = os.Unsetenv(key)
		}
		_ = os.RemoveAll(tempDir)
	}, nil
}
