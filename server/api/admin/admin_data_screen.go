package admin

import "github.com/gogf/gf/v2/frame/g"

type DataScreenOverviewReq struct {
	g.Meta `path:"/data-screen/overview" method:"get" tags:"data-screen" summary:"数据大屏总览"`
}

type DataScreenOverviewRes struct {
	SchoolCount       int     `json:"schoolCount"`
	ChildCount        int     `json:"childCount"`
	ActiveChildCount  int     `json:"activeChildCount"`
	CoverageRate      float64 `json:"coverageRate"`
	AvgLearningMinutes int    `json:"avgLearningMinutes"`
	TotalLearningMinutes int  `json:"totalLearningMinutes"`
	TeacherCount      int     `json:"teacherCount"`
	ClassCount        int     `json:"classCount"`
	ParentCount       int     `json:"parentCount"`
	AvgScore          float64 `json:"avgScore"`
	TotalStars        int     `json:"totalStars"`
}

type DataScreenRegionRankReq struct {
	g.Meta   `path:"/data-screen/region-rank" method:"get" tags:"data-screen" summary:"区域排名数据"`
	DeptType int    `p:"deptType" json:"deptType" dc:"查询的层级类型:2省,3市,4区,5社区,6学校"`
}

type DataScreenRegionRankRes struct {
	DeptType int                 `json:"deptType"`
	RankList []RegionRankItem    `json:"rankList"`
}

type RegionRankItem struct {
	DeptId             uint64  `json:"deptId"`
	DeptName           string  `json:"deptName"`
	SchoolCount        int     `json:"schoolCount"`
	ChildCount         int     `json:"childCount"`
	ActiveChildCount   int     `json:"activeChildCount"`
	CoverageRate       float64 `json:"coverageRate"`
	AvgLearningMinutes int     `json:"avgLearningMinutes"`
	AvgScore           float64 `json:"avgScore"`
	TotalStars         int     `json:"totalStars"`
}

type DataScreenSchoolRankReq struct {
	g.Meta   `path:"/data-screen/school-rank" method:"get" tags:"data-screen" summary:"学校排名数据"`
	DeptId   uint64 `p:"deptId" json:"deptId" dc:"上级部门ID（区/社区级）"`
}

type DataScreenSchoolRankRes struct {
	RankList []SchoolRankItem `json:"rankList"`
}

type SchoolRankItem struct {
	SchoolDeptId       uint64  `json:"schoolDeptId"`
	SchoolName         string  `json:"schoolName"`
	ChildCount         int     `json:"childCount"`
	ActiveChildCount   int     `json:"activeChildCount"`
	CoverageRate       float64 `json:"coverageRate"`
	AvgLearningMinutes int     `json:"avgLearningMinutes"`
	AvgScore           float64 `json:"avgScore"`
	TotalStars         int     `json:"totalStars"`
	ClassCount         int     `json:"classCount"`
}
