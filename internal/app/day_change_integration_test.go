package app

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/infra/mq"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestDayChange_PublishesToRabbitMQ(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	containerCtx, containerCancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(containerCancel)

	req := testcontainers.ContainerRequest{
		Image:        "rabbitmq:3.13-alpine",
		ExposedPorts: []string{"5672/tcp"},
		Env: map[string]string{
			"RABBITMQ_DEFAULT_USER": "test",
			"RABBITMQ_DEFAULT_PASS": "test",
		},
		WaitingFor: wait.ForListeningPort("5672/tcp").WithStartupTimeout(90 * time.Second),
	}

	rabbitContainer, err := testcontainers.GenericContainer(containerCtx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("start rabbitmq container: %v", err)
	}
	t.Cleanup(func() { _ = rabbitContainer.Terminate(context.Background()) })

	host, err := rabbitContainer.Host(containerCtx)
	if err != nil {
		t.Fatalf("container host: %v", err)
	}
	port, err := rabbitContainer.MappedPort(containerCtx, "5672/tcp")
	if err != nil {
		t.Fatalf("container port: %v", err)
	}

	amqpURL := fmt.Sprintf("amqp://test:test@%s:%s", host, port.Port())
	exchangeName := "ex.dayChange"

	t.Setenv("RABBITMQ_URL", amqpURL)
	t.Setenv("START_TIME", "2025-01-01")
	t.Setenv("TIME_UNIT", "1")
	t.Setenv("DAY_CHANGE_EXCHANGE_NAME", exchangeName)

	rabbitConn := mq.NewRabbitMqConnection()
	t.Cleanup(func() { _ = rabbitConn.Close() })

	publisher, err := mq.NewRabbitMqPublisher(rabbitConn, mq.NewDayChangeExchange())
	if err != nil {
		t.Fatalf("publisher: %v", err)
	}
	t.Cleanup(func() { _ = publisher.Close() })

	consumerConn := mq.NewRabbitMqConnection()
	t.Cleanup(func() { _ = consumerConn.Close() })

	consumerCh, err := consumerConn.Channel()
	if err != nil {
		t.Fatalf("consumer channel: %v", err)
	}
	t.Cleanup(func() { _ = consumerCh.Close() })

	queue, err := consumerCh.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		t.Fatalf("queue declare: %v", err)
	}
	if err := consumerCh.QueueBind(queue.Name, "", exchangeName, false, nil); err != nil {
		t.Fatalf("queue bind: %v", err)
	}

	deliveries, err := consumerCh.Consume(queue.Name, "", true, true, false, false, nil)
	if err != nil {
		t.Fatalf("queue consume: %v", err)
	}

	emu := NewClockEmulator()
	emu.startReal = time.Now().Add(-59 * time.Second)

	dayChangeCh := make(chan time.Time)
	routineCtx, routineCancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(routineCancel)

	go func() {
		emu.DayChange(routineCtx, dayChangeCh)
		close(dayChangeCh)
	}()

	eventEmitter := NewEventEmitter(publisher)
	go eventEmitter.DayChange(routineCtx, dayChangeCh)

	select {
	case msg := <-deliveries:
		var body dto.DateChangeBody
		if err := json.Unmarshal(msg.Body, &body); err != nil {
			t.Fatalf("unmarshal message: %v", err)
		}
		if body.NewDate != "2025-01-02" {
			t.Fatalf("unexpected new_date: got %s, want %s", body.NewDate, "2025-01-02")
		}
	case <-routineCtx.Done():
		t.Fatalf("timed out waiting for message: %v", routineCtx.Err())
	}
}
