// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type LearningUnitDao struct {
	table    string
	group    string
	columns  LearningUnitColumns
	handlers []gdb.ModelHandler
}

type LearningUnitColumns struct {
	Id              string
	UnitName        string
	UnitType        string
	Description     string
	DifficultyLevel string
	SequenceNumber  string
	IconUrl         string
	BannerUrl       string
	Status          string
	CreateBy        string
	CreateTime      string
	UpdateTime      string
}

var learningUnitColumns = LearningUnitColumns{
	Id:              "id",
	UnitName:        "unit_name",
	UnitType:        "unit_type",
	Description:     "description",
	DifficultyLevel: "difficulty_level",
	SequenceNumber:  "sequence_number",
	IconUrl:         "icon_url",
	BannerUrl:       "banner_url",
	Status:          "status",
	CreateBy:        "create_by",
	CreateTime:      "create_time",
	UpdateTime:      "update_time",
}

func NewLearningUnitDao(handlers ...gdb.ModelHandler) *LearningUnitDao {
	return &LearningUnitDao{
		group:    "default",
		table:    "xy_learning_unit",
		columns:  learningUnitColumns,
		handlers: handlers,
	}
}

func (dao *LearningUnitDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *LearningUnitDao) Table() string { return dao.table }
func (dao *LearningUnitDao) Columns() LearningUnitColumns { return dao.columns }
func (dao *LearningUnitDao) Group() string { return dao.group }

func (dao *LearningUnitDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *LearningUnitDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
