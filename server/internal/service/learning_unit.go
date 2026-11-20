package service

import (
	"context"
	"xygo/internal/model/input/adminin"
)

type (
	ILearningUnit interface {
		List(ctx context.Context, in *adminin.LearningUnitListInp) (*adminin.LearningUnitListModel, error)
		Detail(ctx context.Context, id uint64) (*adminin.LearningUnitListItem, error)
		Save(ctx context.Context, in *adminin.LearningUnitSaveInp) (uint64, error)
		Delete(ctx context.Context, id uint64) error
	}
)

var (
	localLearningUnit ILearningUnit
)

func LearningUnit() ILearningUnit {
	if localLearningUnit == nil {
		panic("implement not found for interface ILearningUnit, forgot register?")
	}
	return localLearningUnit
}

func RegisterLearningUnit(i ILearningUnit) {
	localLearningUnit = i
}
