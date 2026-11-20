package app

import (
	"context"

	api "xygo/api/app"
	"xygo/internal/service"
)

func (c *ControllerV1) RtcToken(ctx context.Context, req *api.RtcTokenReq) (res *api.RtcTokenRes, err error) {
	return service.AppAi().GenerateRtcToken(ctx, req.RoomId)
}

func (c *ControllerV1) StartVoiceChat(ctx context.Context, req *api.StartVoiceChatReq) (res *api.StartVoiceChatRes, err error) {
	return service.AppAi().StartVoiceChat(ctx, req)
}

func (c *ControllerV1) StopVoiceChat(ctx context.Context, req *api.StopVoiceChatReq) (res *api.StopVoiceChatRes, err error) {
	return service.AppAi().StopVoiceChat(ctx, req)
}
