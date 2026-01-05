package mq

import (
	"context"
	"fmt"
	"sync"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/port"
	amqp "github.com/rabbitmq/amqp091-go"
)

type rabbitMqPublisher struct {
	channel       *amqp.Channel
	exchange      port.MqExchange
	confirmations <-chan amqp.Confirmation
	pending       map[uint64]chan amqp.Confirmation
	mu            sync.Mutex
}

func NewRabbitMqPublisher(client *RabbitMqConnection, ex port.MqExchange) (port.MqPublisher, error) {
	channel, err := client.conn.Channel()
	if err != nil {
		_ = client.conn.Close()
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

	confirmations := channel.NotifyPublish(make(chan amqp.Confirmation, 1))

	publisher := &rabbitMqPublisher{
		channel:       channel,
		exchange:      ex,
		confirmations: confirmations,
		pending:       make(map[uint64]chan amqp.Confirmation),
	}
	go publisher.watchConfirmations()

	return publisher, nil
}

func (p *rabbitMqPublisher) Publish(ctx context.Context, message dto.RabbitMqMessage) error {
	seqNo := p.channel.GetNextPublishSeqNo()
	result := make(chan amqp.Confirmation, 1)
	p.mu.Lock()
	p.pending[seqNo] = result
	p.mu.Unlock()

	if err := p.exchange.Publish(ctx, p.channel, message); err != nil {
		p.mu.Lock()
		delete(p.pending, seqNo)
		p.mu.Unlock()
		return err
	}

	select {
	case conf := <-result:
		if !conf.Ack {
			return fmt.Errorf("publish not acknowledged")
		}
		return nil
	case <-ctx.Done():
		p.mu.Lock()
		delete(p.pending, seqNo)
		p.mu.Unlock()
		return ctx.Err()
	}
}

func (p *rabbitMqPublisher) Close() error {
	return p.channel.Close()
}

func (p *rabbitMqPublisher) watchConfirmations() {
	for conf := range p.confirmations {
		p.mu.Lock()
		result := p.pending[conf.DeliveryTag]
		if result != nil {
			delete(p.pending, conf.DeliveryTag)
		}
		p.mu.Unlock()
		if result != nil {
			result <- conf
			close(result)
		}
	}

	p.mu.Lock()
	for tag, result := range p.pending {
		delete(p.pending, tag)
		close(result)
	}
	p.mu.Unlock()
}
