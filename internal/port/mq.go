package port

import (
	"context"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	amqp "github.com/rabbitmq/amqp091-go"
)

type MqPublisher interface {
	Publish(ctx context.Context, message dto.RabbitMqMessage) error
	Close() error
}

type MqExchange interface {
	Declare(channel *amqp.Channel) error
	Publish(ctx context.Context, channel *amqp.Channel, message dto.RabbitMqMessage) error
}
