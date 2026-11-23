package service

import (
	"context"

	api "xygo/api/admin"
)

type IEducationStats interface {
	GetStats(ctx context.Context) (res *api.EducationStatsRes, err error)
}

var educationStatsService IEducationStats

func RegisterEducationStats(i IEducationStats) {
	educationStatsService = i
}

func EducationStats() IEducationStats {
	if educationStatsService == nil {
		panic("educationStats service not registered")
	}
	return educationStatsService
}
