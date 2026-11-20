package crons

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	cronlib "xygo/internal/library/cron"
)

func init() {
	cronlib.Register(&ScreenCacheTask{})
}

type ScreenCacheTask struct{}

func (t *ScreenCacheTask) GetName() string { return "screen_cache" }

func (t *ScreenCacheTask) Execute(ctx context.Context, params []string) (string, error) {
	g.Log().Infof(ctx, "[screen_cache] 开始刷新数据大屏缓存")

	keys, err := g.Redis().Keys(ctx, "data_screen:*")
	if err != nil {
		return "", fmt.Errorf("查询缓存键失败: %v", err)
	}

	if len(keys) == 0 {
		output := fmt.Sprintf("[%s] 数据大屏缓存刷新完成: 无缓存键需要清理",
			time.Now().Format("2006-01-02 15:04:05"))
		g.Log().Infof(ctx, "[screen_cache] %s", output)
		return output, nil
	}

	deletedCount := 0
	for _, key := range keys {
		_, err := g.Redis().Del(ctx, key)
		if err == nil {
			deletedCount++
		}
	}

	output := fmt.Sprintf("[%s] 数据大屏缓存刷新完成: 清理 %d 个缓存键",
		time.Now().Format("2006-01-02 15:04:05"), deletedCount)
	g.Log().Infof(ctx, "[screen_cache] %s", output)
	return output, nil
}
