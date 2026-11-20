package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) LearningProgressList(ctx context.Context, req *api.LearningProgressListReq) (res *api.LearningProgressListRes, err error) {
	return service.LearningProgress().List(ctx, req.ChildId, req.UnitId, req.LevelId, req.Page, req.PageSize)
}

func (c *ControllerV1) LearningReport(ctx context.Context, req *api.LearningReportReq) (res *api.LearningReportRes, err error) {
	return service.LearningReport().GetChildReport(ctx, req.ChildId)
}

func (c *ControllerV1) ClassLearningReport(ctx context.Context, req *api.ClassLearningReportReq) (res *api.ClassLearningReportRes, err error) {
	return service.LearningReport().GetClassReport(ctx, req.ClassDeptId)
}

func (c *ControllerV1) SchoolLearningReport(ctx context.Context, req *api.SchoolLearningReportReq) (res *api.SchoolLearningReportRes, err error) {
	return service.LearningReport().GetSchoolReport(ctx, req.SchoolDeptId)
}
