package service

import (
	"context"
	"xygo/internal/model/input/adminin"
)

type (
	IChild interface {
		List(ctx context.Context, in *adminin.ChildListInp) (*adminin.ChildListModel, error)
		Detail(ctx context.Context, id uint64) (*adminin.ChildListItem, error)
		Save(ctx context.Context, in *adminin.ChildSaveInp) (uint64, error)
		Delete(ctx context.Context, id uint64) error
	}
)

var (
	localChild IChild
)

func Child() IChild {
	if localChild == nil {
		panic("implement not found for interface IChild, forgot register?")
	}
	return localChild
}

func RegisterChild(i IChild) {
	localChild = i
}
