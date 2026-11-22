package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type HomeworkDao struct {
	table    string
	group    string
	columns  HomeworkColumns
	handlers []gdb.ModelHandler
}

type HomeworkColumns struct {
	Id          string
	Title       string
	ClassDeptId string
	Content     string
	Deadline    string
	Status      string
	CreateBy    string
	CreateTime  string
	UpdateTime  string
}

var homeworkColumns = HomeworkColumns{
	Id:          "id",
	Title:       "title",
	ClassDeptId: "class_dept_id",
	Content:     "content",
	Deadline:    "deadline",
	Status:      "status",
	CreateBy:    "create_by",
	CreateTime:  "create_time",
	UpdateTime:  "update_time",
}

func NewHomeworkDao(handlers ...gdb.ModelHandler) *HomeworkDao {
	return &HomeworkDao{
		group:    "default",
		table:    "xy_homework",
		columns:  homeworkColumns,
		handlers: handlers,
	}
}

func (dao *HomeworkDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *HomeworkDao) Table() string { return dao.table }
func (dao *HomeworkDao) Columns() HomeworkColumns { return dao.columns }
func (dao *HomeworkDao) Group() string { return dao.group }

func (dao *HomeworkDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *HomeworkDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
