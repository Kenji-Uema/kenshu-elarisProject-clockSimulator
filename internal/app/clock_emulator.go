package app

import (
	"context"
	"fmt"
	"log"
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

func NewClockEmulator(config config.ClockEmulatorConfig) *ClockEmulator {
	scale, err := timeUnitToScale(config.TimeUnit)
	if err != nil {
		log.Fatal(err)
	}

	startSim, err := time.Parse("2006-01-02", config.StartTime)
	if err != nil {
		log.Fatal(err)
	}

	return &ClockEmulator{
		startReal: time.Now(),
		startSim:  startSim,
		scale:     scale,
	}
}

func (e *ClockEmulator) Now() time.Time {
	realElapsed := time.Since(e.startReal).Seconds()
	simElapsed := realElapsed * e.scale
	return e.startSim.Add(time.Duration(simElapsed) * time.Second)
}

func (e *ClockEmulator) DayChange(ctx context.Context, out chan<- time.Time) {
	now := e.Now()
	currentDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	ticker := time.NewTicker(time.Duration(float64(time.Minute) / e.scale))
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			log.Println("currentTime:", now)

			now = e.Now()
			newDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

			if !newDay.Equal(currentDay) {
				currentDay = newDay
				log.Println("new day:", currentDay)
				out <- currentDay
			}
		}
	}
}
