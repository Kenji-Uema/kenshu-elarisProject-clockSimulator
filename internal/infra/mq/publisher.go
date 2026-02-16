package mq

import (
	"context"
	"fmt"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/port"
	"github.com/Kenji-Uema/clockEmulator/internal/tooling/telemetry"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type rabbitMqPublisher[T dto.RabbitMqMessage] struct {
	channel      *amqp.Channel
	exchange     port.MqExchange[T]
	confirmation <-chan amqp.Confirmation
}

func NewRabbitMqPublisher[T dto.RabbitMqMessage](client *RabbitMqConnection, ex port.MqExchange[T]) (port.MqPublisher[T], error) {
	channel, err := client.conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("create channel: %w", err)
	}

	if err := channel.Confirm(false); err != nil {
		_ = channel.Close()
		return nil, fmt.Errorf("enable confirm mode: %w", err)
	}

	if err = ex.Declare(channel); err != nil {
		_ = channel.Close()
		return nil, fmt.Errorf("declare exchange: %w", err)
	}

	confirmation := channel.NotifyPublish(make(chan amqp.Confirmation, 1))

	publisher := &rabbitMqPublisher[T]{
		channel:      channel,
		exchange:     ex,
		confirmation: confirmation,
	}

	return publisher, nil
}

func (p *rabbitMqPublisher[T]) Publish(ctx context.Context, message T) error {
	start := time.Now()

	if err := p.exchange.Publish(ctx, p.channel, message); err != nil {
		recordMqMetrics(ctx, p.exchange, "error", time.Since(start))
		return err
	}

	select {
	case conf := <-p.confirmation:
		if !conf.Ack {
			err := fmt.Errorf("publish not acknowledged")
			recordMqMetrics(ctx, p.exchange, "nack", time.Since(start))
			return err
		}
		recordMqMetrics(ctx, p.exchange, "ok", time.Since(start))
		return nil
	case <-ctx.Done():
		_ = p.channel.Close()
		recordMqMetrics(ctx, p.exchange, "canceled", time.Since(start))
		return ctx.Err()
	}
}

func (p *rabbitMqPublisher[T]) Close() error {
	return p.channel.Close()
}

func recordMqMetrics[T dto.RabbitMqMessage](ctx context.Context, exchange port.MqExchange[T], status string, duration time.Duration) {
	if telemetry.MqPublishCounter == nil || telemetry.MqPublishDurationHist == nil {
		return
	}

	attrs := []attribute.KeyValue{
		attribute.String("exchange", fmt.Sprintf("%T", exchange)),
		attribute.String("status", status),
	}
	telemetry.MqPublishCounter.Add(ctx, 1, metric.WithAttributes(attrs...))
	telemetry.MqPublishDurationHist.Record(ctx, float64(duration.Milliseconds()), metric.WithAttributes(attrs...))
}
