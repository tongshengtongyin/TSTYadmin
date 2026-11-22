package admin

import "github.com/gogf/gf/v2/frame/g"

type DashboardIndexReq struct {
	g.Meta `path:"/admin/dashboard/index" method:"get" tags:"dashboard" summary:"多角色仪表板数据"`
}

type DashboardIndexRes struct {
	RoleType     string             `json:"roleType"`
	Stats        DashboardStats     `json:"stats"`
	QuickEntries []QuickEntryItem   `json:"quickEntries"`
}

type DashboardStats struct {
	SchoolCount        int     `json:"schoolCount"`
	ChildCount         int     `json:"childCount"`
	ActiveChildCount   int     `json:"activeChildCount"`
	TeacherCount       int     `json:"teacherCount"`
	ClassCount         int     `json:"classCount"`
	ParentCount        int     `json:"parentCount"`
	CoverageRate       float64 `json:"coverageRate"`
	AvgLearningMinutes int     `json:"avgLearningMinutes"`
	TotalStars         int     `json:"totalStars"`
	PendingAuditCount  int     `json:"pendingAuditCount"`
}

type QuickEntryItem struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Icon string `json:"icon"`
}
