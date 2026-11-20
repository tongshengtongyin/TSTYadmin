package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) ChildList(ctx context.Context, req *api.ChildListReq) (res *api.ChildListRes, err error) {
	list, err := service.Child().List(ctx, &req.ChildListInp)
	if err != nil {
		return nil, err
	}
	res = &api.ChildListRes{
		ChildListModel: *list,
	}
	return
}

func (c *ControllerV1) ChildDetail(ctx context.Context, req *api.ChildDetailReq) (res *api.ChildDetailRes, err error) {
	detail, err := service.Child().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &api.ChildDetailRes{
		ChildListItem: *detail,
	}
	return
}

func (c *ControllerV1) ChildSave(ctx context.Context, req *api.ChildSaveReq) (res *api.ChildSaveRes, err error) {
	id, err := service.Child().Save(ctx, &req.ChildSaveInp)
	if err != nil {
		return nil, err
	}
	res = &api.ChildSaveRes{Id: id}
	return
}

func (c *ControllerV1) ChildDelete(ctx context.Context, req *api.ChildDeleteReq) (res *api.ChildDeleteRes, err error) {
	err = service.Child().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.ChildDeleteRes{}, nil
}
