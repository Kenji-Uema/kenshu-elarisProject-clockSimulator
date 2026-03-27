package infra

import (
	"context"

	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"github.com/Kenji-Uema/clockSimulator/internal/infra/mq"
	"github.com/Kenji-Uema/clockSimulator/internal/port"
)

type Rabbitmq struct {
	RabbitMqClient     *mq.RabbitMqConnection
	TimeEventPublisher port.MqProducer
}

func InitRabbitmq(ctx context.Context, cfg config.RabbitMqConfig) (*Rabbitmq, error) {
	rabbitMqClient, err := mq.NewRabbitMqConnection(ctx, cfg.Conn)
	if err != nil {
		return nil, err
	}

	timeEventPublisher, err := mq.NewRabbitmqProducer(rabbitMqClient, config.PublishConfig{})
	if err != nil {
		_ = rabbitMqClient.Close()
		return nil, err
	}
	if err := timeEventPublisher.DeclareExchange(cfg.Exchanges.TimeEvent); err != nil {
		_ = timeEventPublisher.CloseChannel()
		_ = rabbitMqClient.Close()
		return nil, err
	}

	return &Rabbitmq{
		RabbitMqClient:     rabbitMqClient,
		TimeEventPublisher: timeEventPublisher,
	}, nil
}
