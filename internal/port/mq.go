package port

import (
	"context"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	amqp "github.com/rabbitmq/amqp091-go"
)

type MqPublisher[T dto.RabbitMqMessage] interface {
	Publish(ctx context.Context, message T) error
	Close() error
}

type MqExchange[T dto.RabbitMqMessage] interface {
	Declare(channel *amqp.Channel) error
	Publish(ctx context.Context, channel *amqp.Channel, message T) error
}
