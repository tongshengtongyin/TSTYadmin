package app

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	api "xygo/api/app"
	"xygo/internal/consts"
	"xygo/internal/logic/appipblacklist"
	"xygo/internal/service"
)

type sAppIpBlacklist struct{}

func init() {
	service.RegisterAppIpBlacklist(New())
}

func New() *sAppIpBlacklist {
	return &sAppIpBlacklist{}
}

func (s *sAppIpBlacklist) GetAllBlacklistedIps(ctx context.Context) (*api.IpBlacklistListRes, error) {
	entries := appipblacklist.GetInstance().GetAllBlacklistedIps(ctx)
	var items []api.IpBlacklistItem
	for _, e := range entries {
		items = append(items, api.IpBlacklistItem{
			Ip:       e.Ip,
			Reason:   e.Reason,
			BannedAt: e.BannedAt,
		})
	}
	if items == nil {
		items = []api.IpBlacklistItem{}
	}
	return &api.IpBlacklistListRes{List: items}, nil
}

func (s *sAppIpBlacklist) GetBlacklistDetail(ctx context.Context, ip string) (*api.IpBlacklistDetailRes, error) {
	entry, ok := appipblacklist.GetInstance().GetBlacklistDetail(ctx, ip)
	if !ok {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "该IP不在黑名单中")
	}
	return &api.IpBlacklistDetailRes{
		Ip:       entry.Ip,
		Reason:   entry.Reason,
		BannedAt: entry.BannedAt,
	}, nil
}

func (s *sAppIpBlacklist) AddToBlacklist(ctx context.Context, ip string, reason string) (*api.IpBlacklistAddRes, error) {
	appipblacklist.GetInstance().AddToBlacklist(ctx, ip, reason)
	return nil, nil
}

func (s *sAppIpBlacklist) RemoveFromBlacklist(ctx context.Context, ip string) (*api.IpBlacklistRemoveRes, error) {
	ok := appipblacklist.GetInstance().RemoveFromBlacklist(ctx, ip)
	if !ok {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "该IP不在黑名单中")
	}
	return nil, nil
}
