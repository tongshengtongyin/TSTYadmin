package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppChild interface {
		GetProfile(ctx context.Context) (*api.ChildProfileRes, error)
		UpdateProfile(ctx context.Context, nickname string) (*api.UpdateChildProfileRes, error)
		GetClassRanking(ctx context.Context) (*api.ClassRankingRes, error)
	}
)

var (
	localAppChild IAppChild
)

func AppChild() IAppChild {
	if localAppChild == nil {
		panic("implement not found for interface IAppChild, forgot register?")
	}
	return localAppChild
}

func RegisterAppChild(i IAppChild) {
	localAppChild = i
}
