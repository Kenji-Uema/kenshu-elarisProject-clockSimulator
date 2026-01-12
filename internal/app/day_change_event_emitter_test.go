package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
)

type mockPublisher struct {
	chOut chan dto.DateChangeDto
}

func (m *mockPublisher) Publish(_ context.Context, d dto.DateChangeDto) error {
	if m.chOut == nil {
		return errors.New("channel out is nil")
	}

	m.chOut <- d
	return nil
}

func (m *mockPublisher) Close() error {
	return nil
}

func TestEventEmitterDayChange(t *testing.T) {
	t.Run("should return emit a day change event", func(t *testing.T) {
		input := time.Date(2024, 2, 3, 0, 0, 0, 0, time.UTC)
		expected := "{\"new_date\":\"2024-02-03\"}"

		ctx, cancel := context.WithCancel(context.Background())
		in := make(chan time.Time, 1)
		chOut := make(chan dto.DateChangeDto)

		publisher := &mockPublisher{chOut: chOut}
		emitter := NewDayChangeEventEmitter(publisher)

		go emitter.Emit(ctx, in)

		in <- input
		got := <-chOut

		if string(got.GetBody()) != expected {
			t.Fatalf("expected %s, got %s", expected, string(got.GetBody()))
		}

		cancel()
		close(in)
		close(chOut)
	})

	t.Run("should not block when error happens when publishing a event", func(t *testing.T) {
		publisher := &mockPublisher{}
		emitter := NewDayChangeEventEmitter(publisher)

		ctx, cancel := context.WithCancel(context.Background())
		in := make(chan time.Time, 1)
		done := make(chan struct{})

		go func() {
			emitter.Emit(ctx, in)
			close(done)
		}()

		in <- time.Now()

		cancel()
		close(in)
		<-done
	})
}
