package admin

import "github.com/gogf/gf/v2/frame/g"

type LearningReportReq struct {
	g.Meta   `path:"/education/learning-report" method:"get" tags:"education" summary:"学习报告"`
	ChildId  uint64 `p:"childId" json:"childId" dc:"幼儿ID"`
}

type LearningReportRes struct {
	ChildId               uint64                  `json:"childId"`
	ChildName             string                  `json:"childName"`
	TotalLessons          int                     `json:"totalLessons"`
	TotalStars            int                     `json:"totalStars"`
	AvgScore              int                     `json:"avgScore"`
	TotalMinutes          int                     `json:"totalMinutes"`
	ConsecutiveDays       int                     `json:"consecutiveDays"`
	LongestStreakDays     int                     `json:"longestStreakDays"`
	TotalLevelsCompleted  int                     `json:"totalLevelsCompleted"`
	TotalUnitsCompleted   int                     `json:"totalUnitsCompleted"`
	LevelProgress         []ReportLevelProgress   `json:"levelProgress"`
}

type ReportLevelProgress struct {
	LevelId    uint64 `json:"levelId"`
	LevelName  string `json:"levelName"`
	UnitId     uint64 `json:"unitId"`
	UnitName   string `json:"unitName"`
	Status     string `json:"status"`
	BestScore  int    `json:"bestScore"`
	BestStars  int    `json:"bestStars"`
}

type ClassLearningReportReq struct {
	g.Meta      `path:"/education/class-report" method:"get" tags:"education" summary:"班级学习报告"`
	ClassDeptId uint64 `p:"classDeptId" json:"classDeptId" dc:"班级部门ID"`
}

type ClassLearningReportRes struct {
	ClassDeptId   uint64                 `json:"classDeptId"`
	ClassName     string                 `json:"className"`
	TotalChildren int                    `json:"totalChildren"`
	ActiveChildren int                   `json:"activeChildren"`
	TotalLessons  int                    `json:"totalLessons"`
	TotalStars    int                    `json:"totalStars"`
	AvgScore      int                    `json:"avgScore"`
	TotalMinutes  int                    `json:"totalMinutes"`
	ChildReports  []ClassChildReportItem `json:"childReports"`
}

type ClassChildReportItem struct {
	ChildId         uint64 `json:"childId"`
	ChildName       string `json:"childName"`
	TotalLessons    int    `json:"totalLessons"`
	TotalStars      int    `json:"totalStars"`
	AvgScore        int    `json:"avgScore"`
	TotalMinutes    int    `json:"totalMinutes"`
	ConsecutiveDays int    `json:"consecutiveDays"`
}

type SchoolLearningReportReq struct {
	g.Meta        `path:"/education/school-report" method:"get" tags:"education" summary:"学校学习报告"`
	SchoolDeptId  uint64 `p:"schoolDeptId" json:"schoolDeptId" dc:"学校部门ID"`
}

type SchoolLearningReportRes struct {
	SchoolDeptId    uint64                  `json:"schoolDeptId"`
	SchoolName      string                  `json:"schoolName"`
	TotalChildren   int                     `json:"totalChildren"`
	ActiveChildren  int                     `json:"activeChildren"`
	TotalLessons    int                     `json:"totalLessons"`
	TotalStars      int                     `json:"totalStars"`
	AvgScore        int                     `json:"avgScore"`
	TotalMinutes    int                     `json:"totalMinutes"`
	ClassReports    []SchoolClassReportItem `json:"classReports"`
}

type SchoolClassReportItem struct {
	ClassDeptId     uint64 `json:"classDeptId"`
	ClassName       string `json:"className"`
	TotalChildren   int    `json:"totalChildren"`
	ActiveChildren  int    `json:"activeChildren"`
	TotalLessons    int    `json:"totalLessons"`
	TotalStars      int    `json:"totalStars"`
	AvgScore        int    `json:"avgScore"`
	TotalMinutes    int    `json:"totalMinutes"`
}
