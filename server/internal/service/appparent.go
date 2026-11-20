package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppParent interface {
		BindChild(ctx context.Context, childId uint64, relationship string) error
		GetInfo(ctx context.Context) (*api.ParentInfoRes, error)
	}
)

var (
	localAppParent IAppParent
)

func AppParent() IAppParent {
	if localAppParent == nil {
		panic("implement not found for interface IAppParent, forgot register?")
	}
	return localAppParent
}

func RegisterAppParent(i IAppParent) {
	localAppParent = i
}
