// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// SchoolInfo is the golang structure for table xy_school_info.
type SchoolInfo struct {
	Id          uint64 `json:"id"          orm:"id"           description:"主键ID"`
	DeptId      uint64 `json:"deptId"      orm:"dept_id"      description:"关联部门ID"`
	SchoolCode  string `json:"schoolCode"  orm:"school_code"  description:"学校编码"`
	SchoolType  string `json:"schoolType"  orm:"school_type"  description:"学校类型"`
	Address     string `json:"address"     orm:"address"      description:"详细地址"`
	Status      int    `json:"status"      orm:"status"       description:"状态:0禁用,1启用"`
	CreateBy    uint64 `json:"createBy"    orm:"create_by"    description:"创建人"`
	CreateTime  uint   `json:"createTime"  orm:"create_time"  description:"创建时间"`
	UpdateTime  uint   `json:"updateTime"  orm:"update_time"  description:"更新时间"`
}
