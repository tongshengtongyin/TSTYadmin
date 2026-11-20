// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Parent is the golang structure for table xy_parent.
type Parent struct {
	Id            uint64 `json:"id"            orm:"id"             description:"主键ID"`
	UserId        uint64 `json:"userId"        orm:"user_id"        description:"关联系统用户ID"`
	ChildId       uint64 `json:"childId"       orm:"child_id"       description:"关联幼儿ID"`
	FullName      string `json:"fullName"      orm:"full_name"      description:"姓名"`
	Phone         string `json:"phone"         orm:"phone"          description:"手机号"`
	PasswordHash  string `json:"passwordHash"  orm:"password_hash"  description:"BCrypt密码哈希"`
	Relationship  string `json:"relationship"  orm:"relationship"   description:"与幼儿关系"`
	AuditStatus   int    `json:"auditStatus"   orm:"audit_status"   description:"审核状态:0待审核,1已通过,2已拒绝"`
	Status        int    `json:"status"        orm:"status"         description:"状态:0禁用,1启用"`
	LastLoginTime uint   `json:"lastLoginTime" orm:"last_login_time" description:"最后登录时间"`
	CreateBy      uint64 `json:"createBy"      orm:"create_by"      description:"创建人"`
	CreateTime    uint   `json:"createTime"    orm:"create_time"    description:"创建时间"`
	UpdateTime    uint   `json:"updateTime"    orm:"update_time"    description:"更新时间"`
}
