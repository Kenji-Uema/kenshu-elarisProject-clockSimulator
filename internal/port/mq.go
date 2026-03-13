package port

import (
	"context"

	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"google.golang.org/protobuf/proto"
)

type MqProducer interface {
	DeclareExchange(config config.ExchangeConfig) error
	Publish(ctx context.Context, message proto.Message, routingKey string) error
	CloseChannel() error
}
