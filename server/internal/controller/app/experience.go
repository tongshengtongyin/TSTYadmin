package app

import (
	"context"

	api "xygo/api/app"
	"xygo/internal/service"
)

func (c *ControllerV1) ExperienceScenes(ctx context.Context, req *api.ExperienceScenesReq) (res *api.ExperienceScenesRes, err error) {
	list, err := service.AppExperience().GetScenes(ctx)
	if err != nil {
		return nil, err
	}
	return &api.ExperienceScenesRes{List: list}, nil
}

func (c *ControllerV1) ExperienceVerify(ctx context.Context, req *api.ExperienceVerifyReq) (res *api.ExperienceVerifyRes, err error) {
	return service.AppExperience().Verify(ctx)
}
