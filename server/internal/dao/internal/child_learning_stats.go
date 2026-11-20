// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type ChildLearningStatsDao struct {
	table    string
	group    string
	columns  ChildLearningStatsColumns
	handlers []gdb.ModelHandler
}

type ChildLearningStatsColumns struct {
	Id                   string
	ChildId              string
	TotalLessons         string
	TotalLevelsCompleted string
	TotalUnitsCompleted  string
	TotalStars           string
	AvgScore             string
	TotalMinutes         string
	ConsecutiveDays      string
	LongestStreakDays    string
	LastLearningDate     string
	UpdateTime           string
}

var childLearningStatsColumns = ChildLearningStatsColumns{
	Id:                   "id",
	ChildId:              "child_id",
	TotalLessons:         "total_lessons",
	TotalLevelsCompleted: "total_levels_completed",
	TotalUnitsCompleted:  "total_units_completed",
	TotalStars:           "total_stars",
	AvgScore:             "avg_score",
	TotalMinutes:         "total_minutes",
	ConsecutiveDays:      "consecutive_days",
	LongestStreakDays:    "longest_streak_days",
	LastLearningDate:     "last_learning_date",
	UpdateTime:           "update_time",
}

func NewChildLearningStatsDao(handlers ...gdb.ModelHandler) *ChildLearningStatsDao {
	return &ChildLearningStatsDao{
		group:    "default",
		table:    "xy_child_learning_stats",
		columns:  childLearningStatsColumns,
		handlers: handlers,
	}
}

func (dao *ChildLearningStatsDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *ChildLearningStatsDao) Table() string { return dao.table }
func (dao *ChildLearningStatsDao) Columns() ChildLearningStatsColumns { return dao.columns }
func (dao *ChildLearningStatsDao) Group() string { return dao.group }

func (dao *ChildLearningStatsDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *ChildLearningStatsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
