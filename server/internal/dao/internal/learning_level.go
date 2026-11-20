// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type LearningLevelDao struct {
	table    string
	group    string
	columns  LearningLevelColumns
	handlers []gdb.ModelHandler
}

type LearningLevelColumns struct {
	Id               string
	UnitId           string
	LevelName        string
	Description      string
	SequenceNumber   string
	MinScoreToPass   string
	TimeLimitSeconds string
	UnlockCondition  string
	Status           string
	CreateBy         string
	CreateTime       string
	UpdateTime       string
}

var learningLevelColumns = LearningLevelColumns{
	Id:               "id",
	UnitId:           "unit_id",
	LevelName:        "level_name",
	Description:      "description",
	SequenceNumber:   "sequence_number",
	MinScoreToPass:   "min_score_to_pass",
	TimeLimitSeconds: "time_limit_seconds",
	UnlockCondition:  "unlock_condition",
	Status:           "status",
	CreateBy:         "create_by",
	CreateTime:       "create_time",
	UpdateTime:       "update_time",
}

func NewLearningLevelDao(handlers ...gdb.ModelHandler) *LearningLevelDao {
	return &LearningLevelDao{
		group:    "default",
		table:    "xy_learning_level",
		columns:  learningLevelColumns,
		handlers: handlers,
	}
}

func (dao *LearningLevelDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *LearningLevelDao) Table() string { return dao.table }
func (dao *LearningLevelDao) Columns() LearningLevelColumns { return dao.columns }
func (dao *LearningLevelDao) Group() string { return dao.group }

func (dao *LearningLevelDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *LearningLevelDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
