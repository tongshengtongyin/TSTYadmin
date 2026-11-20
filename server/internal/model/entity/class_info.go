// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ClassInfo is the golang structure for table xy_class_info.
type ClassInfo struct {
	Id              uint64 `json:"id"              orm:"id"                description:"主键ID"`
	DeptId          uint64 `json:"deptId"          orm:"dept_id"           description:"关联部门ID"`
	SchoolDeptId    uint64 `json:"schoolDeptId"    orm:"school_dept_id"    description:"所属学校部门ID"`
	GradeDeptId     uint64 `json:"gradeDeptId"     orm:"grade_dept_id"     description:"所属年级部门ID"`
	TeacherId       uint64 `json:"teacherId"       orm:"teacher_id"        description:"班主任教师ID"`
	MaxStudents     int    `json:"maxStudents"     orm:"max_students"      description:"最大学生数"`
	CurrentStudents int    `json:"currentStudents" orm:"current_students"  description:"当前学生数"`
	Description     string `json:"description"     orm:"description"       description:"班级描述"`
	Status          int    `json:"status"          orm:"status"            description:"状态:0禁用,1启用"`
	CreateBy        uint64 `json:"createBy"        orm:"create_by"         description:"创建人"`
	CreateTime      uint   `json:"createTime"      orm:"create_time"       description:"创建时间"`
	UpdateTime      uint   `json:"updateTime"      orm:"update_time"       description:"更新时间"`
}
