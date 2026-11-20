package app

import "github.com/gogf/gf/v2/frame/g"

type IpBlacklistListReq struct {
	g.Meta `path:"/api/v1/admin/ip-blacklist" method:"get" tags:"AppIpBlacklist" summary:"List blacklisted IPs"`
}

type IpBlacklistListRes struct {
	List []IpBlacklistItem `json:"list"`
}

type IpBlacklistItem struct {
	Ip       string `json:"ip"`
	Reason   string `json:"reason"`
	BannedAt int64  `json:"bannedAt"`
}

type IpBlacklistDetailReq struct {
	g.Meta `path:"/api/v1/admin/ip-blacklist/{ip}" method:"get" tags:"AppIpBlacklist" summary:"Get blacklist detail"`
	Ip     string `json:"ip"`
}

type IpBlacklistDetailRes struct {
	Ip       string `json:"ip"`
	Reason   string `json:"reason"`
	BannedAt int64  `json:"bannedAt"`
}

type IpBlacklistAddReq struct {
	g.Meta `path:"/api/v1/admin/ip-blacklist" method:"post" tags:"AppIpBlacklist" summary:"Add IP to blacklist"`
	Ip     string `json:"ip" v:"required#IP地址不能为空"`
	Reason string `json:"reason"`
}

type IpBlacklistAddRes struct{}

type IpBlacklistRemoveReq struct {
	g.Meta `path:"/api/v1/admin/ip-blacklist/{ip}" method:"delete" tags:"AppIpBlacklist" summary:"Remove IP from blacklist"`
	Ip     string `json:"ip"`
}

type IpBlacklistRemoveRes struct{}
