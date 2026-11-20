package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) LearningLevelList(ctx context.Context, req *api.LearningLevelListReq) (res *api.LearningLevelListRes, err error) {
	list, err := service.LearningLevel().List(ctx, &req.LearningLevelListInp)
	if err != nil {
		return nil, err
	}
	res = &api.LearningLevelListRes{
		LearningLevelListModel: *list,
	}
	return
}

func (c *ControllerV1) LearningLevelDetail(ctx context.Context, req *api.LearningLevelDetailReq) (res *api.LearningLevelDetailRes, err error) {
	detail, err := service.LearningLevel().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &api.LearningLevelDetailRes{
		LearningLevelListItem: *detail,
	}
	return
}

func (c *ControllerV1) LearningLevelSave(ctx context.Context, req *api.LearningLevelSaveReq) (res *api.LearningLevelSaveRes, err error) {
	id, err := service.LearningLevel().Save(ctx, &req.LearningLevelSaveInp)
	if err != nil {
		return nil, err
	}
	res = &api.LearningLevelSaveRes{Id: id}
	return
}

func (c *ControllerV1) LearningLevelDelete(ctx context.Context, req *api.LearningLevelDeleteReq) (res *api.LearningLevelDeleteRes, err error) {
	err = service.LearningLevel().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.LearningLevelDeleteRes{}, nil
}
