package mq

import (
	"context"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/config"
	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/port"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type DayChangeExchange struct {
	cfg config.DayChangeExchangeConfig
}

func NewDayChangeExchange(cfg config.DayChangeExchangeConfig) port.MqExchange[dto.DateChangeDto] {
	return &DayChangeExchange{cfg}
}

func (ex *DayChangeExchange) Declare(channel *amqp.Channel) error {
	return channel.ExchangeDeclare(ex.cfg.Name, ex.cfg.Kind, ex.cfg.Durable, ex.cfg.AutoDelete, ex.cfg.Internal, ex.cfg.NoWait, nil)
}

func (ex *DayChangeExchange) Publish(ctx context.Context, channel *amqp.Channel, message dto.DateChangeDto) error {
	headers := buildPropagationHeaders(ctx)

	return channel.PublishWithContext(ctx,
		ex.cfg.Name,
		message.GetKey(),
		false, false,
		amqp.Publishing{
			ContentType:  message.GetContentType(),
			Body:         message.GetBody(),
			DeliveryMode: amqp.Persistent,
			Headers:      headers,
			Timestamp:    time.Now(),
		},
	)
}

func buildPropagationHeaders(ctx context.Context) amqp.Table {
	headers := amqp.Table{}
	if sc := trace.SpanContextFromContext(ctx); sc.HasTraceID() {
		carrier := propagation.MapCarrier{}
		otel.GetTextMapPropagator().Inject(ctx, carrier)
		for k, v := range carrier {
			headers[k] = v
		}
	}

	return headers
}
