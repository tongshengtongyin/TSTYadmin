package service

import (
	"context"
)

type IEducationStats interface {
	GetStats(ctx context.Context) (stats interface{}, err error)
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
