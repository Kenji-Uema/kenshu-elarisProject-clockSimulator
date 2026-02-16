package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/config"
	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/infra/mq"
	"go.opentelemetry.io/otel"
)

var dayChangeTracer = otel.Tracer("clock-emulator/day-change")

func StartDayChangeRoutine(ctx context.Context, emu *ClockEmulator, rabbitMqClient *mq.RabbitMqConnection, exchangeCfg config.DayChangeExchangeConfig) {
	dayChangeCh := make(chan time.Time)

	go func() {
		emu.DayChange(ctx, dayChangeCh)
		close(dayChangeCh)
	}()

	go func() {
		emitCtx, span := dayChangeTracer.Start(ctx, "day_change.emit_loop")
		defer span.End()

		publisher, err := mq.NewRabbitMqPublisher[dto.DateChangeDto](rabbitMqClient, mq.NewDayChangeExchange(exchangeCfg))
		eventEmitter := NewDayChangeEventEmitter(publisher)

		if err != nil {
			slog.ErrorContext(emitCtx, "create publisher", "error", err)
			return
		}
		defer func() {
			if err := publisher.Close(); err != nil {
				slog.ErrorContext(emitCtx, "close publisher", "error", err)
			}
		}()

		eventEmitter.Emit(emitCtx, dayChangeCh)
	}()
}
