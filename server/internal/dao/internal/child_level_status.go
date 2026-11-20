// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type ChildLevelStatusDao struct {
	table    string
	group    string
	columns  ChildLevelStatusColumns
	handlers []gdb.ModelHandler
}

type ChildLevelStatusColumns struct {
	Id                 string
	ChildId            string
	LevelId            string
	Status             string
	BestScore          string
	BestStars          string
	AttemptCount       string
	FirstCompletedTime string
	LastPlayedTime     string
	UpdateTime         string
}

var childLevelStatusColumns = ChildLevelStatusColumns{
	Id:                 "id",
	ChildId:            "child_id",
	LevelId:            "level_id",
	Status:             "status",
	BestScore:          "best_score",
	BestStars:          "best_stars",
	AttemptCount:       "attempt_count",
	FirstCompletedTime: "first_completed_time",
	LastPlayedTime:     "last_played_time",
	UpdateTime:         "update_time",
}

func NewChildLevelStatusDao(handlers ...gdb.ModelHandler) *ChildLevelStatusDao {
	return &ChildLevelStatusDao{
		group:    "default",
		table:    "xy_child_level_status",
		columns:  childLevelStatusColumns,
		handlers: handlers,
	}
}

func (dao *ChildLevelStatusDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *ChildLevelStatusDao) Table() string { return dao.table }
func (dao *ChildLevelStatusDao) Columns() ChildLevelStatusColumns { return dao.columns }
func (dao *ChildLevelStatusDao) Group() string { return dao.group }

func (dao *ChildLevelStatusDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *ChildLevelStatusDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
