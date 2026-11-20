// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type ParentDao struct {
	table    string
	group    string
	columns  ParentColumns
	handlers []gdb.ModelHandler
}

type ParentColumns struct {
	Id            string
	UserId        string
	ChildId       string
	FullName      string
	Phone         string
	Relationship  string
	AuditStatus   string
	Status        string
	LastLoginTime string
	CreateBy      string
	CreateTime    string
	UpdateTime    string
}

var parentColumns = ParentColumns{
	Id:            "id",
	UserId:        "user_id",
	ChildId:       "child_id",
	FullName:      "full_name",
	Phone:         "phone",
	Relationship:  "relationship",
	AuditStatus:   "audit_status",
	Status:        "status",
	LastLoginTime: "last_login_time",
	CreateBy:      "create_by",
	CreateTime:    "create_time",
	UpdateTime:    "update_time",
}

func NewParentDao(handlers ...gdb.ModelHandler) *ParentDao {
	return &ParentDao{
		group:    "default",
		table:    "xy_parent",
		columns:  parentColumns,
		handlers: handlers,
	}
}

func (dao *ParentDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *ParentDao) Table() string { return dao.table }
func (dao *ParentDao) Columns() ParentColumns { return dao.columns }
func (dao *ParentDao) Group() string { return dao.group }

func (dao *ParentDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *ParentDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
