// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// SchoolInfo is the golang structure of table xy_school_info for DAO operations.
type SchoolInfo struct {
	g.Meta      `orm:"table:xy_school_info, do:true"`
	Id          any
	DeptId      any
	SchoolCode  any
	SchoolType  any
	Address     any
	Status      any
	CreateBy    any
	CreateTime  any
	UpdateTime  any
}
