package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Kenji-Uema/clockSimulator/internal/domain"
	"github.com/Kenji-Uema/clockSimulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockSimulator/internal/port"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var emitterTracer = otel.Tracer("clock-emulator/time-event-emitter")

type TimeEventEmitter struct {
	producer         port.MqProducer
	timeEventCounter metric.Int64Counter
}

func NewTimeEventEmitter(producer port.MqProducer) *TimeEventEmitter {
	meter := otel.Meter("clockSimulator")
	counter, err := meter.Int64Counter(
		"clock_emulator.time_event",
		metric.WithDescription("Number of time events published."),
	)
	if err != nil {
		slog.Error("create time event counter", "error", err)
	}

	return &TimeEventEmitter{
		producer:         producer,
		timeEventCounter: counter,
	}
}

func (e *TimeEventEmitter) Emit(ctx context.Context, in <-chan domain.TimeEvent) {
	for {
		select {
		case <-ctx.Done():
			return
		case timeEvent, ok := <-in:
			if !ok {
				return
			}
			spanCtx, span := emitterTracer.Start(ctx, "time_event")

			routingKey := fmt.Sprintf("time.event.%s", timeEvent.EventType)
			mqMessage := &dto.TimeEvent{Time: timestamppb.New(timeEvent.Time.UTC())}
			if err := e.producer.Publish(spanCtx, mqMessage, routingKey); err != nil {
				slog.ErrorContext(spanCtx, "publish time event", "event_type", timeEvent.EventType, "error", err)
				span.End()
				continue
			}
			e.timeEventCounter.Add(spanCtx, 1)
			span.End()
		}
	}
}
