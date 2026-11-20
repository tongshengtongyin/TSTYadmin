// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// Teacher is the golang structure of table xy_teacher for DAO operations.
type Teacher struct {
	g.Meta        `orm:"table:xy_teacher, do:true"`
	Id            any
	UserId        any
	SchoolDeptId  any
	TeacherNo     any
	FullName      any
	Phone         any
	Email         any
	AvatarUrl     any
	Status        any
	LastLoginTime any
	CreateBy      any
	CreateTime    any
	UpdateTime    any
}
