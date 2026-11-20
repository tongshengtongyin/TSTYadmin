package service

import (
	"context"
	"xygo/internal/model/input/adminin"
)

type (
	IClass interface {
		List(ctx context.Context, in *adminin.ClassListInp) (*adminin.ClassListModel, error)
		Detail(ctx context.Context, id uint64) (*adminin.ClassListItem, error)
		Save(ctx context.Context, in *adminin.ClassSaveInp) (uint64, error)
		Delete(ctx context.Context, id uint64) error
	}
)

var (
	localClass IClass
)

func Class() IClass {
	if localClass == nil {
		panic("implement not found for interface IClass, forgot register?")
	}
	return localClass
}

func RegisterClass(i IClass) {
	localClass = i
}
