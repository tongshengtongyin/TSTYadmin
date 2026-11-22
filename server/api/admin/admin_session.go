package admin

import "github.com/gogf/gf/v2/frame/g"

type SessionKickReq struct {
	g.Meta   `path:"/admin/sessions/kick" method:"post" tags:"session" summary:"踢出设备会话"`
	UserId   uint64 `p:"userId" json:"userId" v:"required"`
	UserType string `p:"userType" json:"userType" v:"required|in:child,parent"`
	DeviceId string `p:"deviceId" json:"deviceId" v:"required"`
}

type SessionKickRes struct {
	Success bool `json:"success"`
}
