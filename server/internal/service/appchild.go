package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppChild interface {
		GetProfile(ctx context.Context, childId uint64) (*api.ChildProfileRes, error)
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
