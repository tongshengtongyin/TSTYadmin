package crons

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	cronlib "xygo/internal/library/cron"
	"xygo/internal/dao"
	"xygo/internal/model/entity"
)

func init() {
	cronlib.Register(&DailySummaryTask{})
}

type DailySummaryTask struct{}

func (t *DailySummaryTask) GetName() string { return "daily_summary" }

func (t *DailySummaryTask) Execute(ctx context.Context, params []string) (string, error) {
	yesterday := gtime.Now().AddDate(0, 0, -1).Format("Y-m-d")
	g.Log().Infof(ctx, "[daily_summary] 开始汇总 %s 的学习数据", yesterday)

	var children []*entity.Child
	err := dao.Child.Ctx(ctx).Where("status", 1).Scan(&children)
	if err != nil {
		return "", fmt.Errorf("查询幼儿列表失败: %v", err)
	}

	totalRecords := 0
	for _, child := range children {
		var progresses []*entity.LearningProgress
		err = dao.LearningProgress.Ctx(ctx).
			Where("child_id", child.Id).
			Where("completed_time >=", gtime.NewFromStr(yesterday+" 00:00:00").Unix()).
			Where("completed_time <=", gtime.NewFromStr(yesterday+" 23:59:59").Unix()).
			Scan(&progresses)
		if err != nil {
			g.Log().Warningf(ctx, "[daily_summary] 查询幼儿 %d 进度失败: %v", child.Id, err)
			continue
		}

		if len(progresses) == 0 {
			continue
		}

		lessonCount := len(progresses)
		totalStars := 0
		totalScore := 0
		totalDuration := 0

		for _, p := range progresses {
			totalStars += p.Stars
			totalScore += p.Score
			totalDuration += p.DurationSeconds
		}

		avgScore := float64(totalScore) / float64(lessonCount)
		totalMinutes := totalDuration / 60

		classDeptId := child.ClassDeptId
		schoolDeptId := child.SchoolDeptId

		existingCount, _ := dao.DailyLearningSummary.Ctx(ctx).
			Where("child_id", child.Id).
			Where("summary_date", yesterday).
			Count()

		if existingCount > 0 {
			_, _ = dao.DailyLearningSummary.Ctx(ctx).
				Data(g.Map{
					"lesson_count":  lessonCount,
					"total_minutes": totalMinutes,
					"avg_score":     avgScore,
					"total_stars":   totalStars,
				}).
				Where("child_id", child.Id).
				Where("summary_date", yesterday).
				Update()
		} else {
			_, _ = dao.DailyLearningSummary.Ctx(ctx).Data(g.Map{
				"child_id":      child.Id,
				"class_dept_id": classDeptId,
				"school_dept_id": schoolDeptId,
				"summary_date":  yesterday,
				"lesson_count":  lessonCount,
				"total_minutes": totalMinutes,
				"avg_score":     avgScore,
				"total_stars":   totalStars,
				"create_time":   time.Now().Unix(),
			}).Insert()
		}

		totalRecords++
	}

	output := fmt.Sprintf("[%s] 汇总完成: %s, 处理幼儿 %d 名，生成记录 %d 条",
		time.Now().Format("2006-01-02 15:04:05"), yesterday, len(children), totalRecords)
	g.Log().Infof(ctx, "[daily_summary] %s", output)
	return output, nil
}
