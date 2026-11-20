package service

import (
	"context"
	"xygo/internal/model/input/adminin"
)

type (
	ISchool interface {
		List(ctx context.Context, in *adminin.SchoolListInp) (*adminin.SchoolListModel, error)
		Detail(ctx context.Context, id uint64) (*adminin.SchoolListItem, error)
		Save(ctx context.Context, in *adminin.SchoolSaveInp) (uint64, error)
		Delete(ctx context.Context, id uint64) error
	}
)

var (
	localSchool ISchool
)

func School() ISchool {
	if localSchool == nil {
		panic("implement not found for interface ISchool, forgot register?")
	}
	return localSchool
}

func RegisterSchool(i ISchool) {
	localSchool = i
}
