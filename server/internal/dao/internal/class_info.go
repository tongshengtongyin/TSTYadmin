// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type ClassInfoDao struct {
	table    string
	group    string
	columns  ClassInfoColumns
	handlers []gdb.ModelHandler
}

type ClassInfoColumns struct {
	Id              string
	DeptId          string
	SchoolDeptId    string
	GradeDeptId     string
	TeacherId       string
	MaxStudents     string
	CurrentStudents string
	Description     string
	Status          string
	CreateBy        string
	CreateTime      string
	UpdateTime      string
}

var classInfoColumns = ClassInfoColumns{
	Id:              "id",
	DeptId:          "dept_id",
	SchoolDeptId:    "school_dept_id",
	GradeDeptId:     "grade_dept_id",
	TeacherId:       "teacher_id",
	MaxStudents:     "max_students",
	CurrentStudents: "current_students",
	Description:     "description",
	Status:          "status",
	CreateBy:        "create_by",
	CreateTime:      "create_time",
	UpdateTime:      "update_time",
}

func NewClassInfoDao(handlers ...gdb.ModelHandler) *ClassInfoDao {
	return &ClassInfoDao{
		group:    "default",
		table:    "xy_class_info",
		columns:  classInfoColumns,
		handlers: handlers,
	}
}

func (dao *ClassInfoDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *ClassInfoDao) Table() string { return dao.table }
func (dao *ClassInfoDao) Columns() ClassInfoColumns { return dao.columns }
func (dao *ClassInfoDao) Group() string { return dao.group }

func (dao *ClassInfoDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *ClassInfoDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
