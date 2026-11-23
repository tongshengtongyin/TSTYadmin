package admin

import "github.com/gogf/gf/v2/frame/g"

// ===================== 生成许可码 =====================

type RegistrationCodeGenerateReq struct {
	g.Meta     `path:"/admin/registration-code/generate" method:"post" tags:"AdminRegistrationCode" summary:"Generate registration code"`
	ExpireDays int `json:"expireDays" v:"between:1,365#有效期天数应在1-365之间"`
}

type RegistrationCodeGenerateRes struct {
	Code       string `json:"code"`
	ExpireTime int64  `json:"expireTime"`
}

// ===================== 批量生成许可码 =====================

type RegistrationCodeBatchGenerateReq struct {
	g.Meta     `path:"/admin/registration-code/batch-generate" method:"post" tags:"AdminRegistrationCode" summary:"Batch generate registration codes"`
	Count      int `json:"count" v:"required|between:1,100#生成数量不能为空#单次生成数量不能超过100"`
	ExpireDays int `json:"expireDays" v:"between:1,365#有效期天数应在1-365之间"`
}

type RegistrationCodeBatchGenerateRes struct {
	Codes []*RegistrationCodeGenerateRes `json:"codes"`
}

// ===================== 许可码列表 =====================

type RegistrationCodeListReq struct {
	g.Meta   `path:"/admin/registration-code/list" method:"get" tags:"AdminRegistrationCode" summary:"List registration codes"`
	Status   string `json:"status"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

type RegistrationCodeListRes struct {
	List     []*RegistrationCodeListItem `json:"list"`
	Page     int                         `json:"page"`
	PageSize int                         `json:"pageSize"`
	Total    int                         `json:"total"`
}

type RegistrationCodeListItem struct {
	Id            uint64 `json:"id"`
	Code          string `json:"code"`
	Status        string `json:"status"`
	ExpireTime    int64  `json:"expireTime"`
	UsedByChildId uint64 `json:"usedByChildId"`
	UsedAt        int64  `json:"usedAt"`
	CreateBy      uint64 `json:"createBy"`
	CreateTime    uint   `json:"createTime"`
}

// ===================== 作废许可码 =====================

type RegistrationCodeRevokeReq struct {
	g.Meta `path:"/admin/registration-code/revoke" method:"post" tags:"AdminRegistrationCode" summary:"Revoke registration code"`
	CodeId uint64 `json:"codeId" v:"required#许可码ID不能为空"`
}

type RegistrationCodeRevokeRes struct{}
