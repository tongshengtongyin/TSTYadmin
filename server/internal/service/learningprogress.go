package service

import (
	"context"

	api "xygo/api/admin"
)

type (
	ILearningProgress interface {
		List(ctx context.Context, childId, unitId, levelId uint64, page, pageSize int) (*api.LearningProgressListRes, error)
	}
)

var (
	localLearningProgress ILearningProgress
)

func LearningProgress() ILearningProgress {
	if localLearningProgress == nil {
		panic("implement not found for interface ILearningProgress, forgot register?")
	}
	return localLearningProgress
}

func RegisterLearningProgress(i ILearningProgress) {
	localLearningProgress = i
}
