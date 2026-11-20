package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) ClassList(ctx context.Context, req *api.ClassListReq) (res *api.ClassListRes, err error) {
	list, err := service.Class().List(ctx, &req.ClassListInp)
	if err != nil {
		return nil, err
	}
	res = &api.ClassListRes{
		ClassListModel: *list,
	}
	return
}

func (c *ControllerV1) ClassDetail(ctx context.Context, req *api.ClassDetailReq) (res *api.ClassDetailRes, err error) {
	detail, err := service.Class().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &api.ClassDetailRes{
		ClassListItem: *detail,
	}
	return
}

func (c *ControllerV1) ClassSave(ctx context.Context, req *api.ClassSaveReq) (res *api.ClassSaveRes, err error) {
	id, err := service.Class().Save(ctx, &req.ClassSaveInp)
	if err != nil {
		return nil, err
	}
	res = &api.ClassSaveRes{Id: id}
	return
}

func (c *ControllerV1) ClassDelete(ctx context.Context, req *api.ClassDeleteReq) (res *api.ClassDeleteRes, err error) {
	err = service.Class().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.ClassDeleteRes{}, nil
}
