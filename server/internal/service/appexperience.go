package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppExperience interface {
		GetScenes(ctx context.Context) ([]api.ExperienceSceneItem, error)
		Verify(ctx context.Context) (*api.ExperienceVerifyRes, error)
	}
)

var (
	localAppExperience IAppExperience
)

func AppExperience() IAppExperience {
	if localAppExperience == nil {
		panic("implement not found for interface IAppExperience, forgot register?")
	}
	return localAppExperience
}

func RegisterAppExperience(i IAppExperience) {
	localAppExperience = i
}
