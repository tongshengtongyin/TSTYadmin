package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppAuth interface {
		SendCode(ctx context.Context, phone string) error
		LoginByCode(ctx context.Context, phone string, code string) (*api.LoginRes, error)
		LoginByPassword(ctx context.Context, phone string, password string) (*api.LoginRes, error)
		Refresh(ctx context.Context, refreshToken string) (*api.RefreshRes, error)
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
