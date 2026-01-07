package app

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
)

type mockPublisher struct {
	callCh  chan struct{}
	lastMsg dto.RabbitMqMessage
	err     error
}

type mockClockEmulator struct {
	nextDates []time.Time
}

func (m *mockClockEmulator) DayChange(ctx context.Context, out chan<- time.Time) {
	for _, next := range m.nextDates {
		select {
		case <-ctx.Done():
			return
		case out <- next:
		}
	}
}

func (m *mockPublisher) Publish(_ context.Context, d dto.RabbitMqMessage) error {
	m.lastMsg = d
	if m.callCh != nil {
		m.callCh <- struct{}{}
	}
	return m.err
}

func (m *mockPublisher) Close() error {
	return nil
}

func TestEventEmitterDayChangePublishes(t *testing.T) {
	callCh := make(chan struct{}, 1)
	publisher := &mockPublisher{callCh: callCh}
	emitter := NewEventEmitter(publisher)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	in := make(chan time.Time, 1)
	clock := &mockClockEmulator{
		nextDates: []time.Time{
			time.Date(2024, 2, 3, 0, 0, 0, 0, time.UTC),
		},
	}

	go clock.DayChange(ctx, in)
	go emitter.DayChange(ctx, in)

	select {
	case <-callCh:
		cancel()
		close(in)
	case <-time.After(200 * time.Millisecond):
		cancel()
		t.Fatal("timed out waiting for publish")
	}

	if publisher.lastMsg == nil {
		t.Fatal("expected published message")
	}

	var body dto.DateChangeBody
	if err := json.Unmarshal(publisher.lastMsg.GetBody(), &body); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if body.NewDate != "2024-02-03" {
		t.Fatalf("unexpected body new_date: %s", body.NewDate)
	}
}

func TestEventEmitterDayChangePublishErrorDoesNotBlock(t *testing.T) {
	callCh := make(chan struct{}, 1)
	publisher := &mockPublisher{
		callCh: callCh,
		err:    context.Canceled,
	}
	emitter := NewEventEmitter(publisher)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	in := make(chan time.Time, 1)
	go emitter.DayChange(ctx, in)

	in <- time.Date(2024, 2, 3, 0, 0, 0, 0, time.UTC)

	select {
	case <-callCh:
		cancel()
		close(in)
	case <-time.After(200 * time.Millisecond):
		cancel()
		t.Fatal("timed out waiting for publish")
	}
}

func TestEventEmitterDayChangeStopsOnContext(t *testing.T) {
	publisher := &mockPublisher{}
	emitter := NewEventEmitter(publisher)

	ctx, cancel := context.WithCancel(context.Background())

	in := make(chan time.Time)
	done := make(chan struct{})
	go func() {
		emitter.DayChange(ctx, in)
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("timed out waiting for DayChange to stop")
	}
}

func TestEventEmitterDayChangeStopsOnClosedChannel(t *testing.T) {
	publisher := &mockPublisher{}
	emitter := NewEventEmitter(publisher)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	in := make(chan time.Time)
	done := make(chan struct{})
	go func() {
		emitter.DayChange(ctx, in)
		close(done)
	}()

	close(in)

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("timed out waiting for DayChange to stop")
	}
}
