// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type ChildDao struct {
	table    string
	group    string
	columns  ChildColumns
	handlers []gdb.ModelHandler
}

type ChildColumns struct {
	Id           string
	UserId       string
	ClassDeptId  string
	SchoolDeptId string
	ChildNo      string
	FullName     string
	Nickname     string
	Gender       string
	BirthDate    string
	IdCard       string
	AvatarUrl    string
	Status       string
	CreateBy     string
	CreateTime   string
	UpdateTime   string
}

var childColumns = ChildColumns{
	Id:           "id",
	UserId:       "user_id",
	ClassDeptId:  "class_dept_id",
	SchoolDeptId: "school_dept_id",
	ChildNo:      "child_no",
	FullName:     "full_name",
	Nickname:     "nickname",
	Gender:       "gender",
	BirthDate:    "birth_date",
	IdCard:       "id_card",
	AvatarUrl:    "avatar_url",
	Status:       "status",
	CreateBy:     "create_by",
	CreateTime:   "create_time",
	UpdateTime:   "update_time",
}

func NewChildDao(handlers ...gdb.ModelHandler) *ChildDao {
	return &ChildDao{
		group:    "default",
		table:    "xy_child",
		columns:  childColumns,
		handlers: handlers,
	}
}

func (dao *ChildDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *ChildDao) Table() string { return dao.table }
func (dao *ChildDao) Columns() ChildColumns { return dao.columns }
func (dao *ChildDao) Group() string { return dao.group }

func (dao *ChildDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *ChildDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
