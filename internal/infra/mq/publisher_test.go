package mq

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	amqp "github.com/rabbitmq/amqp091-go"
)

type fakeExchange[T dto.RabbitMqMessage] struct {
	publishErr error
}

func (f fakeExchange[T]) Declare(_ *amqp.Channel) error {
	return nil
}

func (f fakeExchange[T]) Publish(_ context.Context, _ *amqp.Channel, _ T) error {
	return f.publishErr
}

func TestRabbitMqPublisherPublishAck(t *testing.T) {
	t.Parallel()

	confirmation := make(chan amqp.Confirmation, 1)
	confirmation <- amqp.Confirmation{Ack: true}

	publisher := &rabbitMqPublisher[dto.DateChangeDto]{
		exchange:     fakeExchange[dto.DateChangeDto]{},
		confirmation: confirmation,
	}

	msg := dto.NewDateChangeDto(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	if err := publisher.Publish(context.Background(), msg); err != nil {
		t.Fatalf("expected ack publish to succeed, got %v", err)
	}
}

func TestRabbitMqPublisherPublishNack(t *testing.T) {
	t.Parallel()

	confirmation := make(chan amqp.Confirmation, 1)
	confirmation <- amqp.Confirmation{Ack: false}

	publisher := &rabbitMqPublisher[dto.DateChangeDto]{
		exchange:     fakeExchange[dto.DateChangeDto]{},
		confirmation: confirmation,
	}

	msg := dto.NewDateChangeDto(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	if err := publisher.Publish(context.Background(), msg); err == nil {
		t.Fatal("expected nack publish to return error")
	}
}

func TestRabbitMqPublisherPublishError(t *testing.T) {
	t.Parallel()

	publishErr := errors.New("publish failed")
	publisher := &rabbitMqPublisher[dto.DateChangeDto]{
		exchange: fakeExchange[dto.DateChangeDto]{publishErr: publishErr},
	}

	msg := dto.NewDateChangeDto(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	if err := publisher.Publish(context.Background(), msg); !errors.Is(err, publishErr) {
		t.Fatalf("expected publish error, got %v", err)
	}
}
