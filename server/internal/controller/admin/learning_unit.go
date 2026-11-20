package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) LearningUnitList(ctx context.Context, req *api.LearningUnitListReq) (res *api.LearningUnitListRes, err error) {
	list, err := service.LearningUnit().List(ctx, &req.LearningUnitListInp)
	if err != nil {
		return nil, err
	}
	res = &api.LearningUnitListRes{
		LearningUnitListModel: *list,
	}
	return
}

func (c *ControllerV1) LearningUnitDetail(ctx context.Context, req *api.LearningUnitDetailReq) (res *api.LearningUnitDetailRes, err error) {
	detail, err := service.LearningUnit().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &api.LearningUnitDetailRes{
		LearningUnitListItem: *detail,
	}
	return
}

func (c *ControllerV1) LearningUnitSave(ctx context.Context, req *api.LearningUnitSaveReq) (res *api.LearningUnitSaveRes, err error) {
	id, err := service.LearningUnit().Save(ctx, &req.LearningUnitSaveInp)
	if err != nil {
		return nil, err
	}
	res = &api.LearningUnitSaveRes{Id: id}
	return
}

func (c *ControllerV1) LearningUnitDelete(ctx context.Context, req *api.LearningUnitDeleteReq) (res *api.LearningUnitDeleteRes, err error) {
	err = service.LearningUnit().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.LearningUnitDeleteRes{}, nil
}
