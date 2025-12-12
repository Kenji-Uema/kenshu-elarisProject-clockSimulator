package main

import (
	"fmt"
	"time"
)

type timeUnit int

const (
	OneMinute     timeUnit = 1
	FiveMinutes   timeUnit = 5
	TenMinutes    timeUnit = 10
	ThirtyMinutes timeUnit = 30
)

type ClockEmulator struct {
	startReal time.Time
	startSim  time.Time
	scale     float64
}

const minutesInADay = 24 * 60

func timeUnitToScale(t timeUnit) (float64, error) {
	switch t {
	case OneMinute:
		return minutesInADay, nil
	case FiveMinutes:
		return minutesInADay / 5, nil
	case TenMinutes:
		return minutesInADay / 10, nil
	case ThirtyMinutes:
		return minutesInADay / 30, nil
	default:
		return 0, fmt.Errorf("invalid time unit")
	}
}

func NewClockEmulator(startSim time.Time, tUnit timeUnit) (*ClockEmulator, error) {
	scale, err := timeUnitToScale(tUnit)
	if err != nil {
		return nil, err
	}

	return &ClockEmulator{
		startReal: time.Now(),
		startSim:  startSim,
		scale:     scale,
	}, nil
}

func (e *ClockEmulator) Now() time.Time {
	realElapsed := time.Since(e.startReal).Seconds()
	simElapsed := realElapsed * e.scale
	return e.startSim.Add(time.Duration(simElapsed) * time.Second)
}
