package app

import (
	"context"

	api "xygo/api/app"
	"xygo/internal/service"
)

func (c *ControllerV1) LevelContent(ctx context.Context, req *api.LevelContentReq) (res *api.LevelContentRes, err error) {
	return service.AppLearning().GetLevelContent(ctx, req.LevelId)
}

func (c *ControllerV1) UnitProgress(ctx context.Context, req *api.UnitProgressReq) (res *api.UnitProgressRes, err error) {
	return service.AppLearning().GetUnitProgress(ctx, req.UnitId)
}

func (c *ControllerV1) SubmitEvaluation(ctx context.Context, req *api.SubmitEvaluationReq) (res *api.SubmitEvaluationRes, err error) {
	return service.AppLearning().SubmitEvaluation(ctx, req)
}

func (c *ControllerV1) RecordDuration(ctx context.Context, req *api.RecordDurationReq) (res *api.RecordDurationRes, err error) {
	return service.AppLearning().RecordDuration(ctx, req.ActivityType, req.Duration)
}

func (c *ControllerV1) IseAuth(ctx context.Context, req *api.IseAuthReq) (res *api.IseAuthRes, err error) {
	return service.AppLearning().GetIseAuth(ctx)
}

func (c *ControllerV1) TtsAuth(ctx context.Context, req *api.TtsAuthReq) (res *api.TtsAuthRes, err error) {
	return service.AppLearning().GetTtsAuth(ctx)
}
