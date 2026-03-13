package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Kenji-Uema/clockSimulator/internal/config"
	"github.com/Kenji-Uema/clockSimulator/internal/domain"
	"github.com/Kenji-Uema/clockSimulator/internal/domain/dto"
	"google.golang.org/protobuf/proto"
)

type mockPublisher struct {
	chOut chan publishResult
}

type publishResult struct {
	message    proto.Message
	routingKey string
}

func (m *mockPublisher) DeclareExchange(_ config.ExchangeConfig) error {
	return nil
}

func (m *mockPublisher) Publish(_ context.Context, message proto.Message, routingKey string) error {
	if m.chOut == nil {
		return errors.New("channel out is nil")
	}

	m.chOut <- publishResult{message: message, routingKey: routingKey}
	return nil
}

func (m *mockPublisher) CloseChannel() error {
	return nil
}

func TestTimeEventEmitter(t *testing.T) {
	t.Run("should return emit a day change event", func(t *testing.T) {
		input := domain.TimeEvent{
			EventType: "day",
			Time:      time.Date(2024, 2, 3, 15, 40, 0, 0, time.FixedZone("GMT-3", -3*60*60)),
		}

		ctx, cancel := context.WithCancel(context.Background())
		in := make(chan domain.TimeEvent, 1)
		chOut := make(chan publishResult, 1)

		publisher := &mockPublisher{chOut: chOut}
		emitter := NewTimeEventEmitter(publisher)

		go emitter.Emit(ctx, in)

		in <- input
		got := <-chOut

		gotMsg, ok := got.message.(*dto.TimeEvent)
		if !ok {
			t.Fatalf("expected dto.TimeEvent message, got %T", got.message)
		}
		if got.routingKey != "time.event.day" {
			t.Fatalf("expected routing key time.event.day, got %s", got.routingKey)
		}
		if gotMsg.GetTime().AsTime().UTC() != input.Time.UTC() {
			t.Fatalf("expected time %v, got %v", input.Time.UTC(), gotMsg.GetTime().AsTime().UTC())
		}

		cancel()
		close(in)
		close(chOut)
	})

	t.Run("should not block when error happens when publishing a event", func(t *testing.T) {
		publisher := &mockPublisher{}
		emitter := NewTimeEventEmitter(publisher)

		ctx, cancel := context.WithCancel(context.Background())
		in := make(chan domain.TimeEvent, 1)
		done := make(chan struct{})

		go func() {
			emitter.Emit(ctx, in)
			close(done)
		}()

		in <- domain.TimeEvent{EventType: "hour", Time: time.Now()}

		cancel()
		close(in)
		<-done
	})
}
