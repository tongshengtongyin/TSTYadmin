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

func (c *ControllerV1) DataScreenPie(ctx context.Context, req *api.DataScreenPieReq) (res *api.DataScreenPieRes, err error) {
	return service.DataScreen().GetPie(ctx)
}

func (c *ControllerV1) DataScreenLine(ctx context.Context, req *api.DataScreenLineReq) (res *api.DataScreenLineRes, err error) {
	days := req.Days
	if days == 0 {
		days = 7
	}
	return service.DataScreen().GetLine(ctx, days)
}

func (c *ControllerV1) DataScreenRadar(ctx context.Context, req *api.DataScreenRadarReq) (res *api.DataScreenRadarRes, err error) {
	return service.DataScreen().GetRadar(ctx)
}

func (c *ControllerV1) DataScreenBoxplot(ctx context.Context, req *api.DataScreenBoxplotReq) (res *api.DataScreenBoxplotRes, err error) {
	return service.DataScreen().GetBoxplot(ctx)
}

func (c *ControllerV1) DataScreenMap(ctx context.Context, req *api.DataScreenMapReq) (res *api.DataScreenMapRes, err error) {
	return service.DataScreen().GetMap(ctx)
}

func (c *ControllerV1) DataScreenHeatmap(ctx context.Context, req *api.DataScreenHeatmapReq) (res *api.DataScreenHeatmapRes, err error) {
	days := req.Days
	if days == 0 {
		days = 7
	}
	return service.DataScreen().GetHeatmap(ctx, days)
}

func (c *ControllerV1) DataScreenFunnel(ctx context.Context, req *api.DataScreenFunnelReq) (res *api.DataScreenFunnelRes, err error) {
	return service.DataScreen().GetFunnel(ctx)
}

func (c *ControllerV1) DataScreenSankey(ctx context.Context, req *api.DataScreenSankeyReq) (res *api.DataScreenSankeyRes, err error) {
	return service.DataScreen().GetSankey(ctx)
}

func (c *ControllerV1) DataScreenBar(ctx context.Context, req *api.DataScreenBarReq) (res *api.DataScreenBarRes, err error) {
	days := req.Days
	if days == 0 {
		days = 7
	}
	return service.DataScreen().GetBar(ctx, days)
}

func (c *ControllerV1) DataScreenScatter(ctx context.Context, req *api.DataScreenScatterReq) (res *api.DataScreenScatterRes, err error) {
	return service.DataScreen().GetScatter(ctx)
}

func (c *ControllerV1) DataScreenGauge(ctx context.Context, req *api.DataScreenGaugeReq) (res *api.DataScreenGaugeRes, err error) {
	return service.DataScreen().GetGauge(ctx)
}

func (c *ControllerV1) DataScreenProgress(ctx context.Context, req *api.DataScreenProgressReq) (res *api.DataScreenProgressRes, err error) {
	return service.DataScreen().GetProgress(ctx)
}

func (c *ControllerV1) DataScreenTree(ctx context.Context, req *api.DataScreenTreeReq) (res *api.DataScreenTreeRes, err error) {
	return service.DataScreen().GetTree(ctx)
}
