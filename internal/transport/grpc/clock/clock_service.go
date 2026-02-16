package clock

import (
	"context"

	"github.com/Kenji-Uema/clockEmulator/internal/app"
	"github.com/Kenji-Uema/clockEmulator/internal/transport/grpc/clock/pb/clockEmu"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	clockEmuProto.ClockServiceServer
	emu *app.ClockEmulator
}

func NewClockService(emu *app.ClockEmulator) *Service {
	return &Service{
		emu: emu,
	}
}

func (s *Service) Now(ctx context.Context, _ *emptypb.Empty) (*clockEmuProto.NowResponse, error) {
	return &clockEmuProto.NowResponse{
		Time: timestamppb.New(s.emu.Now(ctx)),
	}, nil
}
