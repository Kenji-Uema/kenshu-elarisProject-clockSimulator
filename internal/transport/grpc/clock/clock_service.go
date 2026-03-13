package clock

import (
	"context"

	"github.com/Kenji-Uema/clockSimulator/internal/app"
	"github.com/Kenji-Uema/clockSimulator/internal/domain/dto"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	ClockServiceServer
	emu *app.ClockEmulator
}

func NewClockService(emu *app.ClockEmulator) *Service {
	return &Service{
		emu: emu,
	}
}

func (s *Service) Now(ctx context.Context, _ *emptypb.Empty) (*dto.TimeEvent, error) {
	return &dto.TimeEvent{
		Time: timestamppb.New(s.emu.Now(ctx)),
	}, nil
}
