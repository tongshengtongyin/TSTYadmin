// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// AdminDept is the golang structure of table xy_admin_dept for DAO operations like Where/Data.
type AdminDept struct {
	g.Meta        `orm:"table:xy_admin_dept, do:true"`
	Id            any
	ParentId      any
	DeptType      any
	RegionCode    any
	Name          any
	Sort          any
	Status        any
	ContactPerson any
	ContactPhone  any
	LogoUrl       any
	Description   any
	Remark        any
	CreateBy      any
	CreateTime    any
	UpdateTime    any
}
