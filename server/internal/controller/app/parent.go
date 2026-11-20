package app

import (
	"context"

	api "xygo/api/app"
	"xygo/internal/service"
)

func (c *ControllerV1) ReportOverview(ctx context.Context, req *api.ReportOverviewReq) (res *api.ReportOverviewRes, err error) {
	return service.AppParent().GetReportOverview(ctx, req.Period)
}

func (c *ControllerV1) ParentProfile(ctx context.Context, req *api.ParentProfileReq) (res *api.ParentProfileRes, err error) {
	return service.AppParent().GetParentProfile(ctx)
}
