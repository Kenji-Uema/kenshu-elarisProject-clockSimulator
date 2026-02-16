package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/config"
	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/infra/mq"
)

func StartDayChangeRoutine(ctx context.Context, emu *ClockEmulator, rabbitMqClient *mq.RabbitMqConnection, exchangeCfg config.DayChangeExchangeConfig) {
	dayChangeCh := make(chan time.Time)

	go func() {
		emu.DayChange(ctx, dayChangeCh)
		close(dayChangeCh)
	}()

	go func() {
		publisher, err := mq.NewRabbitMqPublisher[dto.DateChangeDto](rabbitMqClient, mq.NewDayChangeExchange(exchangeCfg))
		eventEmitter := NewDayChangeEventEmitter(publisher)

		if err != nil {
			slog.ErrorContext(ctx, "create publisher", "error", err)
			return
		}
		defer func() {
			if err := publisher.Close(); err != nil {
				slog.ErrorContext(ctx, "close publisher", "error", err)
			}
		}()

		eventEmitter.Emit(ctx, dayChangeCh)
	}()
}
