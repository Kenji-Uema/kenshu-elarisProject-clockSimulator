package mq

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/config"
	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/port"
	amqp "github.com/rabbitmq/amqp091-go"
)

type rabbitMqPublisher struct {
	channel       *amqp.Channel
	confirmations <-chan amqp.Confirmation
}

func NewRabbitMqPublisher(client *RabbitMqConnection, cfg config.DayChangeExchangeConfig) port.MqPublisher {
	channel, err := client.conn.Channel()
	if err != nil {
		_ = client.conn.Close()
		log.Fatal("create channel:", err)
	}

	if err := channel.Confirm(false); err != nil {
		_ = channel.Close()
		log.Fatalf("enable confirm mode: %v", err)
	}

	if err = channel.ExchangeDeclare(cfg.Name, cfg.Kind, cfg.Durable, cfg.AutoDelete, cfg.Internal, cfg.NoWait, nil); err != nil {
		_ = channel.Close()
		log.Fatalf("declare exchange: %v", err)
	}

	confirmations := channel.NotifyPublish(make(chan amqp.Confirmation, 1))

	return &rabbitMqPublisher{channel: channel, confirmations: confirmations}
}

func (p *rabbitMqPublisher) Publish(ctx context.Context, message dto.RabbitMqMessage) error {
	err := p.channel.PublishWithContext(ctx,
		message.GetExchange(),
		message.GetKey(),
		false, false,
		amqp.Publishing{
			ContentType:  message.GetContentType(),
			Body:         message.GetBody(),
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
		},
	)
	if err != nil {
		return err
	}

	select {
	case conf := <-p.confirmations:
		if !conf.Ack {
			return fmt.Errorf("publish not acknowledged")
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *rabbitMqPublisher) Close() error {
	return p.channel.Close()
}
