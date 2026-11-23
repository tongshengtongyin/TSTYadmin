package educationstats

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	api "xygo/api/admin"
	"xygo/internal/service"
)

type sEducationStats struct{}

func init() {
	service.RegisterEducationStats(NewEducationStats())
}

func NewEducationStats() *sEducationStats {
	return &sEducationStats{}
}

func (s *sEducationStats) GetStats(ctx context.Context) (res *api.EducationStatsRes, err error) {
	db := g.DB()

	schoolCount, _ := db.Model("xy_school_info").Where("status", 1).Count()
	teacherCount, _ := db.Model("xy_teacher").Where("status", 1).Count()
	childCount, _ := db.Model("xy_child").Where("status", 1).Count()
	parentCount, _ := db.Model("xy_parent").Where("status", 1).Count()
	classCount, _ := db.Model("xy_class_info").Where("status", 1).Count()
	unitCount, _ := db.Model("xy_learning_unit").Where("status", 1).Count()
	levelCount, _ := db.Model("xy_learning_level").Where("status", 1).Count()
	lessonCount, _ := db.Model("xy_learning_lesson").Where("status", 1).Count()
	activeChildCount, _ := db.Model("xy_child_learning_stats").Where("last_learning_date IS NOT NULL").Count()

	genderDist := s.getGenderDist(ctx)
	schoolTypeDist := s.getSchoolTypeDist(ctx)
	contentTypeDist := s.getContentTypeDist(ctx)
	learningTrend := s.getLearningTrend(ctx)

	return &api.EducationStatsRes{
		SchoolCount:      schoolCount,
		TeacherCount:     teacherCount,
		ChildCount:       childCount,
		ParentCount:      parentCount,
		ClassCount:       classCount,
		UnitCount:        unitCount,
		LevelCount:       levelCount,
		LessonCount:      lessonCount,
		ActiveChildCount: activeChildCount,
		GenderDist:       genderDist,
		SchoolTypeDist:   schoolTypeDist,
		ContentTypeDist:  contentTypeDist,
		LearningTrend:    learningTrend,
	}, nil
}

func (s *sEducationStats) getGenderDist(ctx context.Context) []api.GenderDistItem {
	db := g.DB()
	var rows []struct {
		Gender int `json:"gender"`
		Count  int `json:"count"`
	}
	_ = db.Model("xy_child").
		Where("status", 1).
		Fields("gender, COUNT(*) as count").
		Group("gender").
		Scan(&rows)

	genderMap := map[int]string{0: "未知", 1: "男", 2: "女"}
	result := make([]api.GenderDistItem, 0, 3)
	for _, g := range []int{1, 2, 0} {
		count := 0
		for _, r := range rows {
			if r.Gender == g {
				count = r.Count
				break
			}
		}
		result = append(result, api.GenderDistItem{
			Value: count,
			Name:  genderMap[g],
		})
	}
	return result
}

func (s *sEducationStats) getSchoolTypeDist(ctx context.Context) []api.SchoolTypeDistItem {
	db := g.DB()
	var rows []struct {
		SchoolType string `json:"schoolType"`
		Count      int    `json:"count"`
	}
	_ = db.Model("xy_school_info").
		Where("status", 1).
		Fields("school_type, COUNT(*) as count").
		Group("school_type").
		Scan(&rows)

	typeMap := map[string]string{
		"kindergarten": "幼儿园",
		"nursery":      "托育机构",
		"preschool":    "学前班",
	}
	result := make([]api.SchoolTypeDistItem, 0, len(typeMap))
	for _, key := range []string{"kindergarten", "nursery", "preschool"} {
		count := 0
		for _, r := range rows {
			if r.SchoolType == key {
				count = r.Count
				break
			}
		}
		result = append(result, api.SchoolTypeDistItem{
			Value: count,
			Name:  typeMap[key],
		})
	}
	return result
}

func (s *sEducationStats) getContentTypeDist(ctx context.Context) []api.ContentTypeDistItem {
	db := g.DB()
	var rows []struct {
		UnitType string `json:"unitType"`
		Count    int    `json:"count"`
	}
	_ = db.Model("xy_learning_unit").
		Where("status", 1).
		Fields("unit_type, COUNT(*) as count").
		Group("unit_type").
		Scan(&rows)

	typeMap := map[string]string{
		"pinyin":    "拼音",
		"hanzi":     "汉字",
		"word":      "词语",
		"sentence":  "句子",
		"story":     "故事",
		"normal":    "普通",
	}
	orderedKeys := []string{"pinyin", "hanzi", "word", "sentence", "story"}
	result := make([]api.ContentTypeDistItem, 0, len(orderedKeys))
	for _, key := range orderedKeys {
		count := 0
		for _, r := range rows {
			if r.UnitType == key {
				count = r.Count
				break
			}
		}
		result = append(result, api.ContentTypeDistItem{
			Value: count,
			Name:  typeMap[key],
		})
	}
	return result
}

func (s *sEducationStats) getLearningTrend(ctx context.Context) []api.LearningTrendItem {
	db := g.DB()

	now := gtime.Now()
	dates := make([]string, 7)
	for i := 6; i >= 0; i-- {
		t := now.AddDate(0, 0, -i)
		dates[6-i] = t.Format("Y-m-d")
	}

	learnCounts := make([]int, 7)
	completionCounts := make([]int, 7)

	var rows []struct {
		SummaryDate string `json:"summaryDate"`
		LessonSum   int    `json:"lessonSum"`
	}
	_ = db.Model("xy_daily_learning_summary").
		Where("summary_date >= ?", dates[0]).
		Where("summary_date <= ?", dates[6]).
		Fields("summary_date, SUM(lesson_count) as lessonSum").
		Group("summary_date").
		Scan(&rows)

	rowMap := make(map[string]int, len(rows))
	for _, r := range rows {
		rowMap[r.SummaryDate] = r.LessonSum
	}

	for i, d := range dates {
		if v, ok := rowMap[d]; ok {
			learnCounts[i] = v
			completionCounts[i] = v
		}
	}

	return []api.LearningTrendItem{
		{Name: "学习人数", Data: learnCounts},
		{Name: "完成关卡数", Data: completionCounts},
	}
}
