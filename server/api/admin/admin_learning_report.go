package admin

import "github.com/gogf/gf/v2/frame/g"

type LearningReportReq struct {
	g.Meta   `path:"/admin/education/learning-report" method:"get" tags:"education" summary:"学习报告"`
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
	g.Meta      `path:"/admin/education/class-report" method:"get" tags:"education" summary:"班级学习报告"`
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
	g.Meta        `path:"/admin/education/school-report" method:"get" tags:"education" summary:"学校学习报告"`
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

type ReportClassKpiReq struct {
	g.Meta    `path:"/admin/report/class/{classId}/kpi" method:"get" tags:"report" summary:"班级KPI"`
	ClassId   uint64 `p:"classId" json:"classId" v:"required"`
	BeginTime string `p:"beginTime" json:"beginTime"`
	EndTime   string `p:"endTime" json:"endTime"`
}

type ReportClassKpiRes struct {
	AvgScore              float64 `json:"avgScore"`
	MaxScore              int     `json:"maxScore"`
	MinScore              int     `json:"minScore"`
	Attempts              int     `json:"attempts"`
	PassedCount           int     `json:"passedCount"`
	RejectedCount         int     `json:"rejectedCount"`
	TotalStars            int     `json:"totalStars"`
	TotalTimeSpentSeconds int     `json:"totalTimeSpentSeconds"`
}

type ReportClassScoreBucketsReq struct {
	g.Meta  `path:"/admin/report/class/{classId}/scoreBuckets" method:"get" tags:"report" summary:"分数分桶"`
	ClassId uint64 `p:"classId" json:"classId" v:"required"`
}

type ReportClassScoreBucketsRes struct {
	List []ReportScoreBucketItem `json:"list"`
}

type ReportScoreBucketItem struct {
	Bucket string `json:"bucket"`
	Cnt    int    `json:"cnt"`
}

type ReportClassScoreTrendReq struct {
	g.Meta    `path:"/admin/report/class/{classId}/scoreTrend" method:"get" tags:"report" summary:"分数趋势"`
	ClassId   uint64 `p:"classId" json:"classId" v:"required"`
	BeginTime string `p:"beginTime" json:"beginTime"`
	EndTime   string `p:"endTime" json:"endTime"`
}

type ReportClassScoreTrendRes struct {
	List []ReportScoreTrendItem `json:"list"`
}

type ReportScoreTrendItem struct {
	StudyDate string  `json:"studyDate"`
	Attempts  int     `json:"attempts"`
	AvgScore  float64 `json:"avgScore"`
}

type ReportClassRadarReq struct {
	g.Meta  `path:"/admin/report/class/{classId}/radar" method:"get" tags:"report" summary:"班级雷达"`
	ClassId uint64 `p:"classId" json:"classId" v:"required"`
}

type ReportClassRadarRes struct {
	AccuracyScore  float64 `json:"accuracyScore"`
	FluencyScore   float64 `json:"fluencyScore"`
	ToneScore      float64 `json:"toneScore"`
	PhoneScore     float64 `json:"phoneScore"`
	IntegrityScore float64 `json:"integrityScore"`
}

type ReportClassContentTypeCompareReq struct {
	g.Meta  `path:"/admin/report/class/{classId}/contentTypeCompare" method:"get" tags:"report" summary:"内容类型对比"`
	ClassId uint64 `p:"classId" json:"classId" v:"required"`
}

type ReportClassContentTypeCompareRes struct {
	List []ReportContentTypeItem `json:"list"`
}

type ReportContentTypeItem struct {
	ContentType string  `json:"contentType"`
	Attempts    int     `json:"attempts"`
	AvgScore    float64 `json:"avgScore"`
}

type ReportChildDailyReq struct {
	g.Meta    `path:"/admin/report/class/{classId}/child/{childId}/daily" method:"get" tags:"report" summary:"每日学习汇总"`
	ClassId   uint64 `p:"classId" json:"classId" v:"required"`
	ChildId   uint64 `p:"childId" json:"childId" v:"required"`
	BeginDate string `p:"beginDate" json:"beginDate"`
	EndDate   string `p:"endDate" json:"endDate"`
}

type ReportChildDailyRes struct {
	List []ReportChildDailyItem `json:"list"`
}

type ReportChildDailyItem struct {
	StudyDate        string  `json:"studyDate"`
	LessonsCompleted int     `json:"lessonsCompleted"`
	TotalTimeMinutes int     `json:"totalTimeMinutes"`
	AvgScore         float64 `json:"avgScore"`
	StarsEarned      int     `json:"starsEarned"`
}

type ReportChildDiagnosisReq struct {
	g.Meta    `path:"/admin/report/class/{classId}/child/{childId}/diagnosis" method:"get" tags:"report" summary:"幼儿诊断"`
	ClassId   uint64 `p:"classId" json:"classId" v:"required"`
	ChildId   uint64 `p:"childId" json:"childId" v:"required"`
	BeginTime string `p:"beginTime" json:"beginTime"`
	EndTime   string `p:"endTime" json:"endTime"`
}

type ReportChildDiagnosisRes struct {
	ChildId         uint64   `json:"childId"`
	ChildName       string   `json:"childName"`
	AvatarUrl       string   `json:"avatarUrl"`
	LatestScore     int      `json:"latestScore"`
	AvgScore        float64  `json:"avgScore"`
	TotalAttempts   int      `json:"totalAttempts"`
	PassedCount     int      `json:"passedCount"`
	TotalStars      int      `json:"totalStars"`
	AccuracyScore   float64  `json:"accuracyScore"`
	FluencyScore    float64  `json:"fluencyScore"`
	ToneScore       float64  `json:"toneScore"`
	PhoneScore      float64  `json:"phoneScore"`
	IntegrityScore  float64  `json:"integrityScore"`
	DiagnosisTags   []string `json:"diagnosisTags"`
	Suggestion      string   `json:"suggestion"`
}

type ReportChildWeakContentsReq struct {
	g.Meta  `path:"/admin/report/class/{classId}/child/{childId}/weakContents" method:"get" tags:"report" summary:"薄弱内容"`
	ClassId uint64 `p:"classId" json:"classId" v:"required"`
	ChildId uint64 `p:"childId" json:"childId" v:"required"`
}

type ReportChildWeakContentsRes struct {
	List []ReportWeakContentItem `json:"list"`
}

type ReportWeakContentItem struct {
	ContentType  string  `json:"contentType"`
	ContentValue string  `json:"contentValue"`
	Attempts     int     `json:"attempts"`
	AvgScore     float64 `json:"avgScore"`
	PassedCount  int     `json:"passedCount"`
	LessonId     uint64  `json:"lessonId"`
}
