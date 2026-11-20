// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type SchoolInfoDao struct {
	table    string
	group    string
	columns  SchoolInfoColumns
	handlers []gdb.ModelHandler
}

type SchoolInfoColumns struct {
	Id         string
	DeptId     string
	SchoolCode string
	SchoolType string
	Address    string
	Status     string
	CreateBy   string
	CreateTime string
	UpdateTime string
}

var schoolInfoColumns = SchoolInfoColumns{
	Id:         "id",
	DeptId:     "dept_id",
	SchoolCode: "school_code",
	SchoolType: "school_type",
	Address:    "address",
	Status:     "status",
	CreateBy:   "create_by",
	CreateTime: "create_time",
	UpdateTime: "update_time",
}

func NewSchoolInfoDao(handlers ...gdb.ModelHandler) *SchoolInfoDao {
	return &SchoolInfoDao{
		group:    "default",
		table:    "xy_school_info",
		columns:  schoolInfoColumns,
		handlers: handlers,
	}
}

func (dao *SchoolInfoDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *SchoolInfoDao) Table() string { return dao.table }
func (dao *SchoolInfoDao) Columns() SchoolInfoColumns { return dao.columns }
func (dao *SchoolInfoDao) Group() string { return dao.group }

func (dao *SchoolInfoDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *SchoolInfoDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
