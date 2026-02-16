package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/config"
)

const minutesInADay = 24 * 60

func timeUnitToScale(t int) (float64, error) {
	switch t {
	case 1:
		return minutesInADay, nil
	case 5:
		return minutesInADay / 5, nil
	case 10:
		return minutesInADay / 10, nil
	case 30:
		return minutesInADay / 30, nil
	default:
		return 0, fmt.Errorf("invalid time unit")
	}
}

type ClockEmulator struct {
	startReal time.Time
	startSim  time.Time
	scale     float64
}

func NewClockEmulator(cfg config.ClockEmulatorConfig) (*ClockEmulator, error) {
	scale, err := timeUnitToScale(cfg.TimeUnit)
	if err != nil {
		return nil, err
	}

	startSim, err := time.Parse("2006-01-02", cfg.StartTime)
	if err != nil {
		startSim, err = time.Parse(time.RFC3339, cfg.StartTime)
		if err != nil {
			return nil, err
		}
	}

	return &ClockEmulator{
		startReal: time.Now(),
		startSim:  startSim,
		scale:     scale,
	}, nil
}

func (ce *ClockEmulator) Now(ctx context.Context) time.Time {
	realElapsed := time.Since(ce.startReal).Seconds()
	simElapsed := realElapsed * ce.scale

	now := ce.startSim.Add(time.Duration(simElapsed) * time.Second)

	slog.DebugContext(ctx, "clock_emulator.Now", "realElapsed", realElapsed, "simElapsed", simElapsed, "now", now)

	return now
}

func (ce *ClockEmulator) DayChange(ctx context.Context, out chan<- time.Time) {
	now := ce.Now(ctx)
	currentDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	ticker := time.NewTicker(time.Duration(float64(time.Minute) / ce.scale))
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.InfoContext(ctx, "day change routine stopped")
			return
		case <-ticker.C:
			now = ce.Now(ctx)
			newDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

			if !newDay.Equal(currentDay) {
				currentDay = newDay
				slog.InfoContext(ctx, "date has changed", "date", currentDay)
				select {
				case out <- currentDay:
				case <-ctx.Done():
					slog.InfoContext(ctx, "day change routine stopped while publishing day change")
					return
				}
			}
		}
	}
}
