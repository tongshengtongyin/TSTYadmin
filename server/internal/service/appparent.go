package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppParent interface {
		GetReportOverview(ctx context.Context, period string) (*api.ReportOverviewRes, error)
		GetParentProfile(ctx context.Context) (*api.ParentProfileRes, error)
	}
)

var (
	localAppParent IAppParent
)

func AppParent() IAppParent {
	if localAppParent == nil {
		panic("implement not found for interface IAppParent, forgot register?")
	}
	return localAppParent
}

func RegisterAppParent(i IAppParent) {
	localAppParent = i
}
