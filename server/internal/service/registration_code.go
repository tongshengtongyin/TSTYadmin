package service

import (
	"context"
)

type (
	IRegistrationCode interface {
		Generate(ctx context.Context, expireDays int) (*RegistrationCodeItem, error)
		BatchGenerate(ctx context.Context, count, expireDays int) ([]*RegistrationCodeItem, error)
		List(ctx context.Context, status string, page, pageSize int) (*RegistrationCodeListRes, error)
		Revoke(ctx context.Context, codeId uint64) error
	}

	RegistrationCodeItem struct {
		Id         uint64 `json:"id"`
		Code       string `json:"code"`
		Status     string `json:"status"`
		ExpireTime int64  `json:"expireTime"`
		UsedByChildId uint64 `json:"usedByChildId"`
		UsedAt     int64  `json:"usedAt"`
		CreateBy   uint64 `json:"createBy"`
		CreateTime uint   `json:"createTime"`
	}

	RegistrationCodeListRes struct {
		List     []*RegistrationCodeItem `json:"list"`
		Page     int                     `json:"page"`
		PageSize int                     `json:"pageSize"`
		Total    int                     `json:"total"`
	}
)

var (
	localRegistrationCode IRegistrationCode
)

func RegistrationCode() IRegistrationCode {
	if localRegistrationCode == nil {
		panic("implement not found for interface IRegistrationCode, forgot register?")
	}
	return localRegistrationCode
}

func RegisterRegistrationCode(i IRegistrationCode) {
	localRegistrationCode = i
}
