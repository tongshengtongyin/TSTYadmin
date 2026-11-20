// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Teacher is the golang structure for table xy_teacher.
type Teacher struct {
	Id            uint64 `json:"id"            orm:"id"             description:"主键ID"`
	UserId        uint64 `json:"userId"        orm:"user_id"        description:"关联系统用户ID"`
	SchoolDeptId  uint64 `json:"schoolDeptId"  orm:"school_dept_id" description:"所属学校部门ID"`
	TeacherNo     string `json:"teacherNo"     orm:"teacher_no"     description:"教师编号"`
	FullName      string `json:"fullName"      orm:"full_name"      description:"姓名"`
	Phone         string `json:"phone"         orm:"phone"          description:"手机号"`
	Email         string `json:"email"         orm:"email"          description:"邮箱"`
	AvatarUrl     string `json:"avatarUrl"     orm:"avatar_url"     description:"头像地址"`
	Status        int    `json:"status"        orm:"status"         description:"状态:0禁用,1启用"`
	LastLoginTime uint   `json:"lastLoginTime" orm:"last_login_time" description:"最后登录时间"`
	CreateBy      uint64 `json:"createBy"      orm:"create_by"      description:"创建人"`
	CreateTime    uint   `json:"createTime"    orm:"create_time"    description:"创建时间"`
	UpdateTime    uint   `json:"updateTime"    orm:"update_time"    description:"更新时间"`
}
