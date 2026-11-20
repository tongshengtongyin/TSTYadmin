package app

import (
	"context"

	api "xygo/api/app"
	"xygo/internal/service"
)

func (c *ControllerV1) BindChild(ctx context.Context, req *api.BindChildReq) (res *api.BindChildRes, err error) {
	err = service.AppParent().BindChild(ctx, req.ChildId, req.Relationship)
	if err != nil {
		return nil, err
	}
	return &api.BindChildRes{Success: true}, nil
}

func (c *ControllerV1) ParentInfo(ctx context.Context, req *api.ParentInfoReq) (res *api.ParentInfoRes, err error) {
	return service.AppParent().GetInfo(ctx)
}
