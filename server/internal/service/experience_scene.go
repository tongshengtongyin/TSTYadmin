package service

import (
	"context"

	api "xygo/api/admin"
)

type (
	IExperienceScene interface {
		List(ctx context.Context, in *api.ExperienceSceneListReq) (*api.ExperienceSceneListRes, error)
		Detail(ctx context.Context, id uint64) (*api.ExperienceSceneDetailRes, error)
		Save(ctx context.Context, in *api.ExperienceSceneSaveReq) (uint64, error)
		Delete(ctx context.Context, id uint64) error
	}
)

var (
	localExperienceScene IExperienceScene
)

func ExperienceScene() IExperienceScene {
	if localExperienceScene == nil {
		panic("implement not found for interface IExperienceScene, forgot register?")
	}
	return localExperienceScene
}

func RegisterExperienceScene(i IExperienceScene) {
	localExperienceScene = i
}
