package app

import "github.com/gogf/gf/v2/frame/g"

// ===================== 学习报告概览 =====================

type ReportOverviewReq struct {
	g.Meta `path:"/api/v1/parent/report/overview" method:"get" tags:"AppParent" summary:"Get report overview"`
	Period string `json:"period"`
}

type ReportOverviewRes struct {
	ChildId       uint64                       `json:"childId"`
	ChildNickname string                       `json:"childNickname"`
	Period        string                       `json:"period"`
	PeriodRange   PeriodRange                  `json:"periodRange"`
	Summary       ReportSummary                `json:"summary"`
	Progress      ReportProgress               `json:"progress"`
	UnitProgress  map[string]UnitProgressDetail `json:"unitProgress"`
	Trend         ReportTrend                  `json:"trend"`
}

type PeriodRange struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

type ReportSummary struct {
	TotalLearningMinutes int     `json:"totalLearningMinutes"`
	TotalAiChatMinutes   int     `json:"totalAiChatMinutes"`
	AvgDailyMinutes      int     `json:"avgDailyMinutes"`
	ActiveDays           int     `json:"activeDays"`
	EarnedStars          int     `json:"earnedStars"`
	AvgScore             float64 `json:"avgScore"`
	LastActivityAt       int64   `json:"lastActivityAt"`
	LastStudyDate        string  `json:"lastStudyDate"`
}

type ReportProgress struct {
	TotalLevels     int     `json:"totalLevels"`
	CompletedLevels int     `json:"completedLevels"`
	CompletionRate  float64 `json:"completionRate"`
}

type UnitProgressDetail struct {
	TotalLevels     int     `json:"totalLevels"`
	CompletedLevels int     `json:"completedLevels"`
	CompletionRate  float64 `json:"completionRate"`
}

type ReportTrend struct {
	LearningMinutes []int    `json:"learningMinutes"`
	Dates           []string `json:"dates"`
}

// ===================== 获取家长资料 =====================

type ParentProfileReq struct {
	g.Meta `path:"/api/v1/parent/profile" method:"get" tags:"AppParent" summary:"Get parent profile"`
}

type ParentProfileRes struct {
	ParentId      uint64       `json:"parentId"`
	ParentName    string       `json:"parentName"`
	Phone         string       `json:"phone"`
	Relationship  string       `json:"relationship"`
	BoundChildren []ChildBrief `json:"boundChildren"`
}
