package mq

import (
	"context"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/config"
	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/port"
	amqp "github.com/rabbitmq/amqp091-go"
)

type DayChangeExchange struct {
	cfg config.DayChangeExchangeConfig
}

func NewDayChangeExchange() port.MqExchange[dto.DateChangeDto] {
	return &DayChangeExchange{config.LoadConfig[config.DayChangeExchangeConfig]()}
}

func (ex *DayChangeExchange) Declare(channel *amqp.Channel) error {
	return channel.ExchangeDeclare(ex.cfg.Name, ex.cfg.Kind, ex.cfg.Durable, ex.cfg.AutoDelete, ex.cfg.Internal, ex.cfg.NoWait, nil)
}

func (ex *DayChangeExchange) Publish(ctx context.Context, channel *amqp.Channel, message dto.DateChangeDto) error {
	return channel.PublishWithContext(ctx,
		ex.cfg.Name,
		message.GetKey(),
		false, false,
		amqp.Publishing{
			ContentType:  message.GetContentType(),
			Body:         message.GetBody(),
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
		},
	)
}
