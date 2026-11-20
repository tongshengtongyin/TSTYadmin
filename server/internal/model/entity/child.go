// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import "github.com/gogf/gf/v2/os/gtime"

// Child is the golang structure for table xy_child.
type Child struct {
	Id            uint64     `json:"id"            orm:"id"             description:"主键ID"`
	UserId        uint64     `json:"userId"        orm:"user_id"        description:"关联系统用户ID"`
	ClassDeptId   uint64     `json:"classDeptId"   orm:"class_dept_id"  description:"所属班级部门ID"`
	SchoolDeptId  uint64     `json:"schoolDeptId"  orm:"school_dept_id" description:"所属学校部门ID"`
	ChildNo       string     `json:"childNo"       orm:"child_no"       description:"幼儿编号"`
	Username      string     `json:"username"      orm:"username"       description:"登录用户名"`
	PasswordHash  string     `json:"passwordHash"  orm:"password_hash"  description:"BCrypt密码哈希"`
	FullName      string     `json:"fullName"      orm:"full_name"      description:"姓名"`
	Nickname      string     `json:"nickname"      orm:"nickname"       description:"昵称"`
	Gender        int        `json:"gender"        orm:"gender"         description:"性别:0未知,1男,2女"`
	BirthDate     *gtime.Time `json:"birthDate"     orm:"birth_date"     description:"出生日期"`
	IdCard        string     `json:"idCard"        orm:"id_card"        description:"身份证号"`
	AvatarUrl     string     `json:"avatarUrl"     orm:"avatar_url"     description:"头像地址"`
	Status        int        `json:"status"        orm:"status"         description:"状态:0禁用,1启用"`
	CreateBy      uint64     `json:"createBy"      orm:"create_by"      description:"创建人"`
	CreateTime    uint       `json:"createTime"    orm:"create_time"    description:"创建时间"`
	UpdateTime    uint       `json:"updateTime"    orm:"update_time"    description:"更新时间"`
}
