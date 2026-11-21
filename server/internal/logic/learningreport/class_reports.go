package learningreport

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	api "xygo/api/admin"
)

func (s *sLearningReport) GetClassKpi(ctx context.Context, classId uint64, beginTime, endTime string) (*api.ReportClassKpiRes, error) {
	if err := checkReportPermission(ctx, classId); err != nil {
		return nil, err
	}

	beginTs, endTs := parseTimeRange(beginTime, endTime)
	db := g.DB()

	query := db.Model("xy_learning_progress lp").
		LeftJoin("xy_child c", "c.id = lp.child_id").
		Where("c.class_dept_id", classId).
		Fields("AVG(lp.score) as avg_score, MAX(lp.score) as max_score, MIN(lp.score) as min_score, COUNT(*) as attempts, SUM(lp.is_passed) as passed_count, SUM(lp.is_rejected) as rejected_count, SUM(lp.stars) as total_stars, SUM(lp.duration_seconds) as total_duration")

	if beginTs > 0 {
		query = query.Where("lp.completed_time >= ?", beginTs)
	}
	if endTs > 0 {
		query = query.Where("lp.completed_time < ?", endTs)
	}

	record, _ := query.One()

	res := &api.ReportClassKpiRes{
		AvgScore:              record["avg_score"].Float64(),
		MaxScore:              record["max_score"].Int(),
		MinScore:              record["min_score"].Int(),
		Attempts:              record["attempts"].Int(),
		PassedCount:           record["passed_count"].Int(),
		RejectedCount:         record["rejected_count"].Int(),
		TotalStars:            record["total_stars"].Int(),
		TotalTimeSpentSeconds: record["total_duration"].Int(),
	}
	return res, nil
}

func (s *sLearningReport) GetClassScoreBuckets(ctx context.Context, classId uint64) (*api.ReportClassScoreBucketsRes, error) {
	if err := checkReportPermission(ctx, classId); err != nil {
		return nil, err
	}

	db := g.DB()

	records, _ := db.Model("xy_learning_progress lp").
		LeftJoin("xy_child c", "c.id = lp.child_id").
		Where("c.class_dept_id", classId).
		Fields("CASE WHEN lp.score < 60 THEN '0-59' WHEN lp.score < 70 THEN '60-69' WHEN lp.score < 80 THEN '70-79' WHEN lp.score < 90 THEN '80-89' ELSE '90-100' END as bucket, COUNT(*) as cnt").
		Group("bucket").
		All()

	bucketMap := make(map[string]int)
	for _, r := range records {
		bucketMap[r["bucket"].String()] = r["cnt"].Int()
	}

	list := []api.ReportScoreBucketItem{
		{Bucket: "0-59", Cnt: bucketMap["0-59"]},
		{Bucket: "60-69", Cnt: bucketMap["60-69"]},
		{Bucket: "70-79", Cnt: bucketMap["70-79"]},
		{Bucket: "80-89", Cnt: bucketMap["80-89"]},
		{Bucket: "90-100", Cnt: bucketMap["90-100"]},
	}

	res := &api.ReportClassScoreBucketsRes{List: list}
	return res, nil
}

func (s *sLearningReport) GetClassScoreTrend(ctx context.Context, classId uint64, beginTime, endTime string) (*api.ReportClassScoreTrendRes, error) {
	if err := checkReportPermission(ctx, classId); err != nil {
		return nil, err
	}

	beginTs, endTs := parseTimeRange(beginTime, endTime)
	db := g.DB()

	query := db.Model("xy_learning_progress lp").
		LeftJoin("xy_child c", "c.id = lp.child_id").
		Where("c.class_dept_id", classId).
		Fields("DATE(FROM_UNIXTIME(lp.completed_time)) as study_date, COUNT(*) as attempts, AVG(lp.score) as avg_score").
		Group("study_date").
		Order("study_date")

	if beginTs > 0 {
		query = query.Where("lp.completed_time >= ?", beginTs)
	}
	if endTs > 0 {
		query = query.Where("lp.completed_time < ?", endTs)
	}

	records, _ := query.All()

	list := make([]api.ReportScoreTrendItem, 0, len(records))
	for _, r := range records {
		list = append(list, api.ReportScoreTrendItem{
			StudyDate: r["study_date"].String(),
			Attempts:  r["attempts"].Int(),
			AvgScore:  r["avg_score"].Float64(),
		})
	}

	res := &api.ReportClassScoreTrendRes{List: list}
	return res, nil
}

func (s *sLearningReport) GetClassRadar(ctx context.Context, classId uint64) (*api.ReportClassRadarRes, error) {
	if err := checkReportPermission(ctx, classId); err != nil {
		return nil, err
	}

	db := g.DB()

	record, _ := db.Model("xy_learning_progress lp").
		LeftJoin("xy_child c", "c.id = lp.child_id").
		Where("c.class_dept_id", classId).
		Fields("AVG(lp.accuracy_score) as accuracy, AVG(lp.fluency_score) as fluency, AVG(lp.tone_score) as tone, AVG(lp.phone_score) as phone, AVG(lp.integrity_score) as integrity").
		One()

	res := &api.ReportClassRadarRes{
		AccuracyScore:  record["accuracy"].Float64(),
		FluencyScore:   record["fluency"].Float64(),
		ToneScore:      record["tone"].Float64(),
		PhoneScore:     record["phone"].Float64(),
		IntegrityScore: record["integrity"].Float64(),
	}
	return res, nil
}

func (s *sLearningReport) GetClassContentTypeCompare(ctx context.Context, classId uint64) (*api.ReportClassContentTypeCompareRes, error) {
	if err := checkReportPermission(ctx, classId); err != nil {
		return nil, err
	}

	db := g.DB()

	records, _ := db.Model("xy_learning_progress lp").
		LeftJoin("xy_child c", "c.id = lp.child_id").
		LeftJoin("xy_learning_lesson ll", "ll.id = lp.lesson_id").
		Where("c.class_dept_id", classId).
		Fields("ll.content_type, COUNT(*) as attempts, AVG(lp.score) as avg_score").
		Group("ll.content_type").
		All()

	list := make([]api.ReportContentTypeItem, 0, len(records))
	for _, r := range records {
		list = append(list, api.ReportContentTypeItem{
			ContentType: r["content_type"].String(),
			Attempts:    r["attempts"].Int(),
			AvgScore:    r["avg_score"].Float64(),
		})
	}

	res := &api.ReportClassContentTypeCompareRes{List: list}
	return res, nil
}