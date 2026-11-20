package service

import (
	"context"

	api "xygo/api/admin"
)

type (
	IDashboard interface {
		GetIndex(ctx context.Context) (*api.DashboardIndexRes, error)
	}
)

var (
	localDashboard IDashboard
)

func Dashboard() IDashboard {
	if localDashboard == nil {
		panic("implement not found for interface IDashboard, forgot register?")
	}
	return localDashboard
}

func RegisterDashboard(i IDashboard) {
	localDashboard = i
}
