package app

import (
	"context"
	"log/slog"

	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"github.com/Kenji-Uema/clockSimulator/internal/domain"
	"github.com/Kenji-Uema/clockSimulator/internal/port"
)

type Runtime struct {
	ClockEmulator    *ClockEmulator
	TimeEventEmitter *TimeEventEmitter
}

func Init(cfg config.ClockEmulatorConfig, publisher port.MqProducer) (*Runtime, error) {
	clockEmulator, err := NewClockEmulator(cfg)
	if err != nil {
		return nil, err
	}

	return &Runtime{
		ClockEmulator:    clockEmulator,
		TimeEventEmitter: NewTimeEventEmitter(publisher),
	}, nil
}

func (r *Runtime) Start(ctx context.Context, publisher port.MqProducer) {
	timeEventCh := make(chan domain.TimeEvent)

	go func() {
		defer func() {
			if err := publisher.CloseChannel(); err != nil {
				slog.ErrorContext(ctx, "close producer", "error", err)
			}
		}()

		r.TimeEventEmitter.Emit(ctx, timeEventCh)
	}()

	go func() {
		r.ClockEmulator.TimeEvent(ctx, timeEventCh)
		close(timeEventCh)
	}()
}
