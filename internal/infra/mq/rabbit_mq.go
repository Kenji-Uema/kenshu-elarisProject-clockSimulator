package mq

import (
	"fmt"

	"github.com/Kenji-Uema/clockEmulator/internal/config"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMqConnection struct {
	conn *amqp.Connection
}

func NewRabbitMqConnection() (*RabbitMqConnection, error) {
	cfg := config.LoadConfig[config.RabbitMqConfig]()

	conn, err := amqp.Dial(cfg.Url)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}

	return &RabbitMqConnection{conn: conn}, nil
}

func (c *RabbitMqConnection) IsConnectionOpen() bool {
	return !c.conn.IsClosed()
}

func (c *RabbitMqConnection) Close() error {
	return c.conn.Close()
}

func (c *RabbitMqConnection) Channel() (*amqp.Channel, error) {
	return c.conn.Channel()
}
