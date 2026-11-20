package adminin

type ChildListInp struct {
	ClassDeptId  uint64 `p:"classDeptId"  json:"classDeptId"  dc:"班级部门ID筛选"`
	SchoolDeptId uint64 `p:"schoolDeptId" json:"schoolDeptId" dc:"学校部门ID筛选"`
	FullName     string `p:"fullName"     json:"fullName"     dc:"姓名搜索"`
	Gender       int    `p:"gender"       d:"-1" json:"gender" dc:"性别:1男,2女,-1全部"`
	Status       int    `p:"status"       d:"-1" json:"status" dc:"状态:1启用,0禁用,-1全部"`
	Page         int    `p:"page"         d:"1" json:"page" dc:"页码"`
	PageSize     int    `p:"pageSize"     d:"20" json:"pageSize" dc:"每页数量"`
}

type ChildListItem struct {
	Id           uint64 `json:"id"           dc:"主键ID"`
	UserId       uint64 `json:"userId"       dc:"关联系统用户ID"`
	ClassDeptId  uint64 `json:"classDeptId"  dc:"所属班级部门ID"`
	SchoolDeptId uint64 `json:"schoolDeptId" dc:"所属学校部门ID"`
	ClassName    string `json:"className"    dc:"班级名称"`
	SchoolName   string `json:"schoolName"   dc:"学校名称"`
	ChildNo      string `json:"childNo"      dc:"幼儿编号"`
	FullName     string `json:"fullName"     dc:"姓名"`
	Nickname     string `json:"nickname"     dc:"昵称"`
	Gender       int    `json:"gender"       dc:"性别"`
	BirthDate    string `json:"birthDate"    dc:"出生日期"`
	AvatarUrl    string `json:"avatarUrl"    dc:"头像地址"`
	Status       int    `json:"status"       dc:"状态"`
	CreateTime   int    `json:"createTime"   dc:"创建时间"`
	UpdateTime   int    `json:"updateTime"   dc:"更新时间"`
}

type ChildListModel struct {
	List  []*ChildListItem `json:"list"  dc:"数据列表"`
	Total int              `json:"total" dc:"总数"`
}

type ChildDetailInp struct {
	Id uint64 `p:"id" v:"required#幼儿ID不能为空" json:"id" dc:"幼儿ID"`
}

type ChildSaveInp struct {
	Id           uint64 `p:"id"           json:"id"           dc:"幼儿ID（为空表示新增）"`
	UserId       uint64 `p:"userId"       json:"userId"       dc:"关联系统用户ID"`
	ClassDeptId  uint64 `p:"classDeptId"  v:"required#班级部门ID不能为空" json:"classDeptId" dc:"所属班级部门ID"`
	SchoolDeptId uint64 `p:"schoolDeptId" v:"required#学校部门ID不能为空" json:"schoolDeptId" dc:"所属学校部门ID"`
	ChildNo      string `p:"childNo"      json:"childNo"      dc:"幼儿编号"`
	FullName     string `p:"fullName"     v:"required#姓名不能为空" json:"fullName" dc:"姓名"`
	Nickname     string `p:"nickname"     json:"nickname"     dc:"昵称"`
	Gender       int    `p:"gender"       d:"0" json:"gender" dc:"性别:0未知,1男,2女"`
	BirthDate    string `p:"birthDate"    json:"birthDate"    dc:"出生日期"`
	IdCard       string `p:"idCard"       json:"idCard"       dc:"身份证号"`
	AvatarUrl    string `p:"avatarUrl"    json:"avatarUrl"    dc:"头像地址"`
	Status       int    `p:"status"       d:"1" json:"status" dc:"状态:0禁用,1启用"`
}

type ChildDeleteInp struct {
	Id uint64 `p:"id" v:"required#幼儿ID不能为空" json:"id" dc:"幼儿ID"`
}
