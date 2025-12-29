package mq

import (
	"log"

	"github.com/Kenji-Uema/clockEmulator/internal/config"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMqConnection struct {
	conn *amqp.Connection
}

func NewRabbitMqConnection(cfg config.RabbitMqConfig) *RabbitMqConnection {
	conn, err := amqp.Dial(cfg.Url)
	if err != nil {
		log.Fatalf("dial rabbitmq: %v", err)
	}

	return &RabbitMqConnection{conn: conn}
}

func (c *RabbitMqConnection) Close() error {
	return c.conn.Close()
}
