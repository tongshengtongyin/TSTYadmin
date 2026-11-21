package session

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	api "xygo/api/admin"
	"xygo/internal/consts"
	"xygo/internal/library/contexts"
	"xygo/internal/service"
)

type sSession struct{}

func init() {
	service.RegisterSession(New())
}

func New() *sSession {
	return &sSession{}
}

func (s *sSession) Kick(ctx context.Context, userId uint64, userType, deviceId string) (*api.SessionKickRes, error) {
	user := contexts.GetUser(ctx)
	if user == nil {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "未登录")
	}
	if !consts.IsSuperRole(user.RoleKey) {
		return nil, gerror.NewCode(consts.CodeNotSuperAdmin, "仅超级管理员可使用此功能")
	}

	result, err := g.DB().Model("xy_device_login").Ctx(ctx).
		Where("user_id", userId).
		Where("user_type", userType).
		Where("device_id", deviceId).
		Update(g.Map{"status": "revoked"})
	if err != nil {
		return nil, err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "设备会话不存在")
	}

	return &api.SessionKickRes{Success: true}, nil
}
