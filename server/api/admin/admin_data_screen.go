package admin

import "github.com/gogf/gf/v2/frame/g"

type DataScreenOverviewReq struct {
	g.Meta `path:"/admin/data-screen/overview" method:"get" tags:"data-screen" summary:"数据大屏总览"`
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
	g.Meta   `path:"/admin/data-screen/region-rank" method:"get" tags:"data-screen" summary:"区域排名数据"`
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
	g.Meta   `path:"/admin/data-screen/school-rank" method:"get" tags:"data-screen" summary:"学校排名数据"`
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

type DataScreenPieReq struct {
	g.Meta `path:"/admin/data-screen/pie" method:"get" tags:"data-screen" summary:"饼图-地域园所分布"`
}

type DataScreenPieRes struct {
	List []DataScreenPieItem `json:"list"`
}

type DataScreenPieItem struct {
	Value int    `json:"value"`
	Name  string `json:"name"`
}

type DataScreenLineReq struct {
	g.Meta `path:"/admin/data-screen/line" method:"get" tags:"data-screen" summary:"折线图-小时学习趋势"`
	Days   int `p:"days" json:"days" dc:"查询天数，默认7" v:"between:1,30"`
}

type DataScreenLineRes struct {
	List []DataScreenLineItem `json:"list"`
}

type DataScreenLineItem struct {
	Hour        int `json:"hour"`
	StudyTime   int `json:"studyTime"`
	ActiveCount int `json:"activeCount"`
}

type DataScreenRadarReq struct {
	g.Meta `path:"/admin/data-screen/radar" method:"get" tags:"data-screen" summary:"雷达图-班级5维度"`
}

type DataScreenRadarRes struct {
	List []DataScreenRadarItem `json:"list"`
}

type DataScreenRadarItem struct {
	Value []int  `json:"value"`
	Name  string `json:"name"`
}

type DataScreenBoxplotReq struct {
	g.Meta `path:"/admin/data-screen/boxplot" method:"get" tags:"data-screen" summary:"箱线图-维度分数分布"`
}

type DataScreenBoxplotRes struct {
	List [][]float64 `json:"list"`
}

type DataScreenMapReq struct {
	g.Meta `path:"/admin/data-screen/map" method:"get" tags:"data-screen" summary:"地图-园所分布"`
}

type DataScreenMapRes struct {
	List []DataScreenMapItem `json:"list"`
}

type DataScreenMapItem struct {
	Name  string    `json:"name"`
	Value []float64 `json:"value"`
}

type DataScreenHeatmapReq struct {
	g.Meta `path:"/admin/data-screen/heatmap" method:"get" tags:"data-screen" summary:"热力图-周活跃度"`
	Days   int `p:"days" json:"days" dc:"查询天数，默认7" v:"between:1,30"`
}

type DataScreenHeatmapRes struct {
	List [][]int `json:"list"`
}

type DataScreenFunnelReq struct {
	g.Meta `path:"/admin/data-screen/funnel" method:"get" tags:"data-screen" summary:"漏斗图-学习进度"`
}

type DataScreenFunnelRes struct {
	List []DataScreenFunnelItem `json:"list"`
}

type DataScreenFunnelItem struct {
	Value int    `json:"value"`
	Name  string `json:"name"`
}

type DataScreenSankeyReq struct {
	g.Meta `path:"/admin/data-screen/sankey" method:"get" tags:"data-screen" summary:"桑基图-学习路径"`
}

type DataScreenSankeyRes struct {
	Data  []DataScreenSankeyNode `json:"data"`
	Links []DataScreenSankeyLink `json:"links"`
}

type DataScreenSankeyNode struct {
	Name string `json:"name"`
}

type DataScreenSankeyLink struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Value  int    `json:"value"`
}

type DataScreenBarReq struct {
	g.Meta `path:"/admin/data-screen/bar" method:"get" tags:"data-screen" summary:"柱状图-园所对比"`
	Days   int `p:"days" json:"days" dc:"查询天数，默认7" v:"between:1,30"`
}

type DataScreenBarRes struct {
	SchoolNames  []string `json:"schoolNames"`
	StudyHours   []int    `json:"studyHours"`
	CourseCounts []int    `json:"courseCounts"`
}

type DataScreenScatterReq struct {
	g.Meta `path:"/admin/data-screen/scatter" method:"get" tags:"data-screen" summary:"散点图-维度散点"`
}

type DataScreenScatterRes struct {
	List [][]float64 `json:"list"`
}

type DataScreenGaugeReq struct {
	g.Meta `path:"/admin/data-screen/gauge" method:"get" tags:"data-screen" summary:"仪表盘-综合评分"`
}

type DataScreenGaugeRes struct {
	Value float64 `json:"value"`
	Name  string  `json:"name"`
}

type DataScreenProgressReq struct {
	g.Meta `path:"/admin/data-screen/progress" method:"get" tags:"data-screen" summary:"进度条-课程完成"`
}

type DataScreenProgressRes struct {
	List []DataScreenProgressItem `json:"list"`
}

type DataScreenProgressItem struct {
	Value int    `json:"value"`
	Name  string `json:"name"`
}

type DataScreenTreeReq struct {
	g.Meta `path:"/admin/data-screen/tree" method:"get" tags:"data-screen" summary:"矩形树图-园所规模"`
}

type DataScreenTreeRes struct {
	List []DataScreenTreeItem `json:"list"`
}

type DataScreenTreeItem struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}
