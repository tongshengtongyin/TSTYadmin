package app

import "github.com/gogf/gf/v2/frame/g"

// ===================== 幼儿密码登录 =====================

type ChildLoginPasswordReq struct {
	g.Meta     `path:"/api/v1/auth/child/login-password" method:"post" tags:"AppAuth" summary:"Child login by password"`
	Username   string `json:"username" v:"required#用户名不能为空"`
	Password   string `json:"password" v:"required#密码不能为空"`
	DeviceId   string `json:"deviceId" v:"required#设备ID不能为空"`
	DeviceType string `json:"deviceType" v:"required#设备类型不能为空"`
}

type ChildLoginPasswordRes struct {
	ChildId        uint64      `json:"childId"`
	Username       string      `json:"username"`
	Nickname       string      `json:"nickname"`
	FullName       string      `json:"fullName"`
	BirthDate      string      `json:"birthDate"`
	AgeYears       int         `json:"ageYears"`
	Gender         int         `json:"gender"`
	SchoolId       uint64      `json:"schoolId"`
	SchoolName     string      `json:"schoolName"`
	ClassId        uint64      `json:"classId"`
	ClassName      string      `json:"className"`
	Grade          string      `json:"grade"`
	TeacherId      uint64      `json:"teacherId"`
	TeacherName    string      `json:"teacherName"`
	Stats          *ChildStats `json:"stats"`
	AccessToken    string      `json:"accessToken"`
	RefreshToken   string      `json:"refreshToken"`
	TokenExpiresIn int64       `json:"tokenExpiresIn"`
	IsFirstLogin   bool        `json:"isFirstLogin"`
	HasParentBound bool        `json:"hasParentBound"`
}

// ===================== 家长密码登录 =====================

type ParentLoginReq struct {
	g.Meta   `path:"/api/v1/auth/parent/login" method:"post" tags:"AppAuth" summary:"Parent login by password"`
	Password string `json:"password" v:"required#密码不能为空"`
}

type ParentLoginRes struct {
	ParentId            uint64 `json:"parentId"`
	ParentName          string `json:"parentName"`
	Relationship        string `json:"relationship"`
	ForceChangePassword bool   `json:"forceChangePassword"`
}

// ===================== 刷新Token =====================

type RefreshTokenReq struct {
	g.Meta       `path:"/api/v1/auth/refresh" method:"post" tags:"AppAuth" summary:"Refresh token"`
	RefreshToken string `json:"refreshToken" v:"required#刷新令牌不能为空"`
	DeviceId     string `json:"deviceId" v:"required#设备ID不能为空"`
}

type RefreshTokenRes struct {
	AccessToken    string `json:"accessToken"`
	RefreshToken   string `json:"refreshToken"`
	TokenExpiresIn int64  `json:"tokenExpiresIn"`
}

// ===================== 登出 =====================

type LogoutReq struct {
	g.Meta   `path:"/api/v1/auth/logout" method:"post" tags:"AppAuth" summary:"Logout"`
	DeviceId string `json:"deviceId" v:"required#设备ID不能为空"`
}

type LogoutRes struct{}

// ===================== Token验证 =====================

type VerifyTokenReq struct {
	g.Meta `path:"/api/v1/auth/verify" method:"get" tags:"AppAuth" summary:"Verify token"`
}

type VerifyTokenRes struct {
	Valid            bool   `json:"valid"`
	UserId           string `json:"userId"`
	UserType         string `json:"userType"`
	ExpiresAt        int64  `json:"expiresAt"`
	RemainingSeconds int64  `json:"remainingSeconds"`
}

// ===================== 修改密码 =====================

type ChangePasswordReq struct {
	g.Meta          `path:"/api/v1/auth/change-password" method:"post" tags:"AppAuth" summary:"Change password"`
	OldPassword     string `json:"oldPassword" v:"required#旧密码不能为空"`
	NewPassword     string `json:"newPassword" v:"required#新密码不能为空"`
	ConfirmPassword string `json:"confirmPassword" v:"required#确认密码不能为空"`
}

type ChangePasswordRes struct {
	ChangedAt int64 `json:"changedAt"`
}

// ===================== 家长修改密码 =====================

type ParentChangePasswordReq struct {
	g.Meta          `path:"/api/v1/auth/parent/change-password" method:"post" tags:"AppAuth" summary:"Parent change password"`
	OldPassword     string `json:"oldPassword" v:"required#旧密码不能为空"`
	NewPassword     string `json:"newPassword" v:"required#新密码不能为空"`
	ConfirmPassword string `json:"confirmPassword" v:"required#确认密码不能为空"`
}

type ParentChangePasswordRes struct {
	ChangedAt int64 `json:"changedAt"`
}

// ===================== 账号状态 =====================

type AccountStatusReq struct {
	g.Meta `path:"/api/v1/auth/account-status" method:"get" tags:"AppAuth" summary:"Get account status"`
}

type AccountStatusRes struct {
	AccountId    uint64            `json:"accountId"`
	AccountType  string            `json:"accountType"`
	Status       string            `json:"status"`
	IsLocked     bool              `json:"isLocked"`
	LockedReason string            `json:"lockedReason"`
	LastLoginAt  int64             `json:"lastLoginAt"`
	LoginDevices []LoginDeviceInfo `json:"loginDevices"`
}

type LoginDeviceInfo struct {
	DeviceId    string `json:"deviceId"`
	DeviceType  string `json:"deviceType"`
	DeviceModel string `json:"deviceModel"`
	LastLoginAt int64  `json:"lastLoginAt"`
	IsCurrent   bool   `json:"isCurrent"`
}

// ===================== 幼儿注册（许可码） =====================

type RegisterReq struct {
	g.Meta          `path:"/api/v1/auth/register" method:"post" tags:"AppAuth" summary:"Child register with license code"`
	LicenseCode     string `json:"licenseCode" v:"required#许可码不能为空"`
	Username        string `json:"username" v:"required#用户名不能为空"`
	Password        string `json:"password" v:"required#密码不能为空"`
	ConfirmPassword string `json:"confirmPassword" v:"required#确认密码不能为空"`
	FullName        string `json:"fullName" v:"required#姓名不能为空"`
	Nickname        string `json:"nickname" v:"required#昵称不能为空"`
	Gender          int    `json:"gender" v:"required|in:0,1,2#性别不能为空|性别值无效"`
	BirthDate       string `json:"birthDate" v:"required#出生日期不能为空"`
}

type RegisterRes struct {
	Success bool   `json:"success"`
	ChildId uint64 `json:"childId"`
	Message string `json:"message"`
}
