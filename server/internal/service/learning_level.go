package service

import (
	"context"
	"xygo/internal/model/input/adminin"
)

type (
	ILearningLevel interface {
		List(ctx context.Context, in *adminin.LearningLevelListInp) (*adminin.LearningLevelListModel, error)
		Detail(ctx context.Context, id uint64) (*adminin.LearningLevelListItem, error)
		Save(ctx context.Context, in *adminin.LearningLevelSaveInp) (uint64, error)
		Delete(ctx context.Context, id uint64) error
	}
)

var (
	localLearningLevel ILearningLevel
)

func LearningLevel() ILearningLevel {
	if localLearningLevel == nil {
		panic("implement not found for interface ILearningLevel, forgot register?")
	}
	return localLearningLevel
}

func RegisterLearningLevel(i ILearningLevel) {
	localLearningLevel = i
}
