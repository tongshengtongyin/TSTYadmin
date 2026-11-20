package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) ExperienceSceneList(ctx context.Context, req *api.ExperienceSceneListReq) (res *api.ExperienceSceneListRes, err error) {
	return service.ExperienceScene().List(ctx, req)
}

func (c *ControllerV1) ExperienceSceneDetail(ctx context.Context, req *api.ExperienceSceneDetailReq) (res *api.ExperienceSceneDetailRes, err error) {
	return service.ExperienceScene().Detail(ctx, req.Id)
}

func (c *ControllerV1) ExperienceSceneSave(ctx context.Context, req *api.ExperienceSceneSaveReq) (res *api.ExperienceSceneSaveRes, err error) {
	id, err := service.ExperienceScene().Save(ctx, req)
	if err != nil {
		return nil, err
	}
	return &api.ExperienceSceneSaveRes{Id: id}, nil
}

func (c *ControllerV1) ExperienceSceneDelete(ctx context.Context, req *api.ExperienceSceneDeleteReq) (res *api.ExperienceSceneDeleteRes, err error) {
	err = service.ExperienceScene().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.ExperienceSceneDeleteRes{}, nil
}
