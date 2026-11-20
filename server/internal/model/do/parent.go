// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// Parent is the golang structure of table xy_parent for DAO operations.
type Parent struct {
	g.Meta        `orm:"table:xy_parent, do:true"`
	Id            any
	UserId        any
	ChildId       any
	FullName      any
	Phone         any
	Relationship  any
	AuditStatus   any
	Status        any
	LastLoginTime any
	CreateBy      any
	CreateTime    any
	UpdateTime    any
}
