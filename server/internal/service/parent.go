package service

import (
	"context"
	"xygo/internal/model/input/adminin"
)

type (
	IParent interface {
		List(ctx context.Context, in *adminin.ParentListInp) (*adminin.ParentListModel, error)
		Detail(ctx context.Context, id uint64) (*adminin.ParentListItem, error)
		Save(ctx context.Context, in *adminin.ParentSaveInp) (uint64, error)
		Delete(ctx context.Context, id uint64) error
	}
)

var (
	localParent IParent
)

func Parent() IParent {
	if localParent == nil {
		panic("implement not found for interface IParent, forgot register?")
	}
	return localParent
}

func RegisterParent(i IParent) {
	localParent = i
}
