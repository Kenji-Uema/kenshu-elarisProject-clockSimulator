package app

import (
	"context"
	"log"
	"testing"
	"time"

	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"github.com/Kenji-Uema/clockSimulator/internal/domain"
)

func FuzzTimeUnitToScale(f *testing.F) {
	f.Add(1)
	f.Add(5)
	f.Add(10)
	f.Add(30)
	f.Add(0)
	f.Add(-1)
	f.Add(2)
	f.Add(7)

	f.Fuzz(func(t *testing.T, unit int) {
		scale, err := timeUnitToScale(unit)
		switch unit {
		case 1, 5, 10, 30:
			log.Printf("valid timeUnit tu=%d, should return scale\n", unit)
			if err != nil {
				t.Fatalf("unexpected error for unit %d: %v", unit, err)
			}
			expected := float64(minutesInADay) / float64(unit)
			if scale != expected {
				t.Fatalf("scale=%v, expected %v for unit %d", scale, expected, unit)
			}

			printTestResults(map[string]any{"unit": unit}, map[string]any{"expected": expected, "got": scale})
		default:
			log.Printf("invalid timeUnit tu=%d, should return error\n", unit)
			if err == nil {
				t.Fatalf("expected error for unit %d, got scale %v", unit, scale)
			}

			printTestResults(map[string]any{"unit": unit}, map[string]any{"err": err})
		}
	})
}

func TestNewClockEmulator(t *testing.T) {
	t.Run("valid config, should return clockSimulator", func(t *testing.T) {
		const startTime = "2025-01-01"
		const timeUnit = 1

		ce, err := NewClockEmulator(config.ClockEmulatorConfig{
			StartTime: startTime,
			TimeUnit:  timeUnit,
		})
		if err != nil {
			t.Fatal("NewClockEmulator() should not return error when config is valid", err)
		}

		printTestResults(map[string]any{"startTime": startTime, "timeUnit": timeUnit}, map[string]any{"clockSimulator": *ce})
	})

	t.Run("invalid time unit, should return error", func(t *testing.T) {
		const startTime = "2025-01-01"
		const timeUnit = 0

		_, err := NewClockEmulator(config.ClockEmulatorConfig{
			StartTime: startTime,
			TimeUnit:  timeUnit,
		})
		if err == nil {
			t.Fatal("NewClockEmulator() should return error for invalid time unit")
		}

		printTestResults(map[string]any{"startTime": startTime, "timeUnit": timeUnit}, map[string]any{"error": err})
	})

	t.Run("invalid start time, should return error", func(t *testing.T) {
		const startTime = "2025-01-01-01"
		const timeUnit = 1

		_, err := NewClockEmulator(config.ClockEmulatorConfig{
			StartTime: startTime,
			TimeUnit:  timeUnit,
		})
		if err == nil {
			t.Fatal("NewClockEmulator() returned non-nil")
		}

		printTestResults(map[string]any{"startTime": startTime, "timeUnit": timeUnit}, map[string]any{"error": err})
	})
}

func TestClockEmulatorNow(t *testing.T) {
	t.Run("clockSimulator.Now() should return the current emulated time", func(t *testing.T) {
		startReal := time.Now().Add(-200 * time.Millisecond)
		startSim := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		scale := 60.0
		clockEmu := &ClockEmulator{
			startReal: startReal,
			startSim:  startSim,
			scale:     scale,
		}

		before := time.Since(startReal).Seconds()
		got := clockEmu.Now(context.Background())
		after := time.Since(startReal).Seconds()

		minExpected := startSim.Add(time.Duration(before*clockEmu.scale) * time.Second)
		maxExpected := startSim.Add(time.Duration(after*clockEmu.scale) * time.Second)

		if got.Before(minExpected) || got.After(maxExpected) {
			t.Fatalf("Now()=%v, expected between %v and %v", got, minExpected, maxExpected)
		}

		printTestResults(
			map[string]any{"startReal": startReal, "startSim": startSim, "scale": scale},
			map[string]any{"got": got})
	})
}

func TestClockEmulatorDayChange(t *testing.T) {
	startReal := time.Now()
	startSim := time.Date(2024, 1, 1, 23, 59, 50, 0, time.UTC)
	scale := 3600.0
	ce := &ClockEmulator{
		startReal: startReal,
		startSim:  startSim,
		scale:     scale,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := make(chan domain.TimeEvent, 2)
	go ce.TimeEvent(ctx, out)

	var day domain.TimeEvent
	for i := 0; i < 2; i++ {
		event := <-out
		if event.EventType == "day" {
			day = event
			break
		}
	}
	cancel()
	expected := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	if day.EventType != "day" || !day.Time.Equal(expected) {
		t.Fatalf("Emit emitted %v, expected day event at %v", day, expected)
	}

	printTestResults(
		map[string]any{"startReal": startReal, "startSim": startSim, "scale": scale},
		map[string]any{"get": day, "got": expected})
}

func TestClockEmulatorHourChange(t *testing.T) {
	startReal := time.Now()
	startSim := time.Date(2024, 1, 1, 0, 59, 50, 0, time.UTC)
	scale := 3600.0
	ce := &ClockEmulator{
		startReal: startReal,
		startSim:  startSim,
		scale:     scale,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := make(chan domain.TimeEvent, 1)
	go ce.TimeEvent(ctx, out)

	hour := <-out
	cancel()
	expected := time.Date(2024, 1, 1, 1, 0, 0, 0, time.UTC)
	if hour.EventType != "hour" || !hour.Time.Equal(expected) {
		t.Fatalf("Emit emitted %v, expected hour event at %v", hour, expected)
	}

	printTestResults(
		map[string]any{"startReal": startReal, "startSim": startSim, "scale": scale},
		map[string]any{"get": hour, "got": expected})
}

func printTestResults(setup map[string]any, results map[string]any) {
	log.Println("TEST SETUP:")
	for k, v := range setup {
		log.Printf("%s=%v", k, v)
	}

	log.Println("TEST RESULTS:")
	for k, v := range results {
		log.Printf("%s=%v", k, v)
	}
}
