// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// AdminDept is the golang structure for table admin_dept.
type AdminDept struct {
	Id            uint64 `json:"id"            orm:"id"             description:"部门ID"`
	ParentId      uint64 `json:"parentId"      orm:"parent_id"      description:"上级部门ID"`
	DeptType      int    `json:"deptType"      orm:"dept_type"      description:"层级类型:0普通,1国家,2省,3市,4区,5社区,6学校,7年级,8班级"`
	RegionCode    string `json:"regionCode"    orm:"region_code"    description:"行政区划代码"`
	Name          string `json:"name"          orm:"name"           description:"部门名称"`
	Sort          int    `json:"sort"          orm:"sort"           description:"排序"`
	Status        int    `json:"status"        orm:"status"         description:"状态:0禁用,1启用"`
	ContactPerson string `json:"contactPerson" orm:"contact_person" description:"联系人"`
	ContactPhone  string `json:"contactPhone"  orm:"contact_phone"  description:"联系电话"`
	LogoUrl       string `json:"logoUrl"       orm:"logo_url"       description:"Logo地址"`
	Description   string `json:"description"   orm:"description"    description:"描述"`
	Remark        string `json:"remark"        orm:"remark"         description:"备注"`
	CreateBy      uint64 `json:"createBy"      orm:"create_by"      description:"创建人"`
	CreateTime    uint   `json:"createTime"    orm:"create_time"    description:"创建时间"`
	UpdateTime    uint   `json:"updateTime"    orm:"update_time"    description:"更新时间"`
}
