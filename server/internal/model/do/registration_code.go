package do

// RegistrationCode is the golang structure for table xy_registration_code.
type RegistrationCode struct {
	Id            uint64 `json:"id"            orm:"id"`
	Code          string `json:"code"          orm:"code"`
	Status        string `json:"status"        orm:"status"`
	ExpireTime    int64  `json:"expireTime"    orm:"expire_time"`
	UsedByChildId uint64 `json:"usedByChildId" orm:"used_by_child_id"`
	UsedAt        int64  `json:"usedAt"        orm:"used_at"`
	CreateBy      uint64 `json:"createBy"      orm:"create_by"`
	CreateTime    uint   `json:"createTime"    orm:"create_time"`
	UpdateTime    uint   `json:"updateTime"    orm:"update_time"`
}
