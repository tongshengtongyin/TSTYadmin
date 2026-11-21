package learningreport

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	api "xygo/api/admin"
	"xygo/internal/dao"
	"xygo/internal/model/entity"
)

func (s *sLearningReport) GetChildDaily(ctx context.Context, classId, childId uint64, beginDate, endDate string) (*api.ReportChildDailyRes, error) {
	if err := checkReportPermission(ctx, classId); err != nil {
		return nil, err
	}
	if err := checkChildInClass(ctx, classId, childId); err != nil {
		return nil, err
	}

	db := g.DB()

	query := db.Model("xy_daily_learning_summary").
		Where("child_id", childId).
		Fields("summary_date, lesson_count, total_minutes, avg_score, total_stars").
		Order("summary_date")

	if beginDate != "" {
		query = query.Where("summary_date >= ?", beginDate)
	}
	if endDate != "" {
		query = query.Where("summary_date <= ?", endDate)
	}

	records, _ := query.All()

	list := make([]api.ReportChildDailyItem, 0, len(records))
	for _, r := range records {
		list = append(list, api.ReportChildDailyItem{
			StudyDate:        r["summary_date"].String(),
			LessonsCompleted: r["lesson_count"].Int(),
			TotalTimeMinutes: r["total_minutes"].Int(),
			AvgScore:         r["avg_score"].Float64(),
			StarsEarned:      r["total_stars"].Int(),
		})
	}

	res := &api.ReportChildDailyRes{List: list}
	return res, nil
}

func (s *sLearningReport) GetChildDiagnosis(ctx context.Context, classId, childId uint64, beginTime, endTime string) (*api.ReportChildDiagnosisRes, error) {
	if err := checkReportPermission(ctx, classId); err != nil {
		return nil, err
	}
	if err := checkChildInClass(ctx, classId, childId); err != nil {
		return nil, err
	}

	if beginTime == "" {
		beginTime = gtime.Now().AddDate(0, 0, -30).Format("Y-m-d")
	}

	beginTs, endTs := parseTimeRange(beginTime, endTime)
	db := g.DB()

	var child *entity.Child
	_ = dao.Child.Ctx(ctx).Where("id", childId).Scan(&child)

	query := db.Model("xy_learning_progress lp").
		Where("lp.child_id", childId).
		Fields("AVG(lp.score) as avg_score, MAX(lp.score) as latest_score, COUNT(*) as total_attempts, SUM(lp.is_passed) as passed_count, SUM(lp.stars) as total_stars, AVG(lp.accuracy_score) as accuracy, AVG(lp.fluency_score) as fluency, AVG(lp.tone_score) as tone, AVG(lp.phone_score) as phone, AVG(lp.integrity_score) as integrity")

	if beginTs > 0 {
		query = query.Where("lp.completed_time >= ?", beginTs)
	}
	if endTs > 0 {
		query = query.Where("lp.completed_time < ?", endTs)
	}

	record, _ := query.One()

	accuracy := record["accuracy"].Float64()
	fluency := record["fluency"].Float64()
	tone := record["tone"].Float64()
	phone := record["phone"].Float64()
	integrity := record["integrity"].Float64()

	diagnosisTags := make([]string, 0)
	suggestion := "整体表现良好，继续保持学习节奏"

	dimensions := []struct {
		score float64
		tag   string
		name  string
	}{
		{accuracy, "准确度需加强", "准确度"},
		{fluency, "流畅度需提升", "流畅度"},
		{tone, "声调需纠正", "声调"},
		{phone, "音素需练习", "音素"},
		{integrity, "完整度需改善", "完整度"},
	}

	weakestScore := 100.0
	weakestName := ""
	for _, dim := range dimensions {
		if dim.score > 0 && dim.score < 70 {
			diagnosisTags = append(diagnosisTags, dim.tag)
			if dim.score < weakestScore {
				weakestScore = dim.score
				weakestName = dim.name
			}
		}
	}

	if weakestName != "" {
		suggestion = weakestName + "是当前最薄弱的维度，建议针对性加强练习"
	}

	childName := ""
	avatarUrl := ""
	if child != nil {
		childName = child.FullName
		avatarUrl = child.AvatarUrl
	}

	res := &api.ReportChildDiagnosisRes{
		ChildId:         childId,
		ChildName:       childName,
		AvatarUrl:       avatarUrl,
		LatestScore:     record["latest_score"].Int(),
		AvgScore:        record["avg_score"].Float64(),
		TotalAttempts:   record["total_attempts"].Int(),
		PassedCount:     record["passed_count"].Int(),
		TotalStars:      record["total_stars"].Int(),
		AccuracyScore:   accuracy,
		FluencyScore:    fluency,
		ToneScore:       tone,
		PhoneScore:      phone,
		IntegrityScore:  integrity,
		DiagnosisTags:   diagnosisTags,
		Suggestion:      suggestion,
	}
	return res, nil
}

func (s *sLearningReport) GetChildWeakContents(ctx context.Context, classId, childId uint64) (*api.ReportChildWeakContentsRes, error) {
	if err := checkReportPermission(ctx, classId); err != nil {
		return nil, err
	}
	if err := checkChildInClass(ctx, classId, childId); err != nil {
		return nil, err
	}

	db := g.DB()

	records, _ := db.Model("xy_learning_progress lp").
		LeftJoin("xy_learning_lesson ll", "ll.id = lp.lesson_id").
		Where("lp.child_id", childId).
		Fields("ll.content_type, ll.content_value, COUNT(*) as attempts, AVG(lp.score) as avg_score, SUM(lp.is_passed) as passed_count, ll.id as lesson_id").
		Group("ll.id").
		Having("COUNT(*) >= 2").
		Order("avg_score ASC").
		Limit(10).
		All()

	list := make([]api.ReportWeakContentItem, 0, len(records))
	for _, r := range records {
		list = append(list, api.ReportWeakContentItem{
			ContentType:  r["content_type"].String(),
			ContentValue: r["content_value"].String(),
			Attempts:     r["attempts"].Int(),
			AvgScore:     r["avg_score"].Float64(),
			PassedCount:  r["passed_count"].Int(),
			LessonId:     r["lesson_id"].Uint64(),
		})
	}

	res := &api.ReportChildWeakContentsRes{List: list}
	return res, nil
}