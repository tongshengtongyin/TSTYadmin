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
