package datagen

import (
	"context"
	"math/rand"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	api "xygo/api/admin"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

type sDataGen struct{}

func init() {
	service.RegisterDataGen(New())
}

func New() *sDataGen {
	return &sDataGen{}
}

func (s *sDataGen) checkSuperAdmin(ctx context.Context) error {
	user := contexts.GetUser(ctx)
	if user == nil {
		return gerror.NewCode(consts.CodeNotAuthorized, "未登录")
	}
	if !consts.IsSuperRole(user.RoleKey) {
		return gerror.NewCode(consts.CodeNotSuperAdmin, "仅超级管理员可使用此功能")
	}
	return nil
}

func (s *sDataGen) GenerateLearning(ctx context.Context) (*api.DataGenGenerateLearningRes, error) {
	if err := s.checkSuperAdmin(ctx); err != nil {
		return nil, err
	}

	start := time.Now()

	var children []entity.Child
	err := dao.Child.Ctx(ctx).Where("status", 1).Scan(&children)
	if err != nil {
		return nil, err
	}

	progressCount, summaryCount, timeCount, statsCount := s.generateForChildren(ctx, children, nil)

	return &api.DataGenGenerateLearningRes{
		Success:         true,
		ChildrenCount:   len(children),
		ProgressCount:   progressCount,
		SummaryCount:    summaryCount,
		TimeCount:       timeCount,
		StatisticsCount: statsCount,
		ElapsedMs:       time.Since(start).Milliseconds(),
	}, nil
}

func (s *sDataGen) GenerateLearningPatch(ctx context.Context, childIds []uint64) (*api.DataGenGenerateLearningPatchRes, error) {
	if err := s.checkSuperAdmin(ctx); err != nil {
		return nil, err
	}

	if len(childIds) == 0 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "childIds不能为空")
	}

	start := time.Now()

	var children []entity.Child
	err := dao.Child.Ctx(ctx).WhereIn("id", childIds).Where("status", 1).Scan(&children)
	if err != nil {
		return nil, err
	}

	progressCount, summaryCount, timeCount, statsCount := s.generateForChildren(ctx, children, nil)

	return &api.DataGenGenerateLearningPatchRes{
		Success:         true,
		ChildrenCount:   len(children),
		ProgressCount:   progressCount,
		SummaryCount:    summaryCount,
		TimeCount:       timeCount,
		StatisticsCount: statsCount,
		ElapsedMs:       time.Since(start).Milliseconds(),
	}, nil
}

func (s *sDataGen) GenerateLearningByClasses(ctx context.Context, classIds []uint64, startDate, endDate string, cleanupExisting bool, cleanupBefore string) (*api.DataGenGenerateLearningByClassesRes, error) {
	if err := s.checkSuperAdmin(ctx); err != nil {
		return nil, err
	}

	if len(classIds) == 0 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "classIds不能为空")
	}

	start := time.Now()

	var children []entity.Child
	err := dao.Child.Ctx(ctx).WhereIn("class_dept_id", classIds).Where("status", 1).Scan(&children)
	if err != nil {
		return nil, err
	}

	if cleanupExisting {
		for _, classId := range classIds {
			s.cleanupClassData(ctx, classId)
		}
	}

	if cleanupBefore != "" {
		cleanupDate, err := gtime.StrToTime(cleanupBefore)
		if err == nil {
			s.cleanupBeforeDate(ctx, cleanupDate.Unix())
		}
	}

	var dateRange *DateRange
	if startDate != "" && endDate != "" {
		startT, err1 := gtime.StrToTime(startDate)
		endT, err2 := gtime.StrToTime(endDate)
		if err1 == nil && err2 == nil {
			dateRange = &DateRange{
				Start: startT.Time,
				End:   endT.Time,
			}
		}
	}

	progressCount, summaryCount, timeCount, statsCount := s.generateForChildren(ctx, children, dateRange)

	return &api.DataGenGenerateLearningByClassesRes{
		Success:         true,
		ChildrenCount:   len(children),
		ProgressCount:   progressCount,
		SummaryCount:    summaryCount,
		TimeCount:       timeCount,
		StatisticsCount: statsCount,
		ElapsedMs:       time.Since(start).Milliseconds(),
	}, nil
}

type DateRange struct {
	Start time.Time
	End   time.Time
}

func (s *sDataGen) generateForChildren(ctx context.Context, children []entity.Child, dateRange *DateRange) (progressCount, summaryCount, timeCount, statsCount int) {
	var lessons []entity.LearningLesson
	_ = dao.LearningLesson.Ctx(ctx).Where("status", 1).Scan(&lessons)
	if len(lessons) == 0 {
		return
	}

	var levels []entity.LearningLevel
	_ = dao.LearningLevel.Ctx(ctx).Where("status", 1).Scan(&levels)

	var units []entity.LearningUnit
	_ = dao.LearningUnit.Ctx(ctx).Where("status", 1).Scan(&units)

	levelMap := make(map[uint64]*entity.LearningLevel)
	for i := range levels {
		levelMap[levels[i].Id] = &levels[i]
	}
	unitMap := make(map[uint64]*entity.LearningUnit)
	for i := range units {
		unitMap[units[i].Id] = &units[i]
	}

	now := time.Now()
	var defaultStart, defaultEnd time.Time
	if dateRange != nil {
		defaultStart = dateRange.Start
		defaultEnd = dateRange.End
	} else {
		defaultEnd = now
		defaultStart = defaultEnd.AddDate(0, 0, -30)
	}

	for _, child := range children {
		pCount, sCount, tCount := s.generateForChild(ctx, &child, lessons, levelMap, unitMap, defaultStart, defaultEnd)
		progressCount += pCount
		summaryCount += sCount
		timeCount += tCount
	}

	statsCount = s.updateAllStats(ctx, children)

	return
}

func (s *sDataGen) generateForChild(ctx context.Context, child *entity.Child, lessons []entity.LearningLesson, levelMap map[uint64]*entity.LearningLevel, unitMap map[uint64]*entity.LearningUnit, startDate, endDate time.Time) (progressCount, summaryCount, timeCount int) {
	profile := generateProfile(child.Id)
	r := rand.New(rand.NewSource(int64(child.Id * 12345)))

	prevAbsent := false

	for date := startDate; !date.After(endDate); date = date.AddDate(0, 0, 1) {
		attend := r.Float64() < 0.98
		if prevAbsent {
			attend = true
		}
		if !attend {
			prevAbsent = true
			continue
		}
		prevAbsent = false

		lessonCount := generateLessonCount(r, date)
		dayProgress := make([]g.Map, 0, lessonCount)
		dayTotalScore := 0
		dayTotalStars := 0
		dayTotalDuration := 0

		for i := 0; i < lessonCount; i++ {
			if len(lessons) == 0 {
				break
			}
			lessonIdx := r.Intn(len(lessons))
			lesson := lessons[lessonIdx]

			score := generateScore(r, profile)
			stars := generateStars(score)
			accuracy, fluency, tone, phone, integrity := generateDimensionScores(r, profile, score)
			duration := generateDurationSeconds(r, profile)
			isPassed := 0
			if score >= 60 {
				isPassed = 1
			}

			var levelId, unitId uint64
			if lvl, ok := levelMap[lesson.LevelId]; ok {
				levelId = lvl.Id
				unitId = lvl.UnitId
			}

			completedTime := uint64(date.Unix()) + uint64(r.Intn(3600*12))

			dayProgress = append(dayProgress, g.Map{
				"child_id":        child.Id,
				"lesson_id":       lesson.Id,
				"level_id":        levelId,
				"unit_id":         unitId,
				"score":           score,
				"accuracy_score":  accuracy,
				"fluency_score":   fluency,
				"tone_score":      tone,
				"phone_score":     phone,
				"integrity_score": integrity,
				"stars":           stars,
				"is_passed":       isPassed,
				"duration_seconds": duration,
				"completed":       1,
				"is_rejected":     0,
				"except_info":     0,
				"completed_time":  completedTime,
				"create_time":     uint(time.Now().Unix()),
			})

			dayTotalScore += score
			dayTotalStars += stars
			dayTotalDuration += duration
		}

		if len(dayProgress) > 0 {
			_, _ = g.DB().Model("xy_learning_progress").Ctx(ctx).Insert(dayProgress)
			progressCount += len(dayProgress)

			avgScore := float64(dayTotalScore) / float64(len(dayProgress))
			totalMinutes := dayTotalDuration / 60

			_, _ = g.DB().Model("xy_daily_learning_summary").Ctx(ctx).Insert(g.Map{
				"child_id":      child.Id,
				"class_dept_id": child.ClassDeptId,
				"school_dept_id": child.SchoolDeptId,
				"summary_date":  gtime.NewFromTime(date),
				"lesson_count":  len(dayProgress),
				"total_minutes": totalMinutes,
				"avg_score":     avgScore,
				"total_stars":   dayTotalStars,
				"create_time":   uint(time.Now().Unix()),
			})
			summaryCount++

			_, _ = g.DB().Model("xy_daily_learning_time").Ctx(ctx).Insert(g.Map{
				"child_id":      child.Id,
				"learn_seconds": dayTotalDuration,
				"ai_chat_seconds": 0,
				"total_seconds": dayTotalDuration,
				"record_date":   gtime.NewFromTime(date),
				"create_time":   uint(time.Now().Unix()),
				"update_time":   uint(time.Now().Unix()),
			})
			timeCount++
		}
	}

	return
}

func (s *sDataGen) updateAllStats(ctx context.Context, children []entity.Child) int {
	count := 0
	for _, child := range children {
		var stats *entity.ChildLearningStats
		_ = dao.ChildLearningStats.Ctx(ctx).Where("child_id", child.Id).Scan(&stats)

		record, _ := g.DB().Model("xy_learning_progress").Ctx(ctx).
			Where("child_id", child.Id).
			Fields("COUNT(*) as total_lessons, SUM(is_passed) as passed, AVG(score) as avg_score, SUM(stars) as total_stars, SUM(duration_seconds) as total_duration, MAX(completed_time) as last_time").
			One()

		totalLessons := record["total_lessons"].Int()
		passed := record["passed"].Int()
		avgScore := record["avg_score"].Float64()
		totalStars := record["total_stars"].Int()
		totalDuration := record["total_duration"].Int()
		lastTime := record["last_time"].Uint()
		totalMinutes := totalDuration / 60

		var lastLearningDate *gtime.Time
		if lastTime > 0 {
			lastLearningDate = gtime.NewFromTimeStamp(int64(lastTime))
		}

		consecutiveDays := s.calcConsecutiveDays(ctx, child.Id)

		if stats != nil {
			_, _ = dao.ChildLearningStats.Ctx(ctx).Where("child_id", child.Id).Update(g.Map{
				"total_lessons":        totalLessons,
				"total_levels_completed": passed,
				"total_units_completed": 0,
				"total_stars":         totalStars,
				"avg_score":           avgScore,
				"total_minutes":       totalMinutes,
				"consecutive_days":    consecutiveDays,
				"longest_streak_days": consecutiveDays,
				"last_learning_date":  lastLearningDate,
				"update_time":         uint(time.Now().Unix()),
			})
		} else {
			_, _ = dao.ChildLearningStats.Ctx(ctx).Insert(g.Map{
				"child_id":            child.Id,
				"total_lessons":       totalLessons,
				"total_levels_completed": passed,
				"total_units_completed": 0,
				"total_stars":         totalStars,
				"avg_score":           avgScore,
				"total_minutes":       totalMinutes,
				"consecutive_days":    consecutiveDays,
				"longest_streak_days": consecutiveDays,
				"last_learning_date":  lastLearningDate,
				"update_time":         uint(time.Now().Unix()),
			})
		}
		count++
	}
	return count
}

func (s *sDataGen) calcConsecutiveDays(ctx context.Context, childId uint64) int {
	var summaries []entity.DailyLearningSummary
	_ = dao.DailyLearningSummary.Ctx(ctx).
		Where("child_id", childId).
		OrderDesc("summary_date").
		Scan(&summaries)

	if len(summaries) == 0 {
		return 0
	}

	streak := 1
	for i := 1; i < len(summaries); i++ {
		prevDate := summaries[i-1].SummaryDate.Time
		currDate := summaries[i].SummaryDate.Time
		diff := prevDate.Sub(currDate)
		if diff.Hours() <= 25 && diff.Hours() >= 23 {
			streak++
		} else {
			break
		}
	}
	return streak
}

func (s *sDataGen) cleanupClassData(ctx context.Context, classId uint64) {
	var children []entity.Child
	_ = dao.Child.Ctx(ctx).Where("class_dept_id", classId).Scan(&children)
	if len(children) == 0 {
		return
	}

	childIds := make([]uint64, len(children))
	for i, c := range children {
		childIds[i] = c.Id
	}

	g.DB().Model("xy_learning_progress").Ctx(ctx).WhereIn("child_id", childIds).Delete()
	g.DB().Model("xy_daily_learning_summary").Ctx(ctx).WhereIn("child_id", childIds).Delete()
	g.DB().Model("xy_daily_learning_time").Ctx(ctx).WhereIn("child_id", childIds).Delete()
	g.DB().Model("xy_child_learning_stats").Ctx(ctx).WhereIn("child_id", childIds).Delete()
}

func (s *sDataGen) cleanupBeforeDate(ctx context.Context, beforeTs int64) {
	g.DB().Model("xy_learning_progress").Ctx(ctx).Where("completed_time < ?", beforeTs).Delete()
	g.DB().Model("xy_daily_learning_summary").Ctx(ctx).Where("summary_date < ?", gtime.NewFromTimeStamp(beforeTs)).Delete()
	g.DB().Model("xy_daily_learning_time").Ctx(ctx).Where("record_date < ?", gtime.NewFromTimeStamp(beforeTs)).Delete()
}
