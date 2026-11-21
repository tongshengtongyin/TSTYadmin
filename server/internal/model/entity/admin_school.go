package entity

type AdminSchool struct {
	Id           uint64 `json:"id"           orm:"id"            description:"主键ID"`
	AdminUserId  uint64 `json:"adminUserId"  orm:"admin_user_id" description:"管理员用户ID"`
	SchoolDeptId uint64 `json:"schoolDeptId" orm:"school_dept_id" description:"园所部门ID"`
	CreateTime   uint   `json:"createTime"   orm:"create_time"   description:"创建时间"`
}