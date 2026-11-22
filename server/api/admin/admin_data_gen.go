package admin

import "github.com/gogf/gf/v2/frame/g"

type DataGenGenerateLearningReq struct {
	g.Meta `path:"/admin/data-gen/generate-learning" method:"post" tags:"data-gen" summary:"全量生成学习数据"`
}

type DataGenGenerateLearningRes struct {
	Success         bool  `json:"success"`
	ChildrenCount   int   `json:"childrenCount"`
	ProgressCount   int   `json:"progressCount"`
	SummaryCount    int   `json:"summaryCount"`
	TimeCount       int   `json:"timeCount"`
	StatisticsCount int   `json:"statisticsCount"`
	ElapsedMs       int64 `json:"elapsedMs"`
}

type DataGenGenerateLearningPatchReq struct {
	g.Meta   `path:"/admin/data-gen/generate-learning/patch" method:"post" tags:"data-gen" summary:"补丁生成学习数据"`
	ChildIds []uint64 `p:"childIds" json:"childIds" v:"required"`
}

type DataGenGenerateLearningPatchRes struct {
	Success         bool  `json:"success"`
	ChildrenCount   int   `json:"childrenCount"`
	ProgressCount   int   `json:"progressCount"`
	SummaryCount    int   `json:"summaryCount"`
	TimeCount       int   `json:"timeCount"`
	StatisticsCount int   `json:"statisticsCount"`
	ElapsedMs       int64 `json:"elapsedMs"`
}

type DataGenGenerateLearningByClassesReq struct {
	g.Meta          `path:"/admin/data-gen/generate-learning/by-classes" method:"post" tags:"data-gen" summary:"按班级生成学习数据"`
	ClassIds        []uint64 `p:"classIds" json:"classIds" v:"required"`
	StartDate       string   `p:"startDate" json:"startDate" v:"required"`
	EndDate         string   `p:"endDate" json:"endDate" v:"required"`
	CleanupExisting bool     `p:"cleanupExisting" json:"cleanupExisting"`
	CleanupBefore   string   `p:"cleanupBefore" json:"cleanupBefore"`
}

type DataGenGenerateLearningByClassesRes struct {
	Success         bool  `json:"success"`
	ChildrenCount   int   `json:"childrenCount"`
	ProgressCount   int   `json:"progressCount"`
	SummaryCount    int   `json:"summaryCount"`
	TimeCount       int   `json:"timeCount"`
	StatisticsCount int   `json:"statisticsCount"`
	ElapsedMs       int64 `json:"elapsedMs"`
}
