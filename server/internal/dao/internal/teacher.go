// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type TeacherDao struct {
	table    string
	group    string
	columns  TeacherColumns
	handlers []gdb.ModelHandler
}

type TeacherColumns struct {
	Id            string
	UserId        string
	SchoolDeptId  string
	TeacherNo     string
	FullName      string
	Phone         string
	Email         string
	AvatarUrl     string
	Status        string
	LastLoginTime string
	CreateBy      string
	CreateTime    string
	UpdateTime    string
}

var teacherColumns = TeacherColumns{
	Id:            "id",
	UserId:        "user_id",
	SchoolDeptId:  "school_dept_id",
	TeacherNo:     "teacher_no",
	FullName:      "full_name",
	Phone:         "phone",
	Email:         "email",
	AvatarUrl:     "avatar_url",
	Status:        "status",
	LastLoginTime: "last_login_time",
	CreateBy:      "create_by",
	CreateTime:    "create_time",
	UpdateTime:    "update_time",
}

func NewTeacherDao(handlers ...gdb.ModelHandler) *TeacherDao {
	return &TeacherDao{
		group:    "default",
		table:    "xy_teacher",
		columns:  teacherColumns,
		handlers: handlers,
	}
}

func (dao *TeacherDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *TeacherDao) Table() string { return dao.table }
func (dao *TeacherDao) Columns() TeacherColumns { return dao.columns }
func (dao *TeacherDao) Group() string { return dao.group }

func (dao *TeacherDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *TeacherDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
