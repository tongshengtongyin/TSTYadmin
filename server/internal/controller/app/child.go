package app

import (
	"context"

	api "xygo/api/app"
	"xygo/internal/service"
)

func (c *ControllerV1) ChildProfile(ctx context.Context, req *api.ChildProfileReq) (res *api.ChildProfileRes, err error) {
	return service.AppChild().GetProfile(ctx, req.ChildId)
}
