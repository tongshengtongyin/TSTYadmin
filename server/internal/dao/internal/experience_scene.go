// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type ExperienceSceneDao struct {
	table    string
	group    string
	columns  ExperienceSceneColumns
	handlers []gdb.ModelHandler
}

type ExperienceSceneColumns struct {
	Id         string
	SceneName  string
	SceneType  string
	Config     string
	Status     string
	Sort       string
	Remark     string
	CreateBy   string
	CreateTime string
	UpdateTime string
}

var experienceSceneColumns = ExperienceSceneColumns{
	Id:         "id",
	SceneName:  "scene_name",
	SceneType:  "scene_type",
	Config:     "config",
	Status:     "status",
	Sort:       "sort",
	Remark:     "remark",
	CreateBy:   "create_by",
	CreateTime: "create_time",
	UpdateTime: "update_time",
}

func NewExperienceSceneDao(handlers ...gdb.ModelHandler) *ExperienceSceneDao {
	return &ExperienceSceneDao{
		group:    "default",
		table:    "xy_experience_scene",
		columns:  experienceSceneColumns,
		handlers: handlers,
	}
}

func (dao *ExperienceSceneDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *ExperienceSceneDao) Table() string { return dao.table }
func (dao *ExperienceSceneDao) Columns() ExperienceSceneColumns { return dao.columns }
func (dao *ExperienceSceneDao) Group() string { return dao.group }

func (dao *ExperienceSceneDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *ExperienceSceneDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
