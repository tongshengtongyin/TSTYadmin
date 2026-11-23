package admin

import "github.com/gogf/gf/v2/frame/g"

type EducationStatsReq struct {
	g.Meta `path:"/admin/education/stats" method:"get" tags:"education" summary:"教育统计数据"`
}

type GenderDistItem struct {
	Value int    `json:"value"`
	Name  string `json:"name"`
}

type SchoolTypeDistItem struct {
	Value int    `json:"value"`
	Name  string `json:"name"`
}

type ContentTypeDistItem struct {
	Value int    `json:"value"`
	Name  string `json:"name"`
}

type LearningTrendItem struct {
	Name string `json:"name"`
	Data []int  `json:"data"`
}

type EducationStatsRes struct {
	SchoolCount      int                   `json:"schoolCount"`
	TeacherCount     int                   `json:"teacherCount"`
	ChildCount       int                   `json:"childCount"`
	ParentCount      int                   `json:"parentCount"`
	ClassCount       int                   `json:"classCount"`
	UnitCount        int                   `json:"unitCount"`
	LevelCount       int                   `json:"levelCount"`
	LessonCount      int                   `json:"lessonCount"`
	ActiveChildCount int                   `json:"activeChildCount"`
	GenderDist       []GenderDistItem      `json:"genderDist"`
	SchoolTypeDist   []SchoolTypeDistItem  `json:"schoolTypeDist"`
	ContentTypeDist  []ContentTypeDistItem `json:"contentTypeDist"`
	LearningTrend    []LearningTrendItem   `json:"learningTrend"`
}
