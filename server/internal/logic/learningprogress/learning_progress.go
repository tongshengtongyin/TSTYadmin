package learningprogress

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	api "xygo/api/admin"
	"xygo/internal/dao"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

type sLearningProgress struct{}

func init() {
	service.RegisterLearningProgress(New())
}

func New() *sLearningProgress {
	return &sLearningProgress{}
}

func (s *sLearningProgress) List(ctx context.Context, childId, unitId, levelId uint64, page, pageSize int) (*api.LearningProgressListRes, error) {
	builder := dao.LearningProgress.Ctx(ctx)

	if childId > 0 {
		builder = builder.Where("child_id", childId)
	}
	if unitId > 0 {
		builder = builder.Where("unit_id", unitId)
	}
	if levelId > 0 {
		builder = builder.Where("level_id", levelId)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	var records []*entity.LearningProgress
	err = builder.
		Page(page, pageSize).
		OrderDesc("completed_time").
		Scan(&records)
	if err != nil {
		return nil, err
	}

	list := make([]api.LearningProgressListItem, 0, len(records))
	for _, r := range records {
		item := api.LearningProgressListItem{
			Id:              r.Id,
			ChildId:         r.ChildId,
			LessonId:        r.LessonId,
			LevelId:         r.LevelId,
			UnitId:          r.UnitId,
			Score:           r.Score,
			AccuracyScore:   r.AccuracyScore,
			FluencyScore:    r.FluencyScore,
			ToneScore:       r.ToneScore,
			PhoneScore:      r.PhoneScore,
			IntegrityScore:  r.IntegrityScore,
			Stars:           r.Stars,
			IsPassed:        r.IsPassed,
			DurationSeconds: r.DurationSeconds,
			CompletedTime:   int(r.CompletedTime),
		}

		var child *entity.Child
		_ = dao.Child.Ctx(ctx).Where("id", r.ChildId).Scan(&child)
		if child != nil {
			item.ChildName = child.FullName
		}

		list = append(list, item)
	}

	return &api.LearningProgressListRes{
		List:  list,
		Total: total,
	}, nil
}

var _ = g.DB
