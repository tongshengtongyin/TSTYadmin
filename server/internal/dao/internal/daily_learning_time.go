// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type DailyLearningTimeDao struct {
	table    string
	group    string
	columns  DailyLearningTimeColumns
	handlers []gdb.ModelHandler
}

type DailyLearningTimeColumns struct {
	Id            string
	ChildId       string
	LearnSeconds  string
	AiChatSeconds string
	TotalSeconds  string
	RecordDate    string
	CreateTime    string
	UpdateTime    string
}

var dailyLearningTimeColumns = DailyLearningTimeColumns{
	Id:            "id",
	ChildId:       "child_id",
	LearnSeconds:  "learn_seconds",
	AiChatSeconds: "ai_chat_seconds",
	TotalSeconds:  "total_seconds",
	RecordDate:    "record_date",
	CreateTime:    "create_time",
	UpdateTime:    "update_time",
}

func NewDailyLearningTimeDao(handlers ...gdb.ModelHandler) *DailyLearningTimeDao {
	return &DailyLearningTimeDao{
		group:    "default",
		table:    "xy_daily_learning_time",
		columns:  dailyLearningTimeColumns,
		handlers: handlers,
	}
}

func (dao *DailyLearningTimeDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *DailyLearningTimeDao) Table() string { return dao.table }
func (dao *DailyLearningTimeDao) Columns() DailyLearningTimeColumns { return dao.columns }
func (dao *DailyLearningTimeDao) Group() string { return dao.group }

func (dao *DailyLearningTimeDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *DailyLearningTimeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
