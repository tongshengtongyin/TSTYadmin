// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type DailyLearningSummaryDao struct {
	table    string
	group    string
	columns  DailyLearningSummaryColumns
	handlers []gdb.ModelHandler
}

type DailyLearningSummaryColumns struct {
	Id           string
	ChildId      string
	ClassDeptId  string
	SchoolDeptId string
	SummaryDate  string
	LessonCount  string
	TotalMinutes string
	AvgScore     string
	TotalStars   string
	CreateTime   string
}

var dailyLearningSummaryColumns = DailyLearningSummaryColumns{
	Id:           "id",
	ChildId:      "child_id",
	ClassDeptId:  "class_dept_id",
	SchoolDeptId: "school_dept_id",
	SummaryDate:  "summary_date",
	LessonCount:  "lesson_count",
	TotalMinutes: "total_minutes",
	AvgScore:     "avg_score",
	TotalStars:   "total_stars",
	CreateTime:   "create_time",
}

func NewDailyLearningSummaryDao(handlers ...gdb.ModelHandler) *DailyLearningSummaryDao {
	return &DailyLearningSummaryDao{
		group:    "default",
		table:    "xy_daily_learning_summary",
		columns:  dailyLearningSummaryColumns,
		handlers: handlers,
	}
}

func (dao *DailyLearningSummaryDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *DailyLearningSummaryDao) Table() string { return dao.table }
func (dao *DailyLearningSummaryDao) Columns() DailyLearningSummaryColumns { return dao.columns }
func (dao *DailyLearningSummaryDao) Group() string { return dao.group }

func (dao *DailyLearningSummaryDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *DailyLearningSummaryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
