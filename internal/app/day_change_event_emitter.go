package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/port"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

var emitterTracer = otel.Tracer("clock-emulator/day-change-emitter")

type DayChangeEventEmitter struct {
	publisher        port.MqPublisher[dto.DateChangeDto]
	dayChangeCounter metric.Int64Counter
}

func NewDayChangeEventEmitter(factory port.MqPublisher[dto.DateChangeDto]) *DayChangeEventEmitter {
	meter := otel.Meter("clockEmulator")
	counter, err := meter.Int64Counter(
		"clock_emulator.day_change",
		metric.WithDescription("Number of day change events published."),
	)
	if err != nil {
		slog.Error("create day change counter", "error", err)
	}

	return &DayChangeEventEmitter{
		publisher:        factory,
		dayChangeCounter: counter,
	}
}

func (ee *DayChangeEventEmitter) Emit(ctx context.Context, in <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case newDate, ok := <-in:
			if !ok {
				return
			}
			spanCtx, span := emitterTracer.Start(ctx, "publish day change")

			mqMessage := dto.NewDateChangeDto(newDate)
			if err := ee.publisher.Publish(spanCtx, mqMessage); err != nil {
				slog.ErrorContext(spanCtx, "publish day change", "error", err)
				span.End()
				continue
			}
			ee.dayChangeCounter.Add(spanCtx, 1)
			span.End()
		}
	}
}
