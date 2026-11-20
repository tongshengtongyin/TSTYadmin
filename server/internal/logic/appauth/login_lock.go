package appauth

import (
	"context"
	"fmt"

	"xygo/utility/cache"
)

const (
	loginFailPrefix = "xygo:app:login:fail:"
)

func checkLoginLock(ctx context.Context, username string) (locked bool, reason string) {
	fcm := cache.GetFallbackInstance()
	key := loginFailPrefix + username
	countStr, ok := fcm.Get(ctx, key)
	if !ok {
		return false, ""
	}
	var count int64
	fmt.Sscanf(countStr, "%d", &count)
	if count >= 20 {
		return true, "密码错误次数过多，请24小时后再试"
	}
	if count >= 10 {
		return true, "密码错误次数过多，请1小时后再试"
	}
	if count >= 5 {
		return true, "密码错误次数过多，请10分钟后再试"
	}
	return false, ""
}

func recordLoginFailure(ctx context.Context, username string) {
	fcm := cache.GetFallbackInstance()
	key := loginFailPrefix + username
	count, _ := fcm.Increment(ctx, key)
	if count == 1 {
		fcm.Expire(ctx, key, 600)
	}
	if count >= 20 {
		fcm.Expire(ctx, key, 86400)
	} else if count >= 10 {
		fcm.Expire(ctx, key, 3600)
	} else if count >= 5 {
		fcm.Expire(ctx, key, 600)
	}
}

func clearLoginFailure(ctx context.Context, username string) {
	fcm := cache.GetFallbackInstance()
	key := loginFailPrefix + username
	fcm.Delete(ctx, key)
}
