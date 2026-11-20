package service

import (
	"context"

	api "xygo/api/app"
)

type (
	IAppIpBlacklist interface {
		GetAllBlacklistedIps(ctx context.Context) (*api.IpBlacklistListRes, error)
		GetBlacklistDetail(ctx context.Context, ip string) (*api.IpBlacklistDetailRes, error)
		AddToBlacklist(ctx context.Context, ip string, reason string) (*api.IpBlacklistAddRes, error)
		RemoveFromBlacklist(ctx context.Context, ip string) (*api.IpBlacklistRemoveRes, error)
	}
)

var (
	localAppIpBlacklist IAppIpBlacklist
)

func AppIpBlacklist() IAppIpBlacklist {
	if localAppIpBlacklist == nil {
		panic("implement not found for interface IAppIpBlacklist, forgot register?")
	}
	return localAppIpBlacklist
}

func RegisterAppIpBlacklist(i IAppIpBlacklist) {
	localAppIpBlacklist = i
}
