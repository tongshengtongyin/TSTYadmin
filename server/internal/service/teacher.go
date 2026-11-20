package service

import (
	"context"
	"xygo/internal/model/input/adminin"
)

type (
	ITeacher interface {
		List(ctx context.Context, in *adminin.TeacherListInp) (*adminin.TeacherListModel, error)
		Detail(ctx context.Context, id uint64) (*adminin.TeacherListItem, error)
		Save(ctx context.Context, in *adminin.TeacherSaveInp) (uint64, error)
		Delete(ctx context.Context, id uint64) error
	}
)

var (
	localTeacher ITeacher
)

func Teacher() ITeacher {
	if localTeacher == nil {
		panic("implement not found for interface ITeacher, forgot register?")
	}
	return localTeacher
}

func RegisterTeacher(i ITeacher) {
	localTeacher = i
}
