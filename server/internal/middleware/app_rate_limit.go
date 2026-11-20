package middleware

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"

	"xygo/internal/consts"
	"xygo/internal/library/contexts"
)

const appRateLimitPrefix = "xygo:app:rate:"
const appRateLimitWindow = 60 // 60秒窗口
const appRateLimitMax = 60    // 60次/分钟

// AppRateLimit APP端频率限制中间件
func AppRateLimit(r *ghttp.Request) {
	ctx := r.Context()

	appUserId := contexts.GetDataUint64(ctx, "appUserId")
	if appUserId == 0 {
		r.Middleware.Next()
		return
	}

	key := appRateLimitPrefix + gconv.String(appUserId)
	count, err := g.Redis().Get(ctx, key)
	if err == nil && count != nil && count.Int() >= appRateLimitMax {
		r.SetError(gerror.NewCode(consts.CodeTooManyRequests, "请求过于频繁，请稍后再试"))
		return
	}

	// 增加计数
	_, _ = g.Redis().Incr(ctx, key)
	_, _ = g.Redis().Expire(ctx, key, int64(appRateLimitWindow))

	r.Middleware.Next()
}
