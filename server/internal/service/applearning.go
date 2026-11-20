package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppLearning interface {
		GetLevelContent(ctx context.Context, levelId uint64) (*api.LevelContentRes, error)
		GetUnitProgress(ctx context.Context, unitId uint64) (*api.UnitProgressRes, error)
		SubmitEvaluation(ctx context.Context, req *api.SubmitEvaluationReq) (*api.SubmitEvaluationRes, error)
		RecordDuration(ctx context.Context, activityType string, duration int) (*api.RecordDurationRes, error)
		GetIseAuth(ctx context.Context) (*api.IseAuthRes, error)
		GetTtsAuth(ctx context.Context) (*api.TtsAuthRes, error)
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
