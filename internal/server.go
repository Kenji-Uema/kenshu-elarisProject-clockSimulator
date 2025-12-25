package main

import (
	"context"

	"github.com/Kenji-Uema/clockEmulator/internal/proto"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	clockEmuProto.ClockServiceServer
	emu *ClockEmulator
}

func NewServer(emu *ClockEmulator) *Server {
	return &Server{
		emu: emu,
	}
}

func (s *Server) Now(context.Context, *emptypb.Empty) (*clockEmuProto.NowResponse, error) {
	return &clockEmuProto.NowResponse{
		Time: timestamppb.New(s.emu.Now()),
	}, nil
}
