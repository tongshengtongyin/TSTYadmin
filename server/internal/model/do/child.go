// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// Child is the golang structure of table xy_child for DAO operations.
type Child struct {
	g.Meta       `orm:"table:xy_child, do:true"`
	Id           any
	UserId       any
	ClassDeptId  any
	SchoolDeptId any
	ChildNo      any
	FullName     any
	Nickname     any
	Gender       any
	BirthDate    any
	IdCard       any
	AvatarUrl    any
	Status       any
	CreateBy     any
	CreateTime   any
	UpdateTime   any
}
