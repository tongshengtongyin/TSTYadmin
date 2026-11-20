package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) TeacherList(ctx context.Context, req *api.TeacherListReq) (res *api.TeacherListRes, err error) {
	list, err := service.Teacher().List(ctx, &req.TeacherListInp)
	if err != nil {
		return nil, err
	}
	res = &api.TeacherListRes{
		TeacherListModel: *list,
	}
	return
}

func (c *ControllerV1) TeacherDetail(ctx context.Context, req *api.TeacherDetailReq) (res *api.TeacherDetailRes, err error) {
	detail, err := service.Teacher().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &api.TeacherDetailRes{
		TeacherListItem: *detail,
	}
	return
}

func (c *ControllerV1) TeacherSave(ctx context.Context, req *api.TeacherSaveReq) (res *api.TeacherSaveRes, err error) {
	id, err := service.Teacher().Save(ctx, &req.TeacherSaveInp)
	if err != nil {
		return nil, err
	}
	res = &api.TeacherSaveRes{Id: id}
	return
}

func (c *ControllerV1) TeacherDelete(ctx context.Context, req *api.TeacherDeleteReq) (res *api.TeacherDeleteRes, err error) {
	err = service.Teacher().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.TeacherDeleteRes{}, nil
}
