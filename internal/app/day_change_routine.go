package app

import (
	"context"
	"log/slog"

	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"github.com/Kenji-Uema/clockSimulator/internal/domain"
	"github.com/Kenji-Uema/clockSimulator/internal/infra/mq"
	"go.opentelemetry.io/otel"
)

var timeEventTracer = otel.Tracer("clock-emulator/time-event")

func StartDayChangeRoutine(ctx context.Context, emu *ClockEmulator, rabbitMqClient *mq.RabbitMqConnection, exchangeCfg config.TimeEventExchangeConfig) {
	setupCtx, setupSpan := timeEventTracer.Start(ctx, "time_event.setup")
	defer setupSpan.End()

	publisher, err := mq.NewRabbitmqProducer(rabbitMqClient, config.PublishConfig{})
	if err != nil {
		slog.ErrorContext(setupCtx, "create producer", "error", err)
		return
	}
	if err := publisher.DeclareExchange(config.ExchangeConfig{
		Name:       exchangeCfg.Name,
		Kind:       exchangeCfg.Kind,
		Durable:    exchangeCfg.Durable,
		AutoDelete: exchangeCfg.AutoDelete,
		Internal:   exchangeCfg.Internal,
		NoWait:     exchangeCfg.NoWait,
	}); err != nil {
		slog.ErrorContext(setupCtx, "declare exchange", "error", err)
		if closeErr := publisher.CloseChannel(); closeErr != nil {
			slog.ErrorContext(setupCtx, "close producer", "error", closeErr)
		}
		return
	}

	timeEventCh := make(chan domain.TimeEvent)
	eventEmitter := NewTimeEventEmitter(publisher)

	go func() {
		emitCtx, span := timeEventTracer.Start(ctx, "time_event.emit_loop")
		defer span.End()
		defer func() {
			if err := publisher.CloseChannel(); err != nil {
				slog.ErrorContext(emitCtx, "close producer", "error", err)
			}
		}()

		eventEmitter.Emit(emitCtx, timeEventCh)
	}()

	go func() {
		emu.TimeEvent(ctx, timeEventCh)
		close(timeEventCh)
	}()
}
