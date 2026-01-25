package app

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/Kenji-Uema/clockEmulator/internal/domain/dto"
	"github.com/Kenji-Uema/clockEmulator/internal/infra/mq"
)

func StartDayChangeRoutine(ctx context.Context, emu *ClockEmulator, rabbitMqClient *mq.RabbitMqConnection) {
	var wg sync.WaitGroup
	defer wg.Wait()

	dayChangeCh := make(chan time.Time)

	wg.Add(2)

	go func() {
		defer wg.Done()
		emu.DayChange(ctx, dayChangeCh)
		close(dayChangeCh)
	}()

	go func() {
		defer wg.Done()

		publisher, err := mq.NewRabbitMqPublisher[dto.DateChangeDto](rabbitMqClient, mq.NewDayChangeExchange())
		eventEmitter := NewDayChangeEventEmitter(publisher)

		if err != nil {
			slog.Error("create publisher", "error", err)
			return
		}
		defer func() {
			if err := publisher.Close(); err != nil {
				slog.Error("close publisher", "error", err)
			}
		}()

		eventEmitter.Emit(ctx, dayChangeCh)
	}()
}
