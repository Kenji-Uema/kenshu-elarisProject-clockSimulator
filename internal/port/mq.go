package port

import (
	"context"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
)

type MqPublisher interface {
	Publish(ctx context.Context, message dto.RabbitMqMessage) error
	Close() error
}
