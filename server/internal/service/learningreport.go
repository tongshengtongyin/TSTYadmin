package service

import (
	"context"

	api "xygo/api/admin"
)

type (
	ILearningReport interface {
		GetChildReport(ctx context.Context, childId uint64) (*api.LearningReportRes, error)
		GetClassReport(ctx context.Context, classDeptId uint64) (*api.ClassLearningReportRes, error)
		GetSchoolReport(ctx context.Context, schoolDeptId uint64) (*api.SchoolLearningReportRes, error)
		GetClassKpi(ctx context.Context, classId uint64, beginTime, endTime string) (*api.ReportClassKpiRes, error)
		GetClassScoreBuckets(ctx context.Context, classId uint64) (*api.ReportClassScoreBucketsRes, error)
		GetClassScoreTrend(ctx context.Context, classId uint64, beginTime, endTime string) (*api.ReportClassScoreTrendRes, error)
		GetClassRadar(ctx context.Context, classId uint64) (*api.ReportClassRadarRes, error)
		GetClassContentTypeCompare(ctx context.Context, classId uint64) (*api.ReportClassContentTypeCompareRes, error)
		GetChildDaily(ctx context.Context, classId, childId uint64, beginDate, endDate string) (*api.ReportChildDailyRes, error)
		GetChildDiagnosis(ctx context.Context, classId, childId uint64, beginTime, endTime string) (*api.ReportChildDiagnosisRes, error)
		GetChildWeakContents(ctx context.Context, classId, childId uint64) (*api.ReportChildWeakContentsRes, error)
	}
)

var (
	localLearningReport ILearningReport
)

func LearningReport() ILearningReport {
	if localLearningReport == nil {
		panic("implement not found for interface ILearningReport, forgot register?")
	}
	return localLearningReport
}

func RegisterLearningReport(i ILearningReport) {
	localLearningReport = i
}
