package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"

	"xygo/internal/consts"
	"xygo/internal/library/contexts"
	"xygo/internal/logic/appauth"
)

var appAuthWhitelist = []string{
	"/api/v1/auth/child/login-password",
	"/api/v1/auth/parent/login",
	"/api/v1/auth/refresh",
	"/api/v1/auth/register",
	"/api/v1/admin/ip-blacklist",
}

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

	if appauth.IsTokenBlacklisted(ctx, tokenStr) {
		r.SetError(gerror.NewCode(consts.CodeNotAuthorized, "认证令牌无效或已过期"))
		return
	}

	claims, err := appauth.ParseAppToken(ctx, tokenStr)
	if err != nil {
		r.SetError(gerror.NewCode(consts.CodeNotAuthorized, "认证令牌无效或已过期"))
		return
	}

	userId := gconv.Uint64(claims.UserId)
	if claims.UserType == "child" {
		contexts.SetData(ctx, "appUserType", "child")
		contexts.SetData(ctx, "appUserId", userId)
		contexts.SetData(ctx, "appChildId", userId)
	} else if claims.UserType == "parent" {
		contexts.SetData(ctx, "appUserType", "parent")
		contexts.SetData(ctx, "appUserId", userId)
		contexts.SetData(ctx, "appParentId", userId)
	}

	contexts.SetData(ctx, "appToken", tokenStr)

	r.Middleware.Next()
}
