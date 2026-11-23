package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppAuth interface {
		ChildLoginByPassword(ctx context.Context, username, password, deviceId, deviceType string) (*api.ChildLoginPasswordRes, error)
		ParentLogin(ctx context.Context, password string) (*api.ParentLoginRes, error)
		RefreshToken(ctx context.Context, refreshToken, deviceId string) (*api.RefreshTokenRes, error)
		Logout(ctx context.Context, deviceId string) (*api.LogoutRes, error)
		VerifyToken(ctx context.Context) (*api.VerifyTokenRes, error)
		ChangePassword(ctx context.Context, oldPassword, newPassword, confirmPassword string) (*api.ChangePasswordRes, error)
		ParentChangePassword(ctx context.Context, oldPassword, newPassword, confirmPassword string) (*api.ParentChangePasswordRes, error)
		GetAccountStatus(ctx context.Context, deviceId string) (*api.AccountStatusRes, error)
		Register(ctx context.Context, licenseCode, username, password, confirmPassword, fullName, nickname string, gender int, birthDate string) (*api.RegisterRes, error)
	}
)

var (
	localAppAuth IAppAuth
)

func AppAuth() IAppAuth {
	if localAppAuth == nil {
		panic("implement not found for interface IAppAuth, forgot register?")
	}
	return localAppAuth
}

func RegisterAppAuth(i IAppAuth) {
	localAppAuth = i
}
