package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) DataScreenOverview(ctx context.Context, req *api.DataScreenOverviewReq) (res *api.DataScreenOverviewRes, err error) {
	return service.DataScreen().GetOverview(ctx)
}

func (c *ControllerV1) DataScreenRegionRank(ctx context.Context, req *api.DataScreenRegionRankReq) (res *api.DataScreenRegionRankRes, err error) {
	return service.DataScreen().GetRegionRank(ctx, req.DeptType)
}

func (c *ControllerV1) DataScreenSchoolRank(ctx context.Context, req *api.DataScreenSchoolRankReq) (res *api.DataScreenSchoolRankRes, err error) {
	return service.DataScreen().GetSchoolRank(ctx, req.DeptId)
}
