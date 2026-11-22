package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) HomeworkList(ctx context.Context, req *api.HomeworkListReq) (res *api.HomeworkListRes, err error) {
	list, err := service.Homework().List(ctx, &req.HomeworkListInp)
	if err != nil {
		return nil, err
	}
	res = &api.HomeworkListRes{
		HomeworkListModel: *list,
	}
	return
}

func (c *ControllerV1) HomeworkSave(ctx context.Context, req *api.HomeworkSaveReq) (res *api.HomeworkSaveRes, err error) {
	id, err := service.Homework().Save(ctx, &req.HomeworkSaveInp)
	if err != nil {
		return nil, err
	}
	res = &api.HomeworkSaveRes{Id: id}
	return
}

func (c *ControllerV1) HomeworkDelete(ctx context.Context, req *api.HomeworkDeleteReq) (res *api.HomeworkDeleteRes, err error) {
	err = service.Homework().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.HomeworkDeleteRes{}, nil
}

func (c *ControllerV1) HomeworkPublish(ctx context.Context, req *api.HomeworkPublishReq) (res *api.HomeworkPublishRes, err error) {
	err = service.Homework().Publish(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.HomeworkPublishRes{}, nil
}

func (c *ControllerV1) HomeworkWithdraw(ctx context.Context, req *api.HomeworkWithdrawReq) (res *api.HomeworkWithdrawRes, err error) {
	err = service.Homework().Withdraw(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.HomeworkWithdrawRes{}, nil
}
