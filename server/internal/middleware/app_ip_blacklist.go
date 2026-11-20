package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	"xygo/internal/consts"
	"xygo/internal/logic/appipblacklist"
)

func AppIpBlacklist(r *ghttp.Request) {
	ip := getClientIP(r)
	if ip != "" && appipblacklist.GetInstance().IsBlacklisted(r.Context(), ip) {
		r.Response.WriteStatusExit(403, ghttp.DefaultHandlerResponse{
			Code:    consts.CodeIpBlocked.Code(),
			Message: "访问已被限制",
		})
		return
	}
	r.Middleware.Next()
}

func getClientIP(r *ghttp.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}
	return r.RemoteAddr
}
