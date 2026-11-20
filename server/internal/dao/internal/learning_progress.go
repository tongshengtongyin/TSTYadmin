// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type LearningProgressDao struct {
	table    string
	group    string
	columns  LearningProgressColumns
	handlers []gdb.ModelHandler
}

type LearningProgressColumns struct {
	Id              string
	ChildId         string
	LessonId        string
	LevelId         string
	UnitId          string
	Score           string
	AccuracyScore   string
	FluencyScore    string
	ToneScore       string
	PhoneScore      string
	IntegrityScore  string
	Stars           string
	IsPassed        string
	DurationSeconds string
	Completed       string
	IsRejected      string
	ExceptInfo      string
	CompletedTime   string
	CreateTime      string
}

var learningProgressColumns = LearningProgressColumns{
	Id:              "id",
	ChildId:         "child_id",
	LessonId:        "lesson_id",
	LevelId:         "level_id",
	UnitId:          "unit_id",
	Score:           "score",
	AccuracyScore:   "accuracy_score",
	FluencyScore:    "fluency_score",
	ToneScore:       "tone_score",
	PhoneScore:      "phone_score",
	IntegrityScore:  "integrity_score",
	Stars:           "stars",
	IsPassed:        "is_passed",
	DurationSeconds: "duration_seconds",
	Completed:       "completed",
	IsRejected:      "is_rejected",
	ExceptInfo:      "except_info",
	CompletedTime:   "completed_time",
	CreateTime:      "create_time",
}

func NewLearningProgressDao(handlers ...gdb.ModelHandler) *LearningProgressDao {
	return &LearningProgressDao{
		group:    "default",
		table:    "xy_learning_progress",
		columns:  learningProgressColumns,
		handlers: handlers,
	}
}

func (dao *LearningProgressDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *LearningProgressDao) Table() string { return dao.table }
func (dao *LearningProgressDao) Columns() LearningProgressColumns { return dao.columns }
func (dao *LearningProgressDao) Group() string { return dao.group }

func (dao *LearningProgressDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *LearningProgressDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
