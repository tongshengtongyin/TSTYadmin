package learningunit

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

type sLearningUnit struct{}

func init() {
	service.RegisterLearningUnit(New())
}

func New() *sLearningUnit {
	return &sLearningUnit{}
}

func (s *sLearningUnit) List(ctx context.Context, in *adminin.LearningUnitListInp) (*adminin.LearningUnitListModel, error) {
	builder := dao.LearningUnit.Ctx(ctx)

	if in.UnitName != "" {
		builder = builder.WhereLike("unit_name", "%"+in.UnitName+"%")
	}
	if in.UnitType != "" {
		builder = builder.Where("unit_type", in.UnitType)
	}
	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	var list []*adminin.LearningUnitListItem
	err = builder.
		Page(in.Page, in.PageSize).
		OrderAsc("sequence_number, id").
		Scan(&list)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		levelCount, _ := dao.LearningLevel.Ctx(ctx).Where("unit_id", item.Id).Count()
		item.LevelCount = levelCount
	}

	return &adminin.LearningUnitListModel{
		List:  list,
		Total: total,
	}, nil
}

func (s *sLearningUnit) Detail(ctx context.Context, id uint64) (*adminin.LearningUnitListItem, error) {
	var unit *entity.LearningUnit
	if err := dao.LearningUnit.Ctx(ctx).Where("id", id).Scan(&unit); err != nil {
		return nil, err
	}
	if unit == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "学习单元不存在")
	}

	item := &adminin.LearningUnitListItem{
		Id:              unit.Id,
		UnitName:        unit.UnitName,
		UnitType:        unit.UnitType,
		Description:     unit.Description,
		DifficultyLevel: unit.DifficultyLevel,
		SequenceNumber:  unit.SequenceNumber,
		IconUrl:         unit.IconUrl,
		BannerUrl:       unit.BannerUrl,
		Status:          unit.Status,
		CreateTime:      int(unit.CreateTime),
		UpdateTime:      int(unit.UpdateTime),
	}

	levelCount, _ := dao.LearningLevel.Ctx(ctx).Where("unit_id", id).Count()
	item.LevelCount = levelCount

	return item, nil
}

func (s *sLearningUnit) Save(ctx context.Context, in *adminin.LearningUnitSaveInp) (uint64, error) {
	if in.DifficultyLevel < 1 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "难度等级必须大于等于1")
	}

	if in.SequenceNumber > 0 {
		count, err := dao.LearningUnit.Ctx(ctx).
			Where("sequence_number", in.SequenceNumber).
			WhereNot("id", in.Id).
			Count()
		if err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, gerror.NewCode(consts.CodeDuplicateData, "排序序号已存在，请使用其他序号")
		}
	}

	now := utility.NowUnix()
	data := do.LearningUnit{
		UnitName:        in.UnitName,
		UnitType:        in.UnitType,
		Description:     in.Description,
		DifficultyLevel: in.DifficultyLevel,
		SequenceNumber:  in.SequenceNumber,
		IconUrl:         in.IconUrl,
		BannerUrl:       in.BannerUrl,
		Status:          in.Status,
		UpdateTime:      now,
	}

	if in.Id == 0 {
		data.CreateTime = now
		r, err := dao.LearningUnit.Ctx(ctx).Data(data).OmitNil().Insert()
		if err != nil {
			return 0, err
		}
		lastId, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}
		return uint64(lastId), nil
	}

	_, err := dao.LearningUnit.Ctx(ctx).Data(data).OmitNil().Where("id", in.Id).Update()
	if err != nil {
		return 0, err
	}
	return in.Id, nil
}

func (s *sLearningUnit) Delete(ctx context.Context, id uint64) error {
	levelCount, err := dao.LearningLevel.Ctx(ctx).Where("unit_id", id).Count()
	if err != nil {
		return err
	}
	if levelCount > 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "该单元下还有关卡，无法删除")
	}

	_, err = dao.LearningUnit.Ctx(ctx).Where("id", id).Delete()
	return err
}
