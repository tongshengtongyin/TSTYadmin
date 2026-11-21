package service

import (
	"context"

	api "xygo/api/admin"
)

type (
	IDataGen interface {
		GenerateLearning(ctx context.Context) (*api.DataGenGenerateLearningRes, error)
		GenerateLearningPatch(ctx context.Context, childIds []uint64) (*api.DataGenGenerateLearningPatchRes, error)
		GenerateLearningByClasses(ctx context.Context, classIds []uint64, startDate, endDate string, cleanupExisting bool, cleanupBefore string) (*api.DataGenGenerateLearningByClassesRes, error)
	}
)

var (
	localDataGen IDataGen
)

func DataGen() IDataGen {
	if localDataGen == nil {
		panic("implement not found for interface IDataGen, forgot register?")
	}
	return localDataGen
}

func RegisterDataGen(i IDataGen) {
	localDataGen = i
}
