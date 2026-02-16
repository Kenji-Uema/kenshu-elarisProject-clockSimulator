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
			mqMessage := dto.NewDateChangeDto(newDate)
			if err := ee.publisher.Publish(ctx, mqMessage); err != nil {
				slog.ErrorContext(ctx, "publish day change", "error", err)
				continue
			}
			ee.dayChangeCounter.Add(ctx, 1)
		}
	}
}
