package entity

// RegistrationCode is the golang structure for table xy_registration_code.
type RegistrationCode struct {
	Id            uint64 `json:"id"            orm:"id"             description:"主键ID"`
	Code          string `json:"code"          orm:"code"           description:"许可码"`
	Status        string `json:"status"        orm:"status"         description:"状态: unused/used/revoked/expired"`
	ExpireTime    int64  `json:"expireTime"    orm:"expire_time"    description:"过期时间戳"`
	UsedByChildId uint64 `json:"usedByChildId" orm:"used_by_child_id" description:"使用人幼儿ID"`
	UsedAt        int64  `json:"usedAt"        orm:"used_at"        description:"使用时间戳"`
	CreateBy      uint64 `json:"createBy"      orm:"create_by"      description:"创建人管理员ID"`
	CreateTime    uint   `json:"createTime"    orm:"create_time"    description:"创建时间戳"`
	UpdateTime    uint   `json:"updateTime"    orm:"update_time"    description:"更新时间戳"`
}
