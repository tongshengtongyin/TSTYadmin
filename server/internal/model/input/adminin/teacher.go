package adminin

type TeacherListInp struct {
	SchoolDeptId uint64 `p:"schoolDeptId" json:"schoolDeptId" dc:"学校部门ID筛选"`
	FullName     string `p:"fullName"     json:"fullName"     dc:"姓名搜索"`
	Phone        string `p:"phone"        json:"phone"        dc:"手机号搜索"`
	Status       int    `p:"status"       d:"-1" json:"status" dc:"状态:1启用,0禁用,-1全部"`
	Page         int    `p:"page"         d:"1" json:"page" dc:"页码"`
	PageSize     int    `p:"pageSize"     d:"20" json:"pageSize" dc:"每页数量"`
}

type TeacherListItem struct {
	Id            uint64 `json:"id"            dc:"主键ID"`
	UserId        uint64 `json:"userId"        dc:"关联系统用户ID"`
	SchoolDeptId  uint64 `json:"schoolDeptId"  dc:"所属学校部门ID"`
	SchoolName    string `json:"schoolName"    dc:"所属学校名称"`
	TeacherNo     string `json:"teacherNo"     dc:"教师编号"`
	FullName      string `json:"fullName"      dc:"姓名"`
	Phone         string `json:"phone"         dc:"手机号"`
	Email         string `json:"email"         dc:"邮箱"`
	AvatarUrl     string `json:"avatarUrl"     dc:"头像地址"`
	Status        int    `json:"status"        dc:"状态"`
	LastLoginTime int    `json:"lastLoginTime" dc:"最后登录时间"`
	CreateTime    int    `json:"createTime"    dc:"创建时间"`
	UpdateTime    int    `json:"updateTime"    dc:"更新时间"`
}

type TeacherListModel struct {
	List  []*TeacherListItem `json:"list"  dc:"数据列表"`
	Total int                `json:"total" dc:"总数"`
}

type TeacherDetailInp struct {
	Id uint64 `p:"id" v:"required#教师ID不能为空" json:"id" dc:"教师ID"`
}

type TeacherSaveInp struct {
	Id           uint64 `p:"id"           json:"id"           dc:"教师ID（为空表示新增）"`
	UserId       uint64 `p:"userId"       json:"userId"       dc:"关联系统用户ID"`
	SchoolDeptId uint64 `p:"schoolDeptId" v:"required#学校部门ID不能为空" json:"schoolDeptId" dc:"所属学校部门ID"`
	TeacherNo    string `p:"teacherNo"    json:"teacherNo"    dc:"教师编号"`
	FullName     string `p:"fullName"     v:"required#姓名不能为空" json:"fullName" dc:"姓名"`
	Phone        string `p:"phone"        json:"phone"        dc:"手机号"`
	Email        string `p:"email"        v:"email#邮箱格式不正确" json:"email"        dc:"邮箱"`
	AvatarUrl    string `p:"avatarUrl"    json:"avatarUrl"    dc:"头像地址"`
	Status       int    `p:"status"       d:"1" json:"status" dc:"状态:0禁用,1启用"`
}

type TeacherDeleteInp struct {
	Id uint64 `p:"id" v:"required#教师ID不能为空" json:"id" dc:"教师ID"`
}
