package admin

import "github.com/gogf/gf/v2/frame/g"

type LearningProgressListReq struct {
	g.Meta    `path:"/admin/education/learning-progress" method:"get" tags:"education" summary:"学习进度列表"`
	ChildId   uint64 `p:"childId" json:"childId" dc:"幼儿ID筛选"`
	UnitId    uint64 `p:"unitId" json:"unitId" dc:"单元ID筛选"`
	LevelId   uint64 `p:"levelId" json:"levelId" dc:"关卡ID筛选"`
	Page      int    `p:"page" d:"1" json:"page" dc:"页码"`
	PageSize  int    `p:"pageSize" d:"20" json:"pageSize" dc:"每页数量"`
}

type LearningProgressListRes struct {
	List  []LearningProgressListItem `json:"list"`
	Total int                        `json:"total"`
}

type LearningProgressListItem struct {
	Id              uint64 `json:"id"`
	ChildId         uint64 `json:"childId"`
	ChildName       string `json:"childName"`
	LessonId        uint64 `json:"lessonId"`
	LevelId         uint64 `json:"levelId"`
	UnitId          uint64 `json:"unitId"`
	Score           int    `json:"score"`
	AccuracyScore   int    `json:"accuracyScore"`
	FluencyScore    int    `json:"fluencyScore"`
	ToneScore       int    `json:"toneScore"`
	PhoneScore      int    `json:"phoneScore"`
	IntegrityScore  int    `json:"integrityScore"`
	Stars           int    `json:"stars"`
	IsPassed        int    `json:"isPassed"`
	DurationSeconds int    `json:"durationSeconds"`
	CompletedTime   int    `json:"completedTime"`
}
