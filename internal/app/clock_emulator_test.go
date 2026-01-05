package app

import (
	"context"
	"testing"
	"time"
)

func TestClockEmulatorNow(t *testing.T) {
	startReal := time.Now().Add(-200 * time.Millisecond)
	startSim := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	ce := &ClockEmulator{
		startReal: startReal,
		startSim:  startSim,
		scale:     60.0,
	}

	before := time.Since(startReal).Seconds()
	got := ce.Now()
	after := time.Since(startReal).Seconds()

	minExpected := startSim.Add(time.Duration(before*ce.scale) * time.Second)
	maxExpected := startSim.Add(time.Duration(after*ce.scale) * time.Second)

	if got.Before(minExpected) || got.After(maxExpected) {
		t.Fatalf("Now()=%v, expected between %v and %v", got, minExpected, maxExpected)
	}
}

func TestClockEmulatorDayChange(t *testing.T) {
	startReal := time.Now()
	startSim := time.Date(2024, 1, 1, 23, 59, 50, 0, time.UTC)
	ce := &ClockEmulator{
		startReal: startReal,
		startSim:  startSim,
		scale:     3600.0,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := make(chan time.Time, 1)
	go ce.DayChange(ctx, out)

	select {
	case day := <-out:
		cancel()
		expected := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
		if !day.Equal(expected) {
			t.Fatalf("DayChange emitted %v, expected %v", day, expected)
		}
	case <-time.After(200 * time.Millisecond):
		cancel()
		t.Fatal("timed out waiting for DayChange emission")
	}
}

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
			if err != nil {
				t.Fatalf("unexpected error for unit %d: %v", unit, err)
			}
			expected := float64(minutesInADay) / float64(unit)
			if scale != expected {
				t.Fatalf("scale=%v, expected %v for unit %d", scale, expected, unit)
			}
		default:
			if err == nil {
				t.Fatalf("expected error for unit %d, got scale %v", unit, scale)
			}
		}
	})
}
