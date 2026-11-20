package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) ParentList(ctx context.Context, req *api.ParentListReq) (res *api.ParentListRes, err error) {
	list, err := service.Parent().List(ctx, &req.ParentListInp)
	if err != nil {
		return nil, err
	}
	res = &api.ParentListRes{
		ParentListModel: *list,
	}
	return
}

func (c *ControllerV1) ParentDetail(ctx context.Context, req *api.ParentDetailReq) (res *api.ParentDetailRes, err error) {
	detail, err := service.Parent().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &api.ParentDetailRes{
		ParentListItem: *detail,
	}
	return
}

func (c *ControllerV1) ParentSave(ctx context.Context, req *api.ParentSaveReq) (res *api.ParentSaveRes, err error) {
	id, err := service.Parent().Save(ctx, &req.ParentSaveInp)
	if err != nil {
		return nil, err
	}
	res = &api.ParentSaveRes{Id: id}
	return
}

func (c *ControllerV1) ParentDelete(ctx context.Context, req *api.ParentDeleteReq) (res *api.ParentDeleteRes, err error) {
	err = service.Parent().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.ParentDeleteRes{}, nil
}
