package appparent

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	api "xygo/api/app"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

type sAppParent struct{}

func init() {
	service.RegisterAppParent(New())
}

func New() *sAppParent {
	return &sAppParent{}
}

func getChildId(ctx context.Context) uint64 {
	childId := contexts.GetDataUint64(ctx, "appChildId")
	if childId > 0 {
		return childId
	}
	parentId := contexts.GetDataUint64(ctx, "appParentId")
	if parentId > 0 {
		var parent *entity.Parent
		_ = dao.Parent.Ctx(ctx).Where("id", parentId).Scan(&parent)
		if parent != nil {
			return parent.ChildId
		}
	}
	return 0
}

func (s *sAppParent) GetReportOverview(ctx context.Context, period string) (*api.ReportOverviewRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	if period == "" {
		period = "week"
	}
	if period != "week" && period != "month" && period != "all" {
		period = "week"
	}

	var child *entity.Child
	_ = dao.Child.Ctx(ctx).Where("id", childId).Scan(&child)
	childNickname := ""
	if child != nil {
		childNickname = child.Nickname
	}

	now := gtime.Now()
	var startDate, endDate string
	var trendDays int

	switch period {
	case "week":
		startDate = now.AddDate(0, 0, -6).Format("Y-m-d")
		endDate = now.Format("Y-m-d")
		trendDays = 7
	case "month":
		startDate = now.AddDate(0, 0, -29).Format("Y-m-d")
		endDate = now.Format("Y-m-d")
		trendDays = 30
	case "all":
		startDate = ""
		endDate = now.Format("Y-m-d")
		trendDays = 0
	}

	res := &api.ReportOverviewRes{
		ChildId:       childId,
		ChildNickname: childNickname,
		Period:        period,
		PeriodRange: api.PeriodRange{
			StartDate: startDate,
			EndDate:   endDate,
		},
		UnitProgress: make(map[string]api.UnitProgressDetail),
		Trend: api.ReportTrend{
			LearningMinutes: []int{},
			Dates:           []string{},
		},
	}

	if period == "all" {
		var stats *entity.ChildLearningStats
		_ = dao.ChildLearningStats.Ctx(ctx).Where("child_id", childId).Scan(&stats)
		if stats != nil {
			res.Summary = api.ReportSummary{
				TotalLearningMinutes: stats.TotalMinutes,
				AvgScore:             stats.AvgScore,
				EarnedStars:          stats.TotalStars,
			}
			if stats.LastLearningDate != nil {
				res.Summary.LastStudyDate = stats.LastLearningDate.Format("Y-m-d")
			}
		}

		var allProgress []*entity.LearningProgress
		_ = dao.LearningProgress.Ctx(ctx).Where("child_id", childId).Where("is_passed", 1).Scan(&allProgress)
		activeDays := make(map[string]bool)
		var lastActivityAt int64
		for _, p := range allProgress {
			if p.CompletedTime > 0 {
				day := gtime.NewFromTimeStamp(int64(p.CompletedTime)).Format("Y-m-d")
				activeDays[day] = true
				if int64(p.CompletedTime) > lastActivityAt {
					lastActivityAt = int64(p.CompletedTime)
				}
			}
		}
		res.Summary.ActiveDays = len(activeDays)
		res.Summary.LastActivityAt = lastActivityAt

		var monthlyRecords []*entity.DailyLearningTime
		_ = dao.DailyLearningTime.Ctx(ctx).Where("child_id", childId).OrderAsc("record_date").Scan(&monthlyRecords)
		monthMap := make(map[string]int)
		totalAiChatMinutes := 0
		for _, r := range monthlyRecords {
			if r.RecordDate != nil {
				monthKey := r.RecordDate.Format("Y-m")
				monthMap[monthKey] += r.TotalSeconds / 60
				totalAiChatMinutes += r.AiChatSeconds / 60
			}
		}
		res.Summary.TotalAiChatMinutes = totalAiChatMinutes

		var trendMinutes []int
		var trendDates []string
		for k, v := range monthMap {
			trendMinutes = append(trendMinutes, v)
			trendDates = append(trendDates, k)
		}
		res.Trend = api.ReportTrend{
			LearningMinutes: trendMinutes,
			Dates:           trendDates,
		}
	} else {
		var dailyRecords []*entity.DailyLearningTime
		_ = dao.DailyLearningTime.Ctx(ctx).
			Where("child_id", childId).
			Where("record_date >= ?", startDate).
			Where("record_date <= ?", endDate).
			OrderAsc("record_date").
			Scan(&dailyRecords)

		totalMinutes := 0
		totalAiChatMinutes := 0
		activeDays := 0
		var lastActivityAt int64
		for _, r := range dailyRecords {
			minutes := r.TotalSeconds / 60
			totalMinutes += minutes
			totalAiChatMinutes += r.AiChatSeconds / 60
			if r.TotalSeconds > 0 {
				activeDays++
			}
			if int64(r.UpdateTime) > lastActivityAt {
				lastActivityAt = int64(r.UpdateTime)
			}
		}

		startT, _ := time.Parse("2006-01-02", startDate)
		endT, _ := time.Parse("2006-01-02", endDate)
		startTimestamp := startT.Unix()
		endTimestamp := endT.Unix() + 86399

		var progressRecords []*entity.LearningProgress
		_ = dao.LearningProgress.Ctx(ctx).
			Where("child_id", childId).
			Where("completed_time >= ?", startTimestamp).
			Where("completed_time <= ?", endTimestamp).
			Where("is_passed", 1).
			Scan(&progressRecords)

		earnedStars := 0
		var scoreSum float64
		scoreCount := 0
		for _, p := range progressRecords {
			earnedStars += p.Stars
			scoreSum += float64(p.Score)
			scoreCount++
		}
		var avgScore float64
		if scoreCount > 0 {
			avgScore = scoreSum / float64(scoreCount)
		}

		res.Summary = api.ReportSummary{
			TotalLearningMinutes: totalMinutes,
			TotalAiChatMinutes:   totalAiChatMinutes,
			ActiveDays:           activeDays,
			EarnedStars:          earnedStars,
			AvgScore:             avgScore,
			LastActivityAt:       lastActivityAt,
		}
		if activeDays > 0 {
			res.Summary.AvgDailyMinutes = totalMinutes / activeDays
		}

		var trendMinutes []int
		var trendDates []string

		if period == "week" {
			recordMap := make(map[string]int)
			for _, r := range dailyRecords {
				if r.RecordDate != nil {
					recordMap[r.RecordDate.Format("Y-m-d")] = r.TotalSeconds / 60
				}
			}
			for i := 0; i < trendDays; i++ {
				day := now.AddDate(0, 0, -(trendDays - 1 - i)).Format("Y-m-d")
				minutes := recordMap[day]
				dayT, _ := time.Parse("2006-01-02", day)
				trendMinutes = append(trendMinutes, minutes)
				trendDates = append(trendDates, dayT.Format("01-02"))
			}
		} else {
			weekMap := make(map[int]int)
			weekLabel := make(map[int]string)
			for _, r := range dailyRecords {
				if r.RecordDate != nil {
					daysAgo := int(now.Time.Sub(r.RecordDate.Time).Hours() / 24)
					weekIdx := daysAgo / 7
					weekMap[weekIdx] += r.TotalSeconds / 60
					if _, exists := weekLabel[weekIdx]; !exists {
						weekStart := now.AddDate(0, 0, -(weekIdx*7+6)).Format("m-d")
						weekEnd := now.AddDate(0, 0, -(weekIdx*7)).Format("m-d")
						weekLabel[weekIdx] = weekStart + "~" + weekEnd
					}
				}
			}
			for i := 4; i >= 0; i-- {
				if label, exists := weekLabel[i]; exists {
					trendMinutes = append(trendMinutes, weekMap[i])
					trendDates = append(trendDates, label)
				}
			}
		}
		res.Trend = api.ReportTrend{
			LearningMinutes: trendMinutes,
			Dates:           trendDates,
		}
	}

	totalLevels, completedLevels := s.getLevelProgressStats(ctx, childId)
	completionRate := 0.0
	if totalLevels > 0 {
		completionRate = float64(completedLevels) / float64(totalLevels)
	}
	res.Progress = api.ReportProgress{
		TotalLevels:     totalLevels,
		CompletedLevels: completedLevels,
		CompletionRate:  completionRate,
	}

	res.UnitProgress = s.getUnitProgressMap(ctx, childId)

	return res, nil
}

func (s *sAppParent) GetParentProfile(ctx context.Context) (*api.ParentProfileRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	var parent *entity.Parent
	_ = dao.Parent.Ctx(ctx).Where("child_id", childId).Where("status", 1).Scan(&parent)

	if parent == nil {
		return &api.ParentProfileRes{
			BoundChildren: []api.ChildBrief{},
		}, nil
	}

	var children []*entity.Parent
	_ = dao.Parent.Ctx(ctx).Where("phone", parent.Phone).Where("status", 1).Scan(&children)

	var boundChildren []api.ChildBrief
	for _, p := range children {
		var ch *entity.Child
		_ = dao.Child.Ctx(ctx).Where("id", p.ChildId).Scan(&ch)
		if ch != nil {
			boundChildren = append(boundChildren, api.ChildBrief{
				ChildId:       ch.Id,
				ChildNickname: ch.Nickname,
			})
		}
	}

	return &api.ParentProfileRes{
		ParentId:      parent.Id,
		ParentName:    parent.FullName,
		Phone:         maskPhone(parent.Phone),
		Relationship:  parent.Relationship,
		BoundChildren: boundChildren,
	}, nil
}

func (s *sAppParent) getLevelProgressStats(ctx context.Context, childId uint64) (totalLevels int, completedLevels int) {
	var levels []*entity.LearningLevel
	_ = dao.LearningLevel.Ctx(ctx).Where("status", 1).Scan(&levels)
	totalLevels = len(levels)

	count, _ := dao.ChildLevelStatus.Ctx(ctx).
		Where("child_id", childId).
		Where("status", "completed").
		WhereOr("status", "perfect").
		Count()
	completedLevels = count
	return
}

func (s *sAppParent) getUnitProgressMap(ctx context.Context, childId uint64) map[string]api.UnitProgressDetail {
	var units []*entity.LearningUnit
	_ = dao.LearningUnit.Ctx(ctx).Where("status", 1).OrderAsc("sequence_number").Scan(&units)

	result := make(map[string]api.UnitProgressDetail)
	for _, u := range units {
		var levels []*entity.LearningLevel
		_ = dao.LearningLevel.Ctx(ctx).Where("unit_id", u.Id).Where("status", 1).Scan(&levels)
		totalLevels := len(levels)
		if totalLevels == 0 {
			continue
		}

		levelIds := make([]uint64, 0, totalLevels)
		for _, lv := range levels {
			levelIds = append(levelIds, lv.Id)
		}

		count, _ := dao.ChildLevelStatus.Ctx(ctx).
			Where("child_id", childId).
			Where("level_id IN (?)", levelIds).
			Where("status", "completed").
			WhereOr("status", "perfect").
			Count()

		completionRate := 0.0
		if totalLevels > 0 {
			completionRate = float64(count) / float64(totalLevels)
		}

		result[gconv.String(u.Id)] = api.UnitProgressDetail{
			TotalLevels:     totalLevels,
			CompletedLevels: count,
			CompletionRate:  completionRate,
		}
	}
	return result
}

func maskPhone(phone string) string {
	if len(phone) < 7 {
		return phone
	}
	return phone[:3] + "****" + phone[len(phone)-4:]
}
