package service

import (
	"context"

	api "xygo/api/admin"
)

type (
	IDataScreen interface {
		GetOverview(ctx context.Context) (*api.DataScreenOverviewRes, error)
		GetRegionRank(ctx context.Context, deptType int) (*api.DataScreenRegionRankRes, error)
		GetSchoolRank(ctx context.Context, deptId uint64) (*api.DataScreenSchoolRankRes, error)
		GetPie(ctx context.Context) (*api.DataScreenPieRes, error)
		GetLine(ctx context.Context, days int) (*api.DataScreenLineRes, error)
		GetRadar(ctx context.Context) (*api.DataScreenRadarRes, error)
		GetBoxplot(ctx context.Context) (*api.DataScreenBoxplotRes, error)
		GetMap(ctx context.Context) (*api.DataScreenMapRes, error)
		GetHeatmap(ctx context.Context, days int) (*api.DataScreenHeatmapRes, error)
		GetFunnel(ctx context.Context) (*api.DataScreenFunnelRes, error)
		GetSankey(ctx context.Context) (*api.DataScreenSankeyRes, error)
		GetBar(ctx context.Context, days int) (*api.DataScreenBarRes, error)
		GetScatter(ctx context.Context) (*api.DataScreenScatterRes, error)
		GetGauge(ctx context.Context) (*api.DataScreenGaugeRes, error)
		GetProgress(ctx context.Context) (*api.DataScreenProgressRes, error)
		GetTree(ctx context.Context) (*api.DataScreenTreeRes, error)
	}
)

var (
	localDataScreen IDataScreen
)

func DataScreen() IDataScreen {
	if localDataScreen == nil {
		panic("implement not found for interface IDataScreen, forgot register?")
	}
	return localDataScreen
}

func RegisterDataScreen(i IDataScreen) {
	localDataScreen = i
}
