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
