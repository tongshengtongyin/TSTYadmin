package admin

import "github.com/gogf/gf/v2/frame/g"

type ClassChildrenListReq struct {
	g.Meta   `path:"/admin/classes/{classId}/children/list" method:"get" tags:"class-children" summary:"班级幼儿列表"`
	ClassId  uint64 `p:"classId" json:"classId" v:"required"`
	Status   int    `p:"status" json:"status"`
	Username string `p:"username" json:"username"`
	FullName string `p:"fullName" json:"fullName"`
	Page     int    `p:"page" json:"page" v:"between:1,99999"`
	PageSize int    `p:"pageSize" json:"pageSize" v:"between:1,100"`
}

type ClassChildrenListRes struct {
	List  []ClassChildrenItem `json:"list"`
	Total int                 `json:"total"`
}

type ClassChildrenItem struct {
	Id          uint64 `json:"id"`
	ChildNo     string `json:"childNo"`
	Username    string `json:"username"`
	FullName    string `json:"fullName"`
	Gender      int    `json:"gender"`
	Status      int    `json:"status"`
	AvatarUrl   string `json:"avatarUrl"`
	ClassDeptId uint64 `json:"classDeptId"`
}

type ClassChildrenAddReq struct {
	g.Meta  `path:"/admin/classes/{classId}/children/add" method:"post" tags:"class-children" summary:"添加已有幼儿"`
	ClassId uint64 `p:"classId" json:"classId" v:"required"`
	ChildId uint64 `p:"childId" json:"childId" v:"required"`
}

type ClassChildrenAddRes struct {
	Success bool `json:"success"`
}

type ClassChildrenCreateReq struct {
	g.Meta   `path:"/admin/classes/{classId}/children/create" method:"post" tags:"class-children" summary:"创建新幼儿"`
	ClassId  uint64 `p:"classId" json:"classId" v:"required"`
	ChildNo  string `p:"childNo" json:"childNo" v:"required"`
	Username string `p:"username" json:"username" v:"required"`
	FullName string `p:"fullName" json:"fullName" v:"required"`
	Gender   int    `p:"gender" json:"gender" v:"between:0,2"`
	IdCard   string `p:"idCard" json:"idCard"`
	Password string `p:"password" json:"password" v:"required|length:6,20"`
}

type ClassChildrenCreateRes struct {
	ChildId uint64 `json:"childId"`
}

type ClassChildrenRemoveReq struct {
	g.Meta  `path:"/admin/classes/{classId}/children/{childId}" method:"delete" tags:"class-children" summary:"移除幼儿"`
	ClassId uint64 `p:"classId" json:"classId" v:"required"`
	ChildId uint64 `p:"childId" json:"childId" v:"required"`
}

type ClassChildrenRemoveRes struct {
	Success bool `json:"success"`
}

type ClassChildrenChangeStatusReq struct {
	g.Meta   `path:"/admin/classes/{classId}/children/changeStatus" method:"post" tags:"class-children" summary:"修改在班状态"`
	ClassId  uint64 `p:"classId" json:"classId" v:"required"`
	ChildId  uint64 `p:"childId" json:"childId" v:"required"`
	Status   int    `p:"status" json:"status" v:"between:0,1"`
}

type ClassChildrenChangeStatusRes struct {
	Success bool `json:"success"`
}

type ClassChildrenImportTemplateReq struct {
	g.Meta  `path:"/admin/classes/{classId}/children/importTemplate" method:"get" tags:"class-children" summary:"下载导入模板"`
	ClassId uint64 `p:"classId" json:"classId" v:"required"`
}

type ClassChildrenImportTemplateRes struct {
	File []byte `json:"file"`
}

type ClassChildrenImportCheckReq struct {
	g.Meta  `path:"/admin/classes/{classId}/children/import/check" method:"post" tags:"class-children" summary:"导入校验"`
	ClassId uint64 `p:"classId" json:"classId" v:"required"`
}

type ClassChildrenImportCheckRes struct {
	Valid       bool              `json:"valid"`
	TotalRows   int               `json:"totalRows"`
	ValidRows   int               `json:"validRows"`
	ErrorRows   []ImportErrorItem `json:"errorRows"`
	ImportToken string            `json:"importToken"`
}

type ImportErrorItem struct {
	Row     int    `json:"row"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ClassChildrenImportCommitReq struct {
	g.Meta      `path:"/admin/classes/{classId}/children/import/commit" method:"post" tags:"class-children" summary:"导入提交"`
	ClassId     uint64 `p:"classId" json:"classId" v:"required"`
	ImportToken string `p:"importToken" json:"importToken" v:"required"`
}

type ClassChildrenImportCommitRes struct {
	Success bool     `json:"success"`
	Count   int      `json:"count"`
	Errors  []string `json:"errors"`
}

type ClassChildrenExportReq struct {
	g.Meta   `path:"/admin/classes/{classId}/children/export" method:"post" tags:"class-children" summary:"导出幼儿数据"`
	ClassId  uint64   `p:"classId" json:"classId" v:"required"`
	ChildIds []uint64 `p:"childIds" json:"childIds"`
}

type ClassChildrenExportRes struct {
	File []byte `json:"file"`
}
