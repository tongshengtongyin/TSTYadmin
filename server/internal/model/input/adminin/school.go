package adminin

type SchoolListInp struct {
	DeptId     uint64 `p:"deptId"     json:"deptId"     dc:"部门ID筛选"`
	SchoolCode string `p:"schoolCode" json:"schoolCode" dc:"学校编码搜索"`
	SchoolType string `p:"schoolType" json:"schoolType" dc:"学校类型筛选"`
	Status     int    `p:"status"     d:"-1" json:"status" dc:"状态:1启用,0禁用,-1全部"`
	Page       int    `p:"page"       d:"1" json:"page" dc:"页码"`
	PageSize   int    `p:"pageSize"   d:"20" json:"pageSize" dc:"每页数量"`
}

type SchoolListItem struct {
	Id          uint64 `json:"id"          dc:"主键ID"`
	DeptId      uint64 `json:"deptId"      dc:"关联部门ID"`
	SchoolCode  string `json:"schoolCode"  dc:"学校编码"`
	SchoolType  string `json:"schoolType"  dc:"学校类型"`
	Address     string `json:"address"     dc:"详细地址"`
	Status      int    `json:"status"      dc:"状态"`
	DeptName    string `json:"deptName"    dc:"学校名称(来自部门表)"`
	ContactPerson string `json:"contactPerson" dc:"联系人"`
	ContactPhone  string `json:"contactPhone"  dc:"联系电话"`
	CreateTime  int    `json:"createTime"  dc:"创建时间"`
	UpdateTime  int    `json:"updateTime"  dc:"更新时间"`
}

type SchoolListModel struct {
	List  []*SchoolListItem `json:"list"  dc:"数据列表"`
	Total int               `json:"total" dc:"总数"`
}

type SchoolDetailInp struct {
	Id uint64 `p:"id" v:"required#学校ID不能为空" json:"id" dc:"学校ID"`
}

type SchoolSaveInp struct {
	Id           uint64 `p:"id"           json:"id"           dc:"学校ID（为空表示新增）"`
	DeptId       uint64 `p:"deptId"       v:"required#部门ID不能为空" json:"deptId"       dc:"关联部门ID"`
	SchoolCode   string `p:"schoolCode"   json:"schoolCode"   dc:"学校编码"`
	SchoolType   string `p:"schoolType"   d:"kindergarten" json:"schoolType" dc:"学校类型"`
	Address      string `p:"address"      json:"address"      dc:"详细地址"`
	Status       int    `p:"status"       d:"1" json:"status" dc:"状态:0禁用,1启用"`
}

type SchoolDeleteInp struct {
	Id uint64 `p:"id" v:"required#学校ID不能为空" json:"id" dc:"学校ID"`
}
