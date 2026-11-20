package applearning

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	api "xygo/api/app"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/service"
	"xygo/utility"
)

const submitNoncePrefix = "xygo:app:nonce:"

type sAppLearning struct{}

func init() {
	service.RegisterAppLearning(New())
}

func New() *sAppLearning {
	return &sAppLearning{}
}

func (s *sAppLearning) GetUnits(ctx context.Context) ([]api.LearningUnitItem, error) {
	var units []*entity.LearningUnit
	err := dao.LearningUnit.Ctx(ctx).
		Where("status", 1).
		OrderAsc("sequence_number").
		Scan(&units)
	if err != nil {
		return nil, err
	}

	list := make([]api.LearningUnitItem, 0, len(units))
	for _, u := range units {
		list = append(list, api.LearningUnitItem{
			Id:              u.Id,
			Name:            u.UnitName,
			SequenceNumber:  u.SequenceNumber,
			DifficultyLevel: u.DifficultyLevel,
			Status:          u.Status,
		})
	}
	return list, nil
}

func (s *sAppLearning) GetLevels(ctx context.Context, unitId uint64) ([]api.LearningLevelItem, error) {
	if unitId == 0 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "单元ID不能为空")
	}

	var levels []*entity.LearningLevel
	err := dao.LearningLevel.Ctx(ctx).
		Where("unit_id", unitId).
		Where("status", 1).
		OrderAsc("sequence_number").
		Scan(&levels)
	if err != nil {
		return nil, err
	}

	list := make([]api.LearningLevelItem, 0, len(levels))
	for _, l := range levels {
		list = append(list, api.LearningLevelItem{
			Id:             l.Id,
			UnitId:         l.UnitId,
			Name:           l.LevelName,
			SequenceNumber: l.SequenceNumber,
			MinScoreToPass: l.MinScoreToPass,
			Status:         l.Status,
		})
	}
	return list, nil
}

func (s *sAppLearning) GetLessons(ctx context.Context, levelId uint64) ([]api.LearningLessonItem, error) {
	if levelId == 0 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "关卡ID不能为空")
	}

	var lessons []*entity.LearningLesson
	err := dao.LearningLesson.Ctx(ctx).
		Where("level_id", levelId).
		Where("status", 1).
		Scan(&lessons)
	if err != nil {
		return nil, err
	}

	list := make([]api.LearningLessonItem, 0, len(lessons))
	for _, l := range lessons {
		list = append(list, api.LearningLessonItem{
			Id:       l.Id,
			LevelId:  l.LevelId,
			Name:     l.ContentValue,
			Tone:     l.Tone,
			Status:   l.Status,
			AudioUrl: l.AudioUrl,
		})
	}
	return list, nil
}

func (s *sAppLearning) SubmitResult(ctx context.Context, req *api.SubmitLearningReq) error {
	childId := contexts.GetDataUint64(ctx, "appChildId")
	if childId == 0 {
		parentId := contexts.GetDataUint64(ctx, "appParentId")
		if parentId > 0 {
			var parent *entity.Parent
			_ = dao.Parent.Ctx(ctx).Where("id", parentId).Scan(&parent)
			if parent != nil {
				childId = parent.ChildId
			}
		}
	}

	if childId == 0 {
		return gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	if req.Nonce != "" {
		exists, _ := g.Redis().Get(ctx, submitNoncePrefix+req.Nonce)
		if exists != nil && exists.String() != "" {
			return gerror.NewCode(consts.CodeBusinessError, "请勿重复提交")
		}
		_ = g.Redis().SetEX(ctx, submitNoncePrefix+req.Nonce, "1", int64(600))
	}

	var lesson *entity.LearningLesson
	if err := dao.LearningLesson.Ctx(ctx).Where("id", req.LessonId).Scan(&lesson); err != nil {
		return err
	}
	if lesson == nil {
		return gerror.NewCode(consts.CodeDataNotFound, "课次不存在")
	}

	var level *entity.LearningLevel
	_ = dao.LearningLevel.Ctx(ctx).Where("id", lesson.LevelId).Scan(&level)

	now := utility.NowUnix()
	progressData := g.Map{
		"child_id":         childId,
		"lesson_id":        req.LessonId,
		"level_id":         lesson.LevelId,
		"unit_id":          level.UnitId,
		"score":            req.Score,
		"accuracy_score":   req.AccuracyScore,
		"fluency_score":    req.FluencyScore,
		"tone_score":       req.ToneScore,
		"phone_score":      req.PhoneScore,
		"integrity_score":  req.IntegrityScore,
		"stars":            req.Stars,
		"is_passed":        req.IsPassed,
		"is_rejected":      0,
		"duration_seconds": req.DurationSeconds,
		"completed":        1,
		"completed_time":   now,
		"create_time":      now,
	}

	_, err := dao.LearningProgress.Ctx(ctx).Data(progressData).Insert()
	if err != nil {
		return err
	}

	s.updateLevelStatus(ctx, childId, lesson.LevelId, req.Score, req.Stars, req.IsPassed, level.MinScoreToPass)
	s.updateLearningStats(ctx, childId, req.Score, req.Stars, req.DurationSeconds, level.UnitId, lesson.LevelId)

	return nil
}

func (s *sAppLearning) updateLevelStatus(ctx context.Context, childId, levelId uint64, score, stars, isPassed, minScoreToPass int) {
	var existing *entity.ChildLevelStatus
	_ = dao.ChildLevelStatus.Ctx(ctx).
		Where("child_id", childId).
		Where("level_id", levelId).
		Scan(&existing)

	now := utility.NowUnix()

	if existing == nil {
		status := "locked"
		if isPassed == 1 {
			status = "completed"
		} else if score >= minScoreToPass {
			status = "completed"
		} else {
			status = "in_progress"
		}

		data := g.Map{
			"child_id":            childId,
			"level_id":            levelId,
			"status":              status,
			"best_score":          score,
			"best_stars":          stars,
			"attempt_count":       1,
			"first_completed_time": now,
			"last_played_time":    now,
			"update_time":         now,
		}
		_, _ = dao.ChildLevelStatus.Ctx(ctx).Data(data).Insert()
	} else {
		bestScore := existing.BestScore
		if score > bestScore {
			bestScore = score
		}
		bestStars := existing.BestStars
		if stars > bestStars {
			bestStars = stars
		}

		status := existing.Status
		if isPassed == 1 || score >= minScoreToPass {
			status = "completed"
		} else if status == "locked" {
			status = "in_progress"
		}

		_, _ = dao.ChildLevelStatus.Ctx(ctx).
			Data(g.Map{
				"status":           status,
				"best_score":       bestScore,
				"best_stars":       bestStars,
				"attempt_count":    existing.AttemptCount + 1,
				"last_played_time": now,
				"update_time":      now,
			}).
			Where("id", existing.Id).
			Update()
	}
}

func (s *sAppLearning) updateLearningStats(ctx context.Context, childId uint64, score, stars, durationSeconds int, unitId, levelId uint64) {
	var stats *entity.ChildLearningStats
	_ = dao.ChildLearningStats.Ctx(ctx).Where("child_id", childId).Scan(&stats)

	now := utility.NowUnix()
	today := gtime.Now().Format("Y-m-d")

	if stats == nil {
		data := g.Map{
			"child_id":                childId,
			"total_lessons":           1,
			"total_stars":             stars,
			"avg_score":               score,
			"total_minutes":           durationSeconds / 60,
			"consecutive_days":        1,
			"longest_streak_days":     1,
			"last_learning_date":      today,
			"total_levels_completed":  0,
			"total_units_completed":   0,
			"update_time":             now,
		}
		_, _ = dao.ChildLearningStats.Ctx(ctx).Data(data).Insert()
		return
	}

	totalLessons := stats.TotalLessons + 1
	totalStars := stats.TotalStars + stars
	newAvgScore := (stats.AvgScore*float64(stats.TotalLessons) + float64(score)) / float64(totalLessons)
	totalMinutes := stats.TotalMinutes + durationSeconds/60

	consecutiveDays := stats.ConsecutiveDays
	longestStreak := stats.LongestStreakDays
	lastDate := ""
	if stats.LastLearningDate != nil {
		lastDate = stats.LastLearningDate.Format("Y-m-d")
	}

	if lastDate != today {
		yesterday := gtime.Now().AddDate(0, 0, -1).Format("Y-m-d")
		if lastDate == yesterday {
			consecutiveDays++
		} else {
			consecutiveDays = 1
		}
		if consecutiveDays > longestStreak {
			longestStreak = consecutiveDays
		}
	}

	levelCompletedCount, _ := dao.ChildLevelStatus.Ctx(ctx).
		Where("child_id", childId).
		Where("status", "completed").
		Count()

	unitCompletedCount, _ := dao.ChildLevelStatus.Ctx(ctx).
		Where("child_id", childId).
		Where("status", "completed").
		Fields("DISTINCT level_id").
		Count()

	_, _ = dao.ChildLearningStats.Ctx(ctx).
		Data(g.Map{
			"total_lessons":           totalLessons,
			"total_stars":             totalStars,
			"avg_score":               newAvgScore,
			"total_minutes":           totalMinutes,
			"consecutive_days":        consecutiveDays,
			"longest_streak_days":     longestStreak,
			"last_learning_date":      today,
			"total_levels_completed":  levelCompletedCount,
			"total_units_completed":   unitCompletedCount,
			"update_time":             now,
		}).
		Where("id", stats.Id).
		Update()
}

func (s *sAppLearning) GetReport(ctx context.Context, childId uint64) (*api.LearningReportRes, error) {
	if childId == 0 {
		childId = contexts.GetDataUint64(ctx, "appChildId")
	}
	if childId == 0 {
		parentId := contexts.GetDataUint64(ctx, "appParentId")
		if parentId > 0 {
			var parent *entity.Parent
			_ = dao.Parent.Ctx(ctx).Where("id", parentId).Scan(&parent)
			if parent != nil {
				childId = parent.ChildId
			}
		}
	}
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	var stats *entity.ChildLearningStats
	_ = dao.ChildLearningStats.Ctx(ctx).Where("child_id", childId).Scan(&stats)

	if stats == nil {
		return &api.LearningReportRes{
			TotalLessons:         0,
			TotalStars:           0,
			AvgScore:             0,
			TotalMinutes:         0,
			ConsecutiveDays:      0,
			TotalLevelsCompleted: 0,
			TotalUnitsCompleted:  0,
		}, nil
	}

	return &api.LearningReportRes{
		TotalLessons:         stats.TotalLessons,
		TotalStars:           stats.TotalStars,
		AvgScore:             int(stats.AvgScore),
		TotalMinutes:         stats.TotalMinutes,
		ConsecutiveDays:      stats.ConsecutiveDays,
		TotalLevelsCompleted: stats.TotalLevelsCompleted,
		TotalUnitsCompleted:  stats.TotalUnitsCompleted,
	}, nil
}

func (s *sAppLearning) GetProgress(ctx context.Context, childId uint64) (*api.LearningProgressRes, error) {
	if childId == 0 {
		childId = contexts.GetDataUint64(ctx, "appChildId")
	}
	if childId == 0 {
		parentId := contexts.GetDataUint64(ctx, "appParentId")
		if parentId > 0 {
			var parent *entity.Parent
			_ = dao.Parent.Ctx(ctx).Where("id", parentId).Scan(&parent)
			if parent != nil {
				childId = parent.ChildId
			}
		}
	}
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	var statuses []*entity.ChildLevelStatus
	err := dao.ChildLevelStatus.Ctx(ctx).
		Where("child_id", childId).
		Scan(&statuses)
	if err != nil {
		return nil, err
	}

	levels := make([]api.LevelProgressItem, 0, len(statuses))
	for _, st := range statuses {
		levels = append(levels, api.LevelProgressItem{
			LevelId:   st.LevelId,
			Status:    st.Status,
			BestScore: st.BestScore,
			BestStars: st.BestStars,
		})
	}

	return &api.LearningProgressRes{Levels: levels}, nil
}

func (s *sAppLearning) recordDailyLearningTime(ctx context.Context, childId uint64, durationSeconds int) {
	today := gtime.Now().Format("Y-m-d")
	now := utility.NowUnix()

	var existing *entity.DailyLearningTime
	_ = dao.DailyLearningTime.Ctx(ctx).
		Where("child_id", childId).
		Where("record_date", today).
		Scan(&existing)

	if existing == nil {
		_, _ = dao.DailyLearningTime.Ctx(ctx).Data(g.Map{
			"child_id":      childId,
			"learn_seconds": durationSeconds,
			"total_seconds": durationSeconds,
			"record_date":   today,
			"create_time":   now,
			"update_time":   now,
		}).Insert()
	} else {
		_, _ = dao.DailyLearningTime.Ctx(ctx).
			Data(g.Map{
				"learn_seconds": existing.LearnSeconds + durationSeconds,
				"total_seconds": existing.TotalSeconds + durationSeconds,
				"update_time":   now,
			}).
			Where("id", existing.Id).
			Update()
	}
}
