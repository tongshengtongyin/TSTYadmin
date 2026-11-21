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

func (c *ControllerV1) ReportClassKpi(ctx context.Context, req *api.ReportClassKpiReq) (res *api.ReportClassKpiRes, err error) {
	return service.LearningReport().GetClassKpi(ctx, req.ClassId, req.BeginTime, req.EndTime)
}

func (c *ControllerV1) ReportClassScoreBuckets(ctx context.Context, req *api.ReportClassScoreBucketsReq) (res *api.ReportClassScoreBucketsRes, err error) {
	return service.LearningReport().GetClassScoreBuckets(ctx, req.ClassId)
}

func (c *ControllerV1) ReportClassScoreTrend(ctx context.Context, req *api.ReportClassScoreTrendReq) (res *api.ReportClassScoreTrendRes, err error) {
	return service.LearningReport().GetClassScoreTrend(ctx, req.ClassId, req.BeginTime, req.EndTime)
}

func (c *ControllerV1) ReportClassRadar(ctx context.Context, req *api.ReportClassRadarReq) (res *api.ReportClassRadarRes, err error) {
	return service.LearningReport().GetClassRadar(ctx, req.ClassId)
}

func (c *ControllerV1) ReportClassContentTypeCompare(ctx context.Context, req *api.ReportClassContentTypeCompareReq) (res *api.ReportClassContentTypeCompareRes, err error) {
	return service.LearningReport().GetClassContentTypeCompare(ctx, req.ClassId)
}

func (c *ControllerV1) ReportChildDaily(ctx context.Context, req *api.ReportChildDailyReq) (res *api.ReportChildDailyRes, err error) {
	return service.LearningReport().GetChildDaily(ctx, req.ClassId, req.ChildId, req.BeginDate, req.EndDate)
}

func (c *ControllerV1) ReportChildDiagnosis(ctx context.Context, req *api.ReportChildDiagnosisReq) (res *api.ReportChildDiagnosisRes, err error) {
	return service.LearningReport().GetChildDiagnosis(ctx, req.ClassId, req.ChildId, req.BeginTime, req.EndTime)
}

func (c *ControllerV1) ReportChildWeakContents(ctx context.Context, req *api.ReportChildWeakContentsReq) (res *api.ReportChildWeakContentsRes, err error) {
	return service.LearningReport().GetChildWeakContents(ctx, req.ClassId, req.ChildId)
}
