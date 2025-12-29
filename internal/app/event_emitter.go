package app

import (
	"context"
	"log"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/port"
)

type EventEmitter struct {
	mqPublisher port.MqPublisher
}

func NewEventEmitter(publisher port.MqPublisher) *EventEmitter {
	return &EventEmitter{publisher}
}

func (ee *EventEmitter) DayChange(ctx context.Context, in <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case newDate, ok := <-in:
			if !ok {
				return
			}
			mqMessage := dto.NewDateChangeDto(newDate)
			if err := ee.mqPublisher.Publish(ctx, mqMessage); err != nil {
				log.Printf("publish day change: %v", err)
			}
		}
	}
}
