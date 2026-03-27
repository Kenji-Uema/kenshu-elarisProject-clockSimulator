package mq

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"github.com/Kenji-Uema/clockSimulator/internal/domain/dto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestRabbitmqProducerDeclareExchangeDefaultsKind(t *testing.T) {
	t.Parallel()

	producer, err := NewRabbitmqProducer(rabbitConn, config.PublishConfig{})
	if err != nil {
		t.Fatalf("NewRabbitmqProducer() error = %v", err)
	}
	t.Cleanup(func() {
		_ = producer.CloseChannel()
	})

	exchangeName := fmt.Sprintf("producer.declare.default-kind.%d", time.Now().UnixNano())
	err = producer.DeclareExchange(config.ExchangeConfig{Name: exchangeName})
	if err != nil {
		t.Fatalf("DeclareExchange() error = %v", err)
	}
}

func TestRabbitmqProducerPublish(t *testing.T) {
	t.Parallel()

	producer, err := NewRabbitmqProducer(rabbitConn, config.PublishConfig{})
	if err != nil {
		t.Fatalf("NewRabbitmqProducer() error = %v", err)
	}
	t.Cleanup(func() {
		_ = producer.CloseChannel()
	})

	exchangeName := fmt.Sprintf("producer.publish.exchange.%d", time.Now().UnixNano())
	if err := producer.DeclareExchange(config.ExchangeConfig{Name: exchangeName, Kind: "direct"}); err != nil {
		t.Fatalf("DeclareExchange() error = %v", err)
	}

	message := &dto.TimeEvent{
		Time: timestamppb.New(time.Now().UTC()),
	}

	if err := producer.Publish(context.Background(), message, "time.event.test"); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
}
