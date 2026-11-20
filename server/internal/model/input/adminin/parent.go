package adminin

type ParentListInp struct {
	ChildId      uint64 `p:"childId"      json:"childId"      dc:"幼儿ID筛选"`
	FullName     string `p:"fullName"     json:"fullName"     dc:"姓名搜索"`
	Phone        string `p:"phone"        json:"phone"        dc:"手机号搜索"`
	Relationship string `p:"relationship" json:"relationship" dc:"关系筛选"`
	Status       int    `p:"status"       d:"-1" json:"status" dc:"状态:1启用,0禁用,-1全部"`
	Page         int    `p:"page"         d:"1" json:"page" dc:"页码"`
	PageSize     int    `p:"pageSize"     d:"20" json:"pageSize" dc:"每页数量"`
}

type ParentListItem struct {
	Id            uint64 `json:"id"            dc:"主键ID"`
	UserId        uint64 `json:"userId"        dc:"关联系统用户ID"`
	ChildId       uint64 `json:"childId"       dc:"关联幼儿ID"`
	ChildName     string `json:"childName"     dc:"幼儿姓名"`
	FullName      string `json:"fullName"      dc:"家长姓名"`
	Phone         string `json:"phone"         dc:"手机号"`
	Relationship  string `json:"relationship"  dc:"与幼儿关系"`
	Status        int    `json:"status"        dc:"状态"`
	LastLoginTime int    `json:"lastLoginTime" dc:"最后登录时间"`
	CreateTime    int    `json:"createTime"    dc:"创建时间"`
	UpdateTime    int    `json:"updateTime"    dc:"更新时间"`
}

type ParentListModel struct {
	List  []*ParentListItem `json:"list"  dc:"数据列表"`
	Total int               `json:"total" dc:"总数"`
}

type ParentDetailInp struct {
	Id uint64 `p:"id" v:"required#家长ID不能为空" json:"id" dc:"家长ID"`
}

type ParentSaveInp struct {
	Id           uint64 `p:"id"           json:"id"           dc:"家长ID（为空表示新增）"`
	UserId       uint64 `p:"userId"       json:"userId"       dc:"关联系统用户ID"`
	ChildId      uint64 `p:"childId"      v:"required#幼儿ID不能为空" json:"childId" dc:"关联幼儿ID"`
	FullName     string `p:"fullName"     v:"required#姓名不能为空" json:"fullName" dc:"姓名"`
	Phone        string `p:"phone"        v:"required#手机号不能为空" json:"phone" dc:"手机号"`
	Relationship string `p:"relationship" v:"required#关系不能为空" json:"relationship" dc:"与幼儿关系"`
	Status       int    `p:"status"       d:"1" json:"status" dc:"状态:0禁用,1启用"`
}

type ParentDeleteInp struct {
	Id uint64 `p:"id" v:"required#家长ID不能为空" json:"id" dc:"家长ID"`
}
