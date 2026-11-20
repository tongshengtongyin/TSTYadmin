package app

import (
	"context"

	api "xygo/api/app"
	"xygo/internal/service"
)

func (c *ControllerV1) SendCode(ctx context.Context, req *api.SendCodeReq) (res *api.SendCodeRes, err error) {
	err = service.AppAuth().SendCode(ctx, req.Phone)
	if err != nil {
		return nil, err
	}
	return &api.SendCodeRes{Success: true}, nil
}

func (c *ControllerV1) LoginByCode(ctx context.Context, req *api.LoginByCodeReq) (res *api.LoginRes, err error) {
	return service.AppAuth().LoginByCode(ctx, req.Phone, req.Code)
}

func (c *ControllerV1) LoginByPassword(ctx context.Context, req *api.LoginByPasswordReq) (res *api.LoginRes, err error) {
	return service.AppAuth().LoginByPassword(ctx, req.Phone, req.Password)
}

func (c *ControllerV1) Refresh(ctx context.Context, req *api.RefreshReq) (res *api.RefreshRes, err error) {
	return service.AppAuth().Refresh(ctx, req.RefreshToken)
}
