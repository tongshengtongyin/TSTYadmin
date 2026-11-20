package learninglevel

import (
	"context"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/model/do"
	"xygo/internal/model/entity"
	"xygo/internal/model/input/adminin"
	"xygo/internal/service"
	"xygo/utility"
)

type sLearningLevel struct{}

func init() {
	service.RegisterLearningLevel(New())
}

func New() *sLearningLevel {
	return &sLearningLevel{}
}

func (s *sLearningLevel) List(ctx context.Context, in *adminin.LearningLevelListInp) (*adminin.LearningLevelListModel, error) {
	builder := dao.LearningLevel.Ctx(ctx)

	if in.UnitId > 0 {
		builder = builder.Where("unit_id", in.UnitId)
	}
	if in.LevelName != "" {
		builder = builder.WhereLike("level_name", "%"+in.LevelName+"%")
	}
	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	var list []*adminin.LearningLevelListItem
	err = builder.
		Page(in.Page, in.PageSize).
		OrderAsc("sequence_number, id").
		Scan(&list)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		if item.UnitId > 0 {
			var unit *entity.LearningUnit
			_ = dao.LearningUnit.Ctx(ctx).Where("id", item.UnitId).Scan(&unit)
			if unit != nil {
				item.UnitName = unit.UnitName
			}
		}
		lessonCount, _ := dao.LearningLesson.Ctx(ctx).Where("level_id", item.Id).Count()
		item.LessonCount = lessonCount
	}

	return &adminin.LearningLevelListModel{
		List:  list,
		Total: total,
	}, nil
}

func (s *sLearningLevel) Detail(ctx context.Context, id uint64) (*adminin.LearningLevelListItem, error) {
	var level *entity.LearningLevel
	if err := dao.LearningLevel.Ctx(ctx).Where("id", id).Scan(&level); err != nil {
		return nil, err
	}
	if level == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "学习关卡不存在")
	}

	item := &adminin.LearningLevelListItem{
		Id:               level.Id,
		UnitId:           level.UnitId,
		LevelName:        level.LevelName,
		Description:      level.Description,
		SequenceNumber:   level.SequenceNumber,
		MinScoreToPass:   level.MinScoreToPass,
		TimeLimitSeconds: level.TimeLimitSeconds,
		UnlockCondition:  level.UnlockCondition,
		Status:           level.Status,
		CreateTime:       int(level.CreateTime),
		UpdateTime:       int(level.UpdateTime),
	}

	if level.UnitId > 0 {
		var unit *entity.LearningUnit
		_ = dao.LearningUnit.Ctx(ctx).Where("id", level.UnitId).Scan(&unit)
		if unit != nil {
			item.UnitName = unit.UnitName
		}
	}

	lessonCount, _ := dao.LearningLesson.Ctx(ctx).Where("level_id", id).Count()
	item.LessonCount = lessonCount

	return item, nil
}

func (s *sLearningLevel) Save(ctx context.Context, in *adminin.LearningLevelSaveInp) (uint64, error) {
	if in.UnitId > 0 {
		var unit *entity.LearningUnit
		if err := dao.LearningUnit.Ctx(ctx).Where("id", in.UnitId).Scan(&unit); err != nil {
			return 0, err
		}
		if unit == nil {
			return 0, gerror.NewCode(consts.CodeDataNotFound, "所属单元不存在")
		}
	}

	if in.MinScoreToPass < 0 || in.MinScoreToPass > 100 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "通关最低分数范围应为0-100")
	}

	if in.SequenceNumber > 0 && in.UnitId > 0 {
		count, err := dao.LearningLevel.Ctx(ctx).
			Where("unit_id", in.UnitId).
			Where("sequence_number", in.SequenceNumber).
			WhereNot("id", in.Id).
			Count()
		if err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, gerror.NewCode(consts.CodeDuplicateData, "同一单元内排序序号已存在")
		}
	}

	if in.UnlockCondition != "" {
		if !gjson.Valid(in.UnlockCondition) {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "解锁条件必须为有效的JSON格式")
		}
	}

	now := utility.NowUnix()
	data := do.LearningLevel{
		UnitId:           in.UnitId,
		LevelName:        in.LevelName,
		Description:      in.Description,
		SequenceNumber:   in.SequenceNumber,
		MinScoreToPass:   in.MinScoreToPass,
		TimeLimitSeconds: in.TimeLimitSeconds,
		UnlockCondition:  in.UnlockCondition,
		Status:           in.Status,
		UpdateTime:       now,
	}

	if in.Id == 0 {
		data.CreateTime = now
		r, err := dao.LearningLevel.Ctx(ctx).Data(data).OmitNil().Insert()
		if err != nil {
			return 0, err
		}
		lastId, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}
		return uint64(lastId), nil
	}

	_, err := dao.LearningLevel.Ctx(ctx).Data(data).OmitNil().Where("id", in.Id).Update()
	if err != nil {
		return 0, err
	}
	return in.Id, nil
}

func (s *sLearningLevel) Delete(ctx context.Context, id uint64) error {
	lessonCount, err := dao.LearningLesson.Ctx(ctx).Where("level_id", id).Count()
	if err != nil {
		return err
	}
	if lessonCount > 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "该关卡下还有课程，无法删除")
	}

	progressCount, err := dao.LearningProgress.Ctx(ctx).Where("level_id", id).Count()
	if err != nil {
		return err
	}
	if progressCount > 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "该关卡存在学习进度数据，无法删除，建议改为禁用状态")
	}

	_, err = dao.LearningLevel.Ctx(ctx).Where("id", id).Delete()
	return err
}
