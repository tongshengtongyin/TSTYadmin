// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// ClassInfo is the golang structure of table xy_class_info for DAO operations.
type ClassInfo struct {
	g.Meta          `orm:"table:xy_class_info, do:true"`
	Id              any
	DeptId          any
	SchoolDeptId    any
	GradeDeptId     any
	TeacherId       any
	MaxStudents     any
	CurrentStudents any
	Description     any
	Status          any
	CreateBy        any
	CreateTime      any
	UpdateTime      any
}
