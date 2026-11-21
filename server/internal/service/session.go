package service

import (
	"context"

	api "xygo/api/admin"
)

type (
	ISession interface {
		Kick(ctx context.Context, userId uint64, userType, deviceId string) (*api.SessionKickRes, error)
	}
)

var (
	localSession ISession
)

func Session() ISession {
	if localSession == nil {
		panic("implement not found for interface ISession, forgot register?")
	}
	return localSession
}

func RegisterSession(i ISession) {
	localSession = i
}
