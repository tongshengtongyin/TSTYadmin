// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// DeviceLogin is the golang structure for table xy_device_login.
type DeviceLogin struct {
	Id           uint64 `json:"id"           orm:"id"            description:"主键ID"`
	UserId       uint64 `json:"userId"       orm:"user_id"       description:"用户ID"`
	UserType     string `json:"userType"     orm:"user_type"     description:"用户类型:child/parent"`
	DeviceId     string `json:"deviceId"     orm:"device_id"     description:"设备唯一标识"`
	DeviceType   string `json:"deviceType"   orm:"device_type"   description:"设备类型:android/ios"`
	DeviceName   string `json:"deviceName"   orm:"device_name"   description:"设备名称"`
	AppVersion   string `json:"appVersion"   orm:"app_version"   description:"APP版本号"`
	RefreshToken string `json:"refreshToken" orm:"refresh_token" description:"刷新令牌"`
	TokenExpire  uint   `json:"tokenExpire"  orm:"token_expire"  description:"令牌过期时间"`
	Status       string `json:"status"       orm:"status"        description:"状态:active/revoked"`
	LastLoginIp  string `json:"lastLoginIp"  orm:"last_login_ip" description:"最后登录IP"`
	LastLoginAt  uint   `json:"lastLoginAt"  orm:"last_login_at" description:"最后登录时间"`
	CreateTime   uint   `json:"createTime"   orm:"create_time"   description:"创建时间"`
	UpdateTime   uint   `json:"updateTime"   orm:"update_time"   description:"更新时间"`
}
