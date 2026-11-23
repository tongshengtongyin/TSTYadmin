package app

import (
	"context"

	api "xygo/api/app"
	"xygo/internal/service"
)

func (c *ControllerV1) ChildLoginByPassword(ctx context.Context, req *api.ChildLoginPasswordReq) (res *api.ChildLoginPasswordRes, err error) {
	return service.AppAuth().ChildLoginByPassword(ctx, req.Username, req.Password, req.DeviceId, req.DeviceType)
}

func (c *ControllerV1) ParentLogin(ctx context.Context, req *api.ParentLoginReq) (res *api.ParentLoginRes, err error) {
	return service.AppAuth().ParentLogin(ctx, req.Password)
}

func (c *ControllerV1) RefreshToken(ctx context.Context, req *api.RefreshTokenReq) (res *api.RefreshTokenRes, err error) {
	return service.AppAuth().RefreshToken(ctx, req.RefreshToken, req.DeviceId)
}

func (c *ControllerV1) Logout(ctx context.Context, req *api.LogoutReq) (res *api.LogoutRes, err error) {
	return service.AppAuth().Logout(ctx, req.DeviceId)
}

func (c *ControllerV1) VerifyToken(ctx context.Context, req *api.VerifyTokenReq) (res *api.VerifyTokenRes, err error) {
	return service.AppAuth().VerifyToken(ctx)
}

func (c *ControllerV1) ChangePassword(ctx context.Context, req *api.ChangePasswordReq) (res *api.ChangePasswordRes, err error) {
	return service.AppAuth().ChangePassword(ctx, req.OldPassword, req.NewPassword, req.ConfirmPassword)
}

func (c *ControllerV1) ParentChangePassword(ctx context.Context, req *api.ParentChangePasswordReq) (res *api.ParentChangePasswordRes, err error) {
	return service.AppAuth().ParentChangePassword(ctx, req.OldPassword, req.NewPassword, req.ConfirmPassword)
}

func (c *ControllerV1) AccountStatus(ctx context.Context, req *api.AccountStatusReq) (res *api.AccountStatusRes, err error) {
	deviceId := ""
	return service.AppAuth().GetAccountStatus(ctx, deviceId)
}

func (c *ControllerV1) Register(ctx context.Context, req *api.RegisterReq) (res *api.RegisterRes, err error) {
	return service.AppAuth().Register(ctx, req.LicenseCode, req.Username, req.Password, req.ConfirmPassword, req.FullName, req.Nickname, req.Gender, req.BirthDate)
}
