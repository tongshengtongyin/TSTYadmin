package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) LearningLessonList(ctx context.Context, req *api.LearningLessonListReq) (res *api.LearningLessonListRes, err error) {
	list, err := service.LearningLesson().List(ctx, &req.LearningLessonListInp)
	if err != nil {
		return nil, err
	}
	res = &api.LearningLessonListRes{
		LearningLessonListModel: *list,
	}
	return
}

func (c *ControllerV1) LearningLessonDetail(ctx context.Context, req *api.LearningLessonDetailReq) (res *api.LearningLessonDetailRes, err error) {
	detail, err := service.LearningLesson().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &api.LearningLessonDetailRes{
		LearningLessonListItem: *detail,
	}
	return
}

func (c *ControllerV1) LearningLessonSave(ctx context.Context, req *api.LearningLessonSaveReq) (res *api.LearningLessonSaveRes, err error) {
	id, err := service.LearningLesson().Save(ctx, &req.LearningLessonSaveInp)
	if err != nil {
		return nil, err
	}
	res = &api.LearningLessonSaveRes{Id: id}
	return
}

func (c *ControllerV1) LearningLessonDelete(ctx context.Context, req *api.LearningLessonDeleteReq) (res *api.LearningLessonDeleteRes, err error) {
	err = service.LearningLesson().Delete(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &api.LearningLessonDeleteRes{}, nil
}
