package applearning

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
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
	"xygo/utility/xunfei"
)

type sAppLearning struct{}

func init() {
	service.RegisterAppLearning(New())
}

func New() *sAppLearning {
	return &sAppLearning{}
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

func (s *sAppLearning) GetLevelContent(ctx context.Context, levelId uint64) (*api.LevelContentRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	var level *entity.LearningLevel
	err := dao.LearningLevel.Ctx(ctx).Where("id", levelId).Where("status", 1).Scan(&level)
	if err != nil {
		return nil, err
	}
	if level == nil {
		return nil, gerror.NewCode(consts.CodeLevelNotFound, "关卡不存在")
	}

	var status *entity.ChildLevelStatus
	_ = dao.ChildLevelStatus.Ctx(ctx).Where("child_id", childId).Where("level_id", levelId).Scan(&status)
	if status == nil || status.Status == "locked" {
		return nil, gerror.NewCode(consts.CodeLevelLocked, "关卡未解锁")
	}

	var unit *entity.LearningUnit
	_ = dao.LearningUnit.Ctx(ctx).Where("id", level.UnitId).Scan(&unit)

	var lesson *entity.LearningLesson
	_ = dao.LearningLesson.Ctx(ctx).Where("level_id", levelId).Where("status", 1).Scan(&lesson)

	res := &api.LevelContentRes{
		LevelId:          level.Id,
		LevelName:        level.LevelName,
		UnitId:           level.UnitId,
		MinScoreToPass:   level.MinScoreToPass,
		TimeLimitSeconds: level.TimeLimitSeconds,
	}
	if unit != nil {
		res.UnitName = unit.UnitName
	}
	if lesson != nil {
		res.ContentType = lesson.ContentType
		res.ContentValue = lesson.ContentValue
		res.PinyinText = lesson.Pinyin
		res.ExampleWord = lesson.ExampleWord
		res.ExampleSentence = lesson.ExampleSentence
		res.Tips = lesson.Tips
	}
	return res, nil
}

func (s *sAppLearning) GetUnitProgress(ctx context.Context, unitId uint64) (*api.UnitProgressRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	var unit *entity.LearningUnit
	err := dao.LearningUnit.Ctx(ctx).Where("id", unitId).Where("status", 1).Scan(&unit)
	if err != nil {
		return nil, err
	}
	if unit == nil {
		return nil, gerror.NewCode(consts.CodeUnitNotFound, "单元不存在")
	}

	var levels []*entity.LearningLevel
	_ = dao.LearningLevel.Ctx(ctx).Where("unit_id", unitId).Where("status", 1).OrderAsc("sequence_number").Scan(&levels)

	var statuses []*entity.ChildLevelStatus
	_ = dao.ChildLevelStatus.Ctx(ctx).Where("child_id", childId).Scan(&statuses)
	statusMap := make(map[uint64]*entity.ChildLevelStatus)
	for _, st := range statuses {
		statusMap[st.LevelId] = st
	}

	var levelItems []api.LevelProgressItem
	completedCount := 0
	totalStars := 0
	var scoreSum float64
	scoreCount := 0

	for i, lv := range levels {
		st := statusMap[lv.Id]
		var statusStr string
		var bestScore, stars, attempts int
		var completedAt int64

		if st != nil {
			statusStr = st.Status
			bestScore = st.BestScore
			stars = st.BestStars
			attempts = st.AttemptCount
			if st.FirstCompletedTime > 0 {
				completedAt = int64(st.FirstCompletedTime)
			}
		} else {
			if i == 0 {
				statusStr = "unlocked"
			} else {
				statusStr = "locked"
			}
		}

		if statusStr == "completed" || statusStr == "perfect" {
			completedCount++
			totalStars += stars
			scoreSum += float64(bestScore)
			scoreCount++
		}

		levelItems = append(levelItems, api.LevelProgressItem{
			LevelId:     lv.Id,
			LevelName:   lv.LevelName,
			Status:      statusStr,
			BestScore:   bestScore,
			Stars:       stars,
			Attempts:    attempts,
			CompletedAt: completedAt,
		})
	}

	var avgScore float64
	if scoreCount > 0 {
		avgScore = scoreSum / float64(scoreCount)
	}
	completionRate := 0.0
	if len(levels) > 0 {
		completionRate = float64(completedCount) / float64(len(levels))
	}

	return &api.UnitProgressRes{
		UnitId:          unit.Id,
		UnitName:        unit.UnitName,
		UnitType:        unit.UnitType,
		TotalLevels:     len(levels),
		CompletedLevels: completedCount,
		CompletionRate:  completionRate,
		AvgScore:        avgScore,
		TotalStars:      totalStars,
		Levels:          levelItems,
	}, nil
}

func (s *sAppLearning) SubmitEvaluation(ctx context.Context, req *api.SubmitEvaluationReq) (*api.SubmitEvaluationRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	var level *entity.LearningLevel
	err := dao.LearningLevel.Ctx(ctx).Where("id", req.LevelId).Where("status", 1).Scan(&level)
	if err != nil {
		return nil, err
	}
	if level == nil {
		return nil, gerror.NewCode(consts.CodeLevelNotFound, "关卡不存在")
	}

	var status *entity.ChildLevelStatus
	_ = dao.ChildLevelStatus.Ctx(ctx).Where("child_id", childId).Where("level_id", req.LevelId).Scan(&status)
	if status == nil || status.Status == "locked" {
		return nil, gerror.NewCode(consts.CodeLevelLocked, "关卡未解锁")
	}

	stars := calculateStars(req.Score)
	passed := isPassed(req.Score, level.MinScoreToPass)
	newStatus := determineNewStatus("", req.Score)
	if status != nil {
		newStatus = determineNewStatus(status.Status, req.Score)
	}

	now := utility.NowUnix()
	isPassedVal := 0
	if passed {
		isPassedVal = 1
	}
	isRejectedVal := 0
	if req.IsRejected {
		isRejectedVal = 1
	}

	var nextLevelId uint64
	nextLevelUnlocked := false

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		progressData := g.Map{
			"child_id":         childId,
			"lesson_id":        req.LessonId,
			"level_id":         req.LevelId,
			"unit_id":          level.UnitId,
			"score":            req.Score,
			"accuracy_score":   req.AccuracyScore,
			"fluency_score":    req.FluencyScore,
			"tone_score":       req.ToneScore,
			"phone_score":      req.PhoneScore,
			"integrity_score":  req.IntegrityScore,
			"stars":            stars,
			"is_passed":        isPassedVal,
			"is_rejected":      isRejectedVal,
			"except_info":      req.ExceptInfo,
			"duration_seconds": req.Duration,
			"completed":        1,
			"completed_time":   now,
			"create_time":      now,
		}
		_, err := tx.Model(dao.LearningProgress.Table()).Ctx(ctx).Data(progressData).Insert()
		if err != nil {
			return err
		}

		bestScore := req.Score
		bestStars := stars
		attempts := 1
		if status != nil {
			if status.BestScore > bestScore {
				bestScore = status.BestScore
			}
			if status.BestStars > bestStars {
				bestStars = status.BestStars
			}
			attempts = status.AttemptCount + 1
			_, err = tx.Model(dao.ChildLevelStatus.Table()).Ctx(ctx).
				Data(g.Map{
					"status":           newStatus,
					"best_score":       bestScore,
					"best_stars":       bestStars,
					"attempt_count":    attempts,
					"last_played_time": now,
					"update_time":      now,
				}).
				Where("id", status.Id).
				Update()
		} else {
			firstCompletedTime := 0
			if passed {
				firstCompletedTime = int(now)
			}
			_, err = tx.Model(dao.ChildLevelStatus.Table()).Ctx(ctx).
				Data(g.Map{
					"child_id":             childId,
					"level_id":             req.LevelId,
					"status":               newStatus,
					"best_score":           bestScore,
					"best_stars":           bestStars,
					"attempt_count":        attempts,
					"first_completed_time": firstCompletedTime,
					"last_played_time":     now,
					"update_time":          now,
				}).
				Insert()
		}
		if err != nil {
			return err
		}

		if passed {
			var nextLevel *entity.LearningLevel
			_ = tx.Model(dao.LearningLevel.Table()).Ctx(ctx).
				Where("unit_id", level.UnitId).
				Where("sequence_number", level.SequenceNumber+1).
				Where("status", 1).
				Scan(&nextLevel)
			if nextLevel != nil {
				nextLevelId = nextLevel.Id
				var nextStatus *entity.ChildLevelStatus
				_ = tx.Model(dao.ChildLevelStatus.Table()).Ctx(ctx).
					Where("child_id", childId).
					Where("level_id", nextLevel.Id).
					Scan(&nextStatus)
				if nextStatus == nil {
					_, _ = tx.Model(dao.ChildLevelStatus.Table()).Ctx(ctx).
						Data(g.Map{
							"child_id":         childId,
							"level_id":         nextLevel.Id,
							"status":           "unlocked",
							"best_score":       0,
							"best_stars":       0,
							"attempt_count":    0,
							"last_played_time": now,
							"update_time":      now,
						}).
						Insert()
					nextLevelUnlocked = true
				} else if nextStatus.Status == "locked" {
					_, _ = tx.Model(dao.ChildLevelStatus.Table()).Ctx(ctx).
						Data(g.Map{"status": "unlocked", "update_time": now}).
						Where("id", nextStatus.Id).
						Update()
					nextLevelUnlocked = true
				}
			}
		}

		s.updateLearningStatsTx(ctx, tx, childId, req.Score, stars, req.Duration, level.UnitId)
		s.recordDailyLearningTimeTx(ctx, tx, childId, req.Duration)

		return nil
	})

	if err != nil {
		return nil, err
	}

	attempts := 1
	if status != nil {
		attempts = status.AttemptCount + 1
	}

	return &api.SubmitEvaluationRes{
		LevelId:           req.LevelId,
		Score:             req.Score,
		Stars:             stars,
		IsPassed:          passed,
		Attempts:          attempts,
		CompletedAt:       now,
		NextLevelUnlocked: nextLevelUnlocked,
		NextLevelId:       nextLevelId,
	}, nil
}

func (s *sAppLearning) updateLearningStatsTx(ctx context.Context, tx gdb.TX, childId uint64, score, stars, durationSeconds int, unitId uint64) {
	var stats *entity.ChildLearningStats
	_ = tx.Model(dao.ChildLearningStats.Table()).Ctx(ctx).Where("child_id", childId).Scan(&stats)

	now := utility.NowUnix()
	today := gtime.Now().Format("Y-m-d")

	if stats == nil {
		_, _ = tx.Model(dao.ChildLearningStats.Table()).Ctx(ctx).Data(g.Map{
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
		}).Insert()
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

	levelCompletedCount, _ := tx.Model(dao.ChildLevelStatus.Table()).Ctx(ctx).
		Where("child_id", childId).
		Where("status", "completed").
		WhereOr("status", "perfect").
		Count()

	unitCompletedCount, _ := tx.Model(dao.ChildLevelStatus.Table()).Ctx(ctx).
		Where("child_id", childId).
		Where("status", "completed").
		WhereOr("status", "perfect").
		Fields("DISTINCT unit_id").
		Count()

	_, _ = tx.Model(dao.ChildLearningStats.Table()).Ctx(ctx).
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

func (s *sAppLearning) recordDailyLearningTimeTx(ctx context.Context, tx gdb.TX, childId uint64, durationSeconds int) {
	today := gtime.Now().Format("Y-m-d")
	now := utility.NowUnix()

	var existing *entity.DailyLearningTime
	_ = tx.Model(dao.DailyLearningTime.Table()).Ctx(ctx).
		Where("child_id", childId).
		Where("record_date", today).
		Scan(&existing)

	if existing == nil {
		_, _ = tx.Model(dao.DailyLearningTime.Table()).Ctx(ctx).Data(g.Map{
			"child_id":      childId,
			"learn_seconds": durationSeconds,
			"total_seconds": durationSeconds,
			"record_date":   today,
			"create_time":   now,
			"update_time":   now,
		}).Insert()
	} else {
		_, _ = tx.Model(dao.DailyLearningTime.Table()).Ctx(ctx).
			Data(g.Map{
				"learn_seconds": existing.LearnSeconds + durationSeconds,
				"total_seconds": existing.TotalSeconds + durationSeconds,
				"update_time":   now,
			}).
			Where("id", existing.Id).
			Update()
	}
}

func (s *sAppLearning) RecordDuration(ctx context.Context, activityType string, duration int) (*api.RecordDurationRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	today := gtime.Now().Format("Y-m-d")
	now := utility.NowUnix()

	var existing *entity.DailyLearningTime
	_ = dao.DailyLearningTime.Ctx(ctx).
		Where("child_id", childId).
		Where("record_date", today).
		Scan(&existing)

	var todayTotal int

	if existing == nil {
		data := g.Map{
			"child_id":      childId,
			"total_seconds": duration,
			"record_date":   today,
			"create_time":   now,
			"update_time":   now,
		}
		if activityType == "learn" {
			data["learn_seconds"] = duration
			data["ai_chat_seconds"] = 0
		} else {
			data["learn_seconds"] = 0
			data["ai_chat_seconds"] = duration
		}
		_, _ = dao.DailyLearningTime.Ctx(ctx).Data(data).Insert()
		todayTotal = duration
	} else {
		data := g.Map{"update_time": now}
		if activityType == "learn" {
			data["learn_seconds"] = existing.LearnSeconds + duration
		} else {
			data["ai_chat_seconds"] = existing.AiChatSeconds + duration
		}
		newTotal := existing.TotalSeconds + duration
		data["total_seconds"] = newTotal
		_, _ = dao.DailyLearningTime.Ctx(ctx).Data(data).Where("id", existing.Id).Update()
		todayTotal = newTotal
	}

	return &api.RecordDurationRes{
		Recorded:   true,
		TodayTotal: todayTotal,
	}, nil
}

func (s *sAppLearning) GetIseAuth(ctx context.Context) (*api.IseAuthRes, error) {
	result, err := xunfei.GenerateIseAuth(ctx)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeExternalServiceError, "语音服务鉴权失败")
	}
	return &api.IseAuthRes{
		Authorization: result.Authorization,
		Date:          result.Date,
		Host:          result.Host,
		AppId:         result.AppId,
	}, nil
}

func (s *sAppLearning) GetTtsAuth(ctx context.Context) (*api.TtsAuthRes, error) {
	result, err := xunfei.GenerateTtsAuth(ctx)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeExternalServiceError, "语音服务鉴权失败")
	}
	return &api.TtsAuthRes{
		Authorization: result.Authorization,
		Date:          result.Date,
		Host:          result.Host,
		AppId:         result.AppId,
		ServiceType:   result.ServiceType,
	}, nil
}
