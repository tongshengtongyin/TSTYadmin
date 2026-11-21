package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) DataGenGenerateLearning(ctx context.Context, req *api.DataGenGenerateLearningReq) (res *api.DataGenGenerateLearningRes, err error) {
	return service.DataGen().GenerateLearning(ctx)
}

func (c *ControllerV1) DataGenGenerateLearningPatch(ctx context.Context, req *api.DataGenGenerateLearningPatchReq) (res *api.DataGenGenerateLearningPatchRes, err error) {
	return service.DataGen().GenerateLearningPatch(ctx, req.ChildIds)
}

func (c *ControllerV1) DataGenGenerateLearningByClasses(ctx context.Context, req *api.DataGenGenerateLearningByClassesReq) (res *api.DataGenGenerateLearningByClassesRes, err error) {
	return service.DataGen().GenerateLearningByClasses(ctx, req.ClassIds, req.StartDate, req.EndDate, req.CleanupExisting, req.CleanupBefore)
}
