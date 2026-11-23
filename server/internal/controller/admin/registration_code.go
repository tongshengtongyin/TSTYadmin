package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) RegistrationCodeGenerate(ctx context.Context, req *api.RegistrationCodeGenerateReq) (res *api.RegistrationCodeGenerateRes, err error) {
	item, err := service.RegistrationCode().Generate(ctx, req.ExpireDays)
	if err != nil {
		return nil, err
	}
	return &api.RegistrationCodeGenerateRes{
		Code:       item.Code,
		ExpireTime: item.ExpireTime,
	}, nil
}

func (c *ControllerV1) RegistrationCodeBatchGenerate(ctx context.Context, req *api.RegistrationCodeBatchGenerateReq) (res *api.RegistrationCodeBatchGenerateRes, err error) {
	items, err := service.RegistrationCode().BatchGenerate(ctx, req.Count, req.ExpireDays)
	if err != nil {
		return nil, err
	}
	codes := make([]*api.RegistrationCodeGenerateRes, 0, len(items))
	for _, item := range items {
		codes = append(codes, &api.RegistrationCodeGenerateRes{
			Code:       item.Code,
			ExpireTime: item.ExpireTime,
		})
	}
	return &api.RegistrationCodeBatchGenerateRes{Codes: codes}, nil
}

func (c *ControllerV1) RegistrationCodeList(ctx context.Context, req *api.RegistrationCodeListReq) (res *api.RegistrationCodeListRes, err error) {
	listRes, err := service.RegistrationCode().List(ctx, req.Status, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	list := make([]*api.RegistrationCodeListItem, 0, len(listRes.List))
	for _, item := range listRes.List {
		list = append(list, &api.RegistrationCodeListItem{
			Id:            item.Id,
			Code:          item.Code,
			Status:        item.Status,
			ExpireTime:    item.ExpireTime,
			UsedByChildId: item.UsedByChildId,
			UsedAt:        item.UsedAt,
			CreateBy:      item.CreateBy,
			CreateTime:    item.CreateTime,
		})
	}
	return &api.RegistrationCodeListRes{
		List:     list,
		Page:     listRes.Page,
		PageSize: listRes.PageSize,
		Total:    listRes.Total,
	}, nil
}

func (c *ControllerV1) RegistrationCodeRevoke(ctx context.Context, req *api.RegistrationCodeRevokeReq) (res *api.RegistrationCodeRevokeRes, err error) {
	err = service.RegistrationCode().Revoke(ctx, req.CodeId)
	return nil, err
}
