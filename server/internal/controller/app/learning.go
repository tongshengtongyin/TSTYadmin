package app

import (
	"context"

	api "xygo/api/app"
	"xygo/internal/service"
)

func (c *ControllerV1) LearningUnits(ctx context.Context, req *api.LearningUnitsReq) (res *api.LearningUnitsRes, err error) {
	list, err := service.AppLearning().GetUnits(ctx)
	if err != nil {
		return nil, err
	}
	return &api.LearningUnitsRes{List: list}, nil
}

func (c *ControllerV1) LearningLevels(ctx context.Context, req *api.LearningLevelsReq) (res *api.LearningLevelsRes, err error) {
	list, err := service.AppLearning().GetLevels(ctx, req.UnitId)
	if err != nil {
		return nil, err
	}
	return &api.LearningLevelsRes{List: list}, nil
}

func (c *ControllerV1) LearningLessons(ctx context.Context, req *api.LearningLessonsReq) (res *api.LearningLessonsRes, err error) {
	list, err := service.AppLearning().GetLessons(ctx, req.LevelId)
	if err != nil {
		return nil, err
	}
	return &api.LearningLessonsRes{List: list}, nil
}

func (c *ControllerV1) SubmitLearning(ctx context.Context, req *api.SubmitLearningReq) (res *api.SubmitLearningRes, err error) {
	err = service.AppLearning().SubmitResult(ctx, req)
	if err != nil {
		return nil, err
	}
	return &api.SubmitLearningRes{Success: true}, nil
}

func (c *ControllerV1) LearningReport(ctx context.Context, req *api.LearningReportReq) (res *api.LearningReportRes, err error) {
	return service.AppLearning().GetReport(ctx, req.ChildId)
}

func (c *ControllerV1) LearningProgress(ctx context.Context, req *api.LearningProgressReq) (res *api.LearningProgressRes, err error) {
	return service.AppLearning().GetProgress(ctx, req.ChildId)
}
