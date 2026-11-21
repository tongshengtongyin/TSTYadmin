package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type AdminSchoolDao struct {
	table    string
	group    string
	columns  AdminSchoolColumns
	handlers []gdb.ModelHandler
}

type AdminSchoolColumns struct {
	Id           string
	AdminUserId  string
	SchoolDeptId string
	CreateTime   string
}

var adminSchoolColumns = AdminSchoolColumns{
	Id:           "id",
	AdminUserId:  "admin_user_id",
	SchoolDeptId: "school_dept_id",
	CreateTime:   "create_time",
}

func NewAdminSchoolDao(handlers ...gdb.ModelHandler) *AdminSchoolDao {
	return &AdminSchoolDao{
		group:    "default",
		table:    "xy_admin_school",
		columns:  adminSchoolColumns,
		handlers: handlers,
	}
}

func (dao *AdminSchoolDao) DB() gdb.DB {
	return g.DB(dao.group)
}

func (dao *AdminSchoolDao) Table() string {
	return dao.table
}

func (dao *AdminSchoolDao) Columns() AdminSchoolColumns {
	return dao.columns
}

func (dao *AdminSchoolDao) Group() string {
	return dao.group
}

func (dao *AdminSchoolDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *AdminSchoolDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}