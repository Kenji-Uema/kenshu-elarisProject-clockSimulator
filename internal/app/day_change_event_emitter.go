package app

import (
	"context"
	"log"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/port"
)

type DayChangeEventEmitter struct {
	publisher port.MqPublisher[dto.DateChangeDto]
}

func NewDayChangeEventEmitter(factory port.MqPublisher[dto.DateChangeDto]) *DayChangeEventEmitter {
	return &DayChangeEventEmitter{publisher: factory}
}

func (ee *DayChangeEventEmitter) Emit(ctx context.Context, in <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case newDate := <-in:
			mqMessage := dto.NewDateChangeDto(newDate)
			if err := ee.publisher.Publish(ctx, mqMessage); err != nil {
				log.Printf("publish day change error: %v", err)
			}
		}
	}
}
