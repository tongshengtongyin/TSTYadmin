package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) SchoolList(ctx context.Context, req *api.SchoolListReq) (res *api.SchoolListRes, err error) {
	list, err := service.School().List(ctx, &req.SchoolListInp)
	if err != nil {
		return nil, err
	}
	res = &api.SchoolListRes{
		SchoolListModel: *list,
	}
	return
}

func (c *ControllerV1) SchoolDetail(ctx context.Context, req *api.SchoolDetailReq) (res *api.SchoolDetailRes, err error) {
	detail, err := service.School().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &api.SchoolDetailRes{
		SchoolListItem: *detail,
	}
	return
}

func (c *ControllerV1) SchoolSave(ctx context.Context, req *api.SchoolSaveReq) (res *api.SchoolSaveRes, err error) {
	id, err := service.School().Save(ctx, &req.SchoolSaveInp)
	if err != nil {
		return nil, err
	}
	res = &api.SchoolSaveRes{Id: id}
	return
}

func (c *ControllerV1) SchoolDelete(ctx context.Context, req *api.SchoolDeleteReq) (res *api.SchoolDeleteRes, err error) {
	err = service.School().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.SchoolDeleteRes{}, nil
}
