package datascreen

import (
	"context"
	"encoding/json"
	"math"
	"sort"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	api "xygo/api/admin"
	"xygo/internal/middleware"
)

func (s *sDataScreen) GetBoxplot(ctx context.Context) (*api.DataScreenBoxplotRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "boxplot")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenBoxplotRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	dimensions := []string{"accuracy_score", "fluency_score", "tone_score", "phone_score", "integrity_score"}

	list := make([][]float64, 0, 5)
	for _, dim := range dimensions {
		query := db.Model("xy_learning_progress lp").
			LeftJoin("xy_child c", "c.id = lp.child_id").
			Where("c.status", 1).
			Fields("lp." + dim + " as score")

		if visibleDeptIds != nil {
			query = query.Where("c.school_dept_id", visibleDeptIds)
		}

		records, _ := query.All()
		scores := make([]float64, 0, len(records))
		for _, r := range records {
			v := r["score"].Float64()
			if v > 0 {
				scores = append(scores, v)
			}
		}

		if len(scores) == 0 {
			list = append(list, []float64{0, 0, 0, 0, 0})
			continue
		}

		sort.Float64s(scores)
		minVal := scores[0]
		maxVal := scores[len(scores)-1]
		q1 := percentile(scores, 25)
		median := percentile(scores, 50)
		q3 := percentile(scores, 75)

		list = append(list, []float64{minVal, q1, median, q3, maxVal})
	}

	res := &api.DataScreenBoxplotRes{List: list}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	index := p / 100 * float64(len(sorted)-1)
	lower := int(math.Floor(index))
	upper := int(math.Ceil(index))
	if lower == upper {
		return sorted[lower]
	}
	weight := index - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

func (s *sDataScreen) GetHeatmap(ctx context.Context, days int) (*api.DataScreenHeatmapRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "heatmap")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenHeatmapRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	beginDate := gtime.Now().AddDate(0, 0, -days).Format("Y-m-d")

	query := db.Model("xy_daily_learning_summary dls").
		LeftJoin("xy_child c", "c.id = dls.child_id").
		Where("dls.summary_date >= ?", beginDate).
		Fields("DAYOFWEEK(dls.summary_date) - 1 as day_idx, CEIL(DATEDIFF(dls.summary_date, ?) / 7) as week_idx, COUNT(DISTINCT dls.child_id) as active_count", beginDate).
		Group("day_idx, week_idx")

	if visibleDeptIds != nil {
		query = query.Where("c.school_dept_id", visibleDeptIds)
	}

	records, _ := query.All()

	list := make([][]int, 0, len(records))
	for _, r := range records {
		dayIdx := r["day_idx"].Int()
		weekIdx := r["week_idx"].Int()
		value := r["active_count"].Int()
		if dayIdx >= 0 && dayIdx <= 6 && weekIdx >= 0 {
			list = append(list, []int{dayIdx, weekIdx, value})
		}
	}

	res := &api.DataScreenHeatmapRes{List: list}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetFunnel(ctx context.Context) (*api.DataScreenFunnelRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "funnel")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenFunnelRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	childQuery := db.Model("xy_child").Where("status", 1)
	if visibleDeptIds != nil {
		childQuery = childQuery.Where("school_dept_id", visibleDeptIds)
	}
	totalRegistered, _ := childQuery.Count()

	threshold := gtime.Now().AddDate(0, 0, -30).Unix()
	activeQuery := db.Model("xy_child_learning_stats cls").
		LeftJoin("xy_child c", "c.id = cls.child_id").
		Where("c.status", 1).
		Where("cls.last_learning_date >= ?", threshold)
	if visibleDeptIds != nil {
		activeQuery = activeQuery.Where("c.school_dept_id", visibleDeptIds)
	}
	totalActive, _ := activeQuery.Count()

	passedQuery := db.Model("xy_child_learning_stats cls").
		LeftJoin("xy_child c", "c.id = cls.child_id").
		Where("c.status", 1).
		Where("cls.avg_score >= ?", 60)
	if visibleDeptIds != nil {
		passedQuery = passedQuery.Where("c.school_dept_id", visibleDeptIds)
	}
	totalPassed, _ := passedQuery.Count()

	completedQuery := db.Model("xy_child_learning_stats cls").
		LeftJoin("xy_child c", "c.id = cls.child_id").
		Where("c.status", 1).
		Where("cls.total_levels_completed > ?", 0)
	if visibleDeptIds != nil {
		completedQuery = completedQuery.Where("c.school_dept_id", visibleDeptIds)
	}
	totalCompleted, _ := completedQuery.Count()

	excellentQuery := db.Model("xy_child_learning_stats cls").
		LeftJoin("xy_child c", "c.id = cls.child_id").
		Where("c.status", 1).
		Where("cls.avg_score >= ?", 85)
	if visibleDeptIds != nil {
		excellentQuery = excellentQuery.Where("c.school_dept_id", visibleDeptIds)
	}
	totalExcellent, _ := excellentQuery.Count()

	list := []api.DataScreenFunnelItem{
		{Value: totalRegistered, Name: "注册幼儿"},
		{Value: totalActive, Name: "活跃幼儿"},
		{Value: totalPassed, Name: "学习达标"},
		{Value: totalCompleted, Name: "课程完成"},
		{Value: totalExcellent, Name: "优秀评价"},
	}

	res := &api.DataScreenFunnelRes{List: list}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetBar(ctx context.Context, days int) (*api.DataScreenBarRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "bar")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenBarRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	beginDate := gtime.Now().AddDate(0, 0, -days).Format("Y-m-d")

	query := db.Model("xy_admin_dept d").
		LeftJoin("xy_child c", "c.school_dept_id = d.id").
		LeftJoin("xy_daily_learning_time dlt", "dlt.child_id = c.id AND dlt.record_date >= ?", beginDate).
		LeftJoin("xy_learning_progress lp", "lp.child_id = c.id AND lp.completed_time >= ?", gtime.Now().AddDate(0, 0, -days).Format("Y-m-d")).
		Where("d.dept_type", 6).
		Where("d.status", 1).
		Fields("d.name, COALESCE(SUM(dlt.total_seconds), 0) as total_seconds, COUNT(DISTINCT lp.id) as course_count").
		Group("d.id")

	if visibleDeptIds != nil {
		query = query.Where("d.id", visibleDeptIds)
	}

	records, _ := query.All()

	schoolNames := make([]string, 0, len(records))
	studyHours := make([]int, 0, len(records))
	courseCounts := make([]int, 0, len(records))
	for _, r := range records {
		schoolNames = append(schoolNames, r["name"].String())
		studyHours = append(studyHours, r["total_seconds"].Int()/3600)
		courseCounts = append(courseCounts, r["course_count"].Int())
	}

	res := &api.DataScreenBarRes{
		SchoolNames:  schoolNames,
		StudyHours:   studyHours,
		CourseCounts: courseCounts,
	}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetScatter(ctx context.Context) (*api.DataScreenScatterRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "scatter")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenScatterRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	query := db.Model("xy_learning_progress lp").
		LeftJoin("xy_child_learning_stats cls", "cls.child_id = lp.child_id").
		LeftJoin("xy_child c", "c.id = lp.child_id").
		Where("c.status", 1).
		Fields("lp.accuracy_score, lp.fluency_score, COALESCE(cls.consecutive_days, 0) as consecutive_days")

	if visibleDeptIds != nil {
		query = query.Where("c.school_dept_id", visibleDeptIds)
	}

	records, _ := query.All()

	list := make([][]float64, 0, len(records))
	for _, r := range records {
		accuracy := r["accuracy_score"].Float64()
		fluency := r["fluency_score"].Float64()
		days := r["consecutive_days"].Float64()
		if accuracy > 0 && fluency > 0 {
			list = append(list, []float64{accuracy, fluency, days})
		}
	}

	res := &api.DataScreenScatterRes{List: list}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetProgress(ctx context.Context) (*api.DataScreenProgressRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "progress")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenProgressRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	query := db.Model("xy_learning_lesson ll").
		LeftJoin("xy_learning_progress lp", "lp.lesson_id = ll.id").
		LeftJoin("xy_child c", "c.id = lp.child_id").
		Where("ll.status", 1).
		Fields("ll.content_value, COUNT(DISTINCT lp.id) as total, SUM(CASE WHEN lp.is_passed = 1 THEN 1 ELSE 0 END) as passed").
		Group("ll.id")

	if visibleDeptIds != nil {
		query = query.Where("c.school_dept_id", visibleDeptIds)
	}

	records, _ := query.All()

	list := make([]api.DataScreenProgressItem, 0, len(records))
	for _, r := range records {
		total := r["total"].Int()
		passed := r["passed"].Int()
		rate := 0
		if total > 0 {
			rate = passed * 100 / total
		}
		name := r["content_value"].String()
		if name == "" {
			continue
		}
		list = append(list, api.DataScreenProgressItem{
			Value: rate,
			Name:  name,
		})
	}

	res := &api.DataScreenProgressRes{List: list}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}