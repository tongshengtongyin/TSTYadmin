package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppLearning interface {
		GetUnits(ctx context.Context) ([]api.LearningUnitItem, error)
		GetLevels(ctx context.Context, unitId uint64) ([]api.LearningLevelItem, error)
		GetLessons(ctx context.Context, levelId uint64) ([]api.LearningLessonItem, error)
		SubmitResult(ctx context.Context, req *api.SubmitLearningReq) error
		GetReport(ctx context.Context, childId uint64) (*api.LearningReportRes, error)
		GetProgress(ctx context.Context, childId uint64) (*api.LearningProgressRes, error)
	}
)

var (
	localAppLearning IAppLearning
)

func AppLearning() IAppLearning {
	if localAppLearning == nil {
		panic("implement not found for interface IAppLearning, forgot register?")
	}
	return localAppLearning
}

func RegisterAppLearning(i IAppLearning) {
	localAppLearning = i
}
