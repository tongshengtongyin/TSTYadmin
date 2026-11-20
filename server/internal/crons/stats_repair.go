package crons

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	cronlib "xygo/internal/library/cron"
)

func init() {
	cronlib.Register(&StatsRepairTask{})
}

type StatsRepairTask struct{}

func (t *StatsRepairTask) GetName() string { return "stats_repair" }

func (t *StatsRepairTask) Execute(ctx context.Context, params []string) (string, error) {
	g.Log().Infof(ctx, "[stats_repair] 开始统计数据一致性校验")

	db := g.DB()
	repairedCount := 0

	var children []struct {
		Id uint64 `json:"id"`
	}
	err := db.Model("xy_child").Where("status", 1).Fields("id").Scan(&children)
	if err != nil {
		return "", fmt.Errorf("查询幼儿列表失败: %v", err)
	}

	for _, child := range children {
		var stats struct {
			TotalLessons int `json:"totalLessons"`
			TotalStars   int `json:"totalStars"`
		}
		_ = db.Model("xy_child_learning_stats").Where("child_id", child.Id).Scan(&stats)

		var actualProgress struct {
			LessonCount int `json:"lessonCount"`
			TotalStars  int `json:"totalStars"`
		}
		_ = db.Model("xy_learning_progress").
			Where("child_id", child.Id).
			Fields("COUNT(*) as lessonCount, COALESCE(SUM(stars),0) as totalStars").
			Scan(&actualProgress)

		if stats.TotalLessons != actualProgress.LessonCount || stats.TotalStars != actualProgress.TotalStars {
			_, err := db.Model("xy_child_learning_stats").
				Data(g.Map{
					"total_lessons": actualProgress.LessonCount,
					"total_stars":   actualProgress.TotalStars,
					"update_time":   time.Now().Unix(),
				}).
				Where("child_id", child.Id).
				Update()
			if err == nil {
				repairedCount++
			}
		}
	}

	var classDeptIds []uint64
	_ = db.Model("xy_class_info").Where("status", 1).Fields("dept_id").Scan(&classDeptIds)

	for _, deptId := range classDeptIds {
		var classInfo struct {
			CurrentStudents int `json:"currentStudents"`
		}
		_ = db.Model("xy_class_info").Where("dept_id", deptId).Scan(&classInfo)

		actualCount, _ := db.Model("xy_child").Where("class_dept_id", deptId).Where("status", 1).Count()

		if classInfo.CurrentStudents != actualCount {
			_, _ = db.Model("xy_class_info").
				Data(g.Map{"current_students": actualCount}).
				Where("dept_id", deptId).
				Update()
			repairedCount++
		}
	}

	output := fmt.Sprintf("[%s] 统计数据一致性校验完成: 检查幼儿 %d 名，修复 %d 条不一致数据",
		time.Now().Format("2006-01-02 15:04:05"), len(children), repairedCount)
	g.Log().Infof(ctx, "[stats_repair] %s", output)
	return output, nil
}
