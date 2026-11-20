package learninglesson

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/model/do"
	"xygo/internal/model/entity"
	"xygo/internal/model/input/adminin"
	"xygo/internal/service"
	"xygo/utility"
)

type sLearningLesson struct{}

func init() {
	service.RegisterLearningLesson(New())
}

func New() *sLearningLesson {
	return &sLearningLesson{}
}

func (s *sLearningLesson) List(ctx context.Context, in *adminin.LearningLessonListInp) (*adminin.LearningLessonListModel, error) {
	builder := dao.LearningLesson.Ctx(ctx)

	if in.LevelId > 0 {
		builder = builder.Where("level_id", in.LevelId)
	}
	if in.ContentType != "" {
		builder = builder.Where("content_type", in.ContentType)
	}
	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	var list []*adminin.LearningLessonListItem
	err = builder.
		Page(in.Page, in.PageSize).
		OrderDesc("id").
		Scan(&list)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		if item.LevelId > 0 {
			var level *entity.LearningLevel
			_ = dao.LearningLevel.Ctx(ctx).Where("id", item.LevelId).Scan(&level)
			if level != nil {
				item.LevelName = level.LevelName
			}
		}
	}

	return &adminin.LearningLessonListModel{
		List:  list,
		Total: total,
	}, nil
}

func (s *sLearningLesson) Detail(ctx context.Context, id uint64) (*adminin.LearningLessonListItem, error) {
	var lesson *entity.LearningLesson
	if err := dao.LearningLesson.Ctx(ctx).Where("id", id).Scan(&lesson); err != nil {
		return nil, err
	}
	if lesson == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "学习课程不存在")
	}

	item := &adminin.LearningLessonListItem{
		Id:              lesson.Id,
		LevelId:         lesson.LevelId,
		ContentType:     lesson.ContentType,
		ContentValue:    lesson.ContentValue,
		Pinyin:          lesson.Pinyin,
		Tone:            lesson.Tone,
		AudioUrl:        lesson.AudioUrl,
		ImageUrl:        lesson.ImageUrl,
		VideoUrl:        lesson.VideoUrl,
		ExampleWord:     lesson.ExampleWord,
		ExampleSentence: lesson.ExampleSentence,
		Tips:            lesson.Tips,
		Status:          lesson.Status,
		CreateTime:      int(lesson.CreateTime),
		UpdateTime:      int(lesson.UpdateTime),
	}

	if lesson.LevelId > 0 {
		var level *entity.LearningLevel
		_ = dao.LearningLevel.Ctx(ctx).Where("id", lesson.LevelId).Scan(&level)
		if level != nil {
			item.LevelName = level.LevelName
		}
	}

	return item, nil
}

func (s *sLearningLesson) Save(ctx context.Context, in *adminin.LearningLessonSaveInp) (uint64, error) {
	if in.Tone < 0 || in.Tone > 4 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "声调取值范围应为0-4（0轻声,1一声,2二声,3三声,4四声）")
	}

	if in.LevelId > 0 {
		var level *entity.LearningLevel
		if err := dao.LearningLevel.Ctx(ctx).Where("id", in.LevelId).Scan(&level); err != nil {
			return 0, err
		}
		if level == nil {
			return 0, gerror.NewCode(consts.CodeDataNotFound, "所属关卡不存在")
		}
		if level.Status != 1 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "所属关卡已禁用，无法添加课次")
		}
	}

	now := utility.NowUnix()
	data := do.LearningLesson{
		LevelId:         in.LevelId,
		ContentType:     in.ContentType,
		ContentValue:    in.ContentValue,
		Pinyin:          in.Pinyin,
		Tone:            in.Tone,
		AudioUrl:        in.AudioUrl,
		ImageUrl:        in.ImageUrl,
		VideoUrl:        in.VideoUrl,
		ExampleWord:     in.ExampleWord,
		ExampleSentence: in.ExampleSentence,
		Tips:            in.Tips,
		Status:          in.Status,
		UpdateTime:      now,
	}

	if in.Id == 0 {
		data.CreateTime = now
		r, err := dao.LearningLesson.Ctx(ctx).Data(data).OmitNil().Insert()
		if err != nil {
			return 0, err
		}
		lastId, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}
		return uint64(lastId), nil
	}

	_, err := dao.LearningLesson.Ctx(ctx).Data(data).OmitNil().Where("id", in.Id).Update()
	if err != nil {
		return 0, err
	}
	return in.Id, nil
}

func (s *sLearningLesson) Delete(ctx context.Context, id uint64) error {
	_, err := dao.LearningLesson.Ctx(ctx).Where("id", id).Delete()
	return err
}
