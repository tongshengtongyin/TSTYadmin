package app

import (
	"context"

	api "xygo/api/app"
	"xygo/internal/service"
)

func (c *ControllerV1) ChildProfile(ctx context.Context, req *api.ChildProfileReq) (res *api.ChildProfileRes, err error) {
	return service.AppChild().GetProfile(ctx)
}

func (c *ControllerV1) UpdateChildProfile(ctx context.Context, req *api.UpdateChildProfileReq) (res *api.UpdateChildProfileRes, err error) {
	return service.AppChild().UpdateProfile(ctx, req.Nickname)
}

func (c *ControllerV1) ClassRanking(ctx context.Context, req *api.ClassRankingReq) (res *api.ClassRankingRes, err error) {
	return service.AppChild().GetClassRanking(ctx)
}
