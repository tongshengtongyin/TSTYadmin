package admin

import "github.com/gogf/gf/v2/frame/g"

type ReportExportReq struct {
	g.Meta      `path:"/admin/education/report-export" method:"get" tags:"education" summary:"报表导出"`
	ReportType  string `p:"reportType" json:"reportType" v:"required|in:child,class,school" dc:"报表类型:child幼儿,class班级,school学校"`
	DeptId      uint64 `p:"deptId" json:"deptId" dc:"部门ID（学校/班级部门ID）"`
}

type ReportExportRes struct {
	FileName string `json:"fileName"`
	Content  string `json:"content"`
	Format   string `json:"format"`
}
