package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppAi interface {
		GenerateRtcToken(ctx context.Context, roomId string) (*api.RtcTokenRes, error)
		StartVoiceChat(ctx context.Context, req *api.StartVoiceChatReq) (*api.StartVoiceChatRes, error)
		StopVoiceChat(ctx context.Context, req *api.StopVoiceChatReq) (*api.StopVoiceChatRes, error)
	}
)

var (
	localAppAi IAppAi
)

func AppAi() IAppAi {
	if localAppAi == nil {
		panic("implement not found for interface IAppAi, forgot register?")
	}
	return localAppAi
}

func RegisterAppAi(i IAppAi) {
	localAppAi = i
}
