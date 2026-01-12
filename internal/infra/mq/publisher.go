package mq

import (
	"context"
	"fmt"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/port"
	amqp "github.com/rabbitmq/amqp091-go"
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

	if err := p.exchange.Publish(ctx, p.channel, message); err != nil {
		return err
	}

	select {
	case conf := <-p.confirmation:
		if !conf.Ack {
			return fmt.Errorf("publish not acknowledged")
		}
		return nil
	case <-ctx.Done():
		_ = p.channel.Close()
		return ctx.Err()
	}
}

func (p *rabbitMqPublisher[T]) Close() error {
	return p.channel.Close()
}
