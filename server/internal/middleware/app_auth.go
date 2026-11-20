package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
)

const appTokenPrefix = "xygo:app:token:"

var appAuthWhitelist = []string{
	"/app/auth/send-code",
	"/app/auth/login",
	"/app/auth/login-password",
	"/app/auth/refresh",
}

// AppAuth APP端独立认证中间件
func AppAuth(r *ghttp.Request) {
	path := r.URL.Path
	for _, p := range appAuthWhitelist {
		if path == p {
			r.Middleware.Next()
			return
		}
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		r.SetError(gerror.NewCode(consts.CodeNotAuthorized, "未提供认证令牌"))
		return
	}

	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenStr == "" {
		r.SetError(gerror.NewCode(consts.CodeNotAuthorized, "认证令牌为空"))
		return
	}

	ctx := r.Context()

	userIdStr, err := g.Redis().Get(ctx, appTokenPrefix+tokenStr)
	if err != nil || userIdStr == nil || userIdStr.String() == "" {
		r.SetError(gerror.NewCode(consts.CodeNotAuthorized, "认证令牌无效或已过期"))
		return
	}

	userId := userIdStr.Uint64()

	var parent *entity.Parent
	if err := dao.Parent.Ctx(ctx).Where("user_id", userId).Scan(&parent); err != nil {
		r.SetError(gerror.NewCode(consts.CodeNotAuthorized, "用户信息查询失败"))
		return
	}

	if parent == nil {
		var child *entity.Child
		if err := dao.Child.Ctx(ctx).Where("user_id", userId).Scan(&child); err != nil {
			r.SetError(gerror.NewCode(consts.CodeNotAuthorized, "用户信息查询失败"))
			return
		}
		if child == nil {
			r.SetError(gerror.NewCode(consts.CodeNotAuthorized, "用户不存在"))
			return
		}

		contexts.SetData(ctx, "appUserType", "child")
		contexts.SetData(ctx, "appUserId", child.Id)
		contexts.SetData(ctx, "appChildId", child.Id)
	} else {
		contexts.SetData(ctx, "appUserType", "parent")
		contexts.SetData(ctx, "appUserId", parent.Id)
		contexts.SetData(ctx, "appParentId", parent.Id)
	}

	contexts.SetData(ctx, "appToken", tokenStr)

	r.Middleware.Next()
}
