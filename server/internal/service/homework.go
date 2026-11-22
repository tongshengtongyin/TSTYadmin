package service

import (
	"context"
	"xygo/internal/model/input/adminin"
)

type (
	IHomework interface {
		List(ctx context.Context, in *adminin.HomeworkListInp) (*adminin.HomeworkListModel, error)
		Save(ctx context.Context, in *adminin.HomeworkSaveInp) (uint64, error)
		Delete(ctx context.Context, id uint64) error
		Publish(ctx context.Context, id uint64) error
		Withdraw(ctx context.Context, id uint64) error
	}
)

var (
	localHomework IHomework
)

func Homework() IHomework {
	if localHomework == nil {
		panic("implement not found for interface IHomework, forgot register?")
	}
	return localHomework
}

func RegisterHomework(i IHomework) {
	localHomework = i
}
