package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type RegistrationCodeDao struct {
	table    string
	group    string
	columns  RegistrationCodeColumns
	handlers []gdb.ModelHandler
}

type RegistrationCodeColumns struct {
	Id            string
	Code          string
	Status        string
	ExpireTime    string
	UsedByChildId string
	UsedAt        string
	CreateBy      string
	CreateTime    string
	UpdateTime    string
}

var registrationCodeColumns = RegistrationCodeColumns{
	Id:            "id",
	Code:          "code",
	Status:        "status",
	ExpireTime:    "expire_time",
	UsedByChildId: "used_by_child_id",
	UsedAt:        "used_at",
	CreateBy:      "create_by",
	CreateTime:    "create_time",
	UpdateTime:    "update_time",
}

func NewRegistrationCodeDao(handlers ...gdb.ModelHandler) *RegistrationCodeDao {
	return &RegistrationCodeDao{
		group:    "default",
		table:    "xy_registration_code",
		columns:  registrationCodeColumns,
		handlers: handlers,
	}
}

func (dao *RegistrationCodeDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *RegistrationCodeDao) Table() string { return dao.table }
func (dao *RegistrationCodeDao) Columns() RegistrationCodeColumns { return dao.columns }
func (dao *RegistrationCodeDao) Group() string { return dao.group }

func (dao *RegistrationCodeDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *RegistrationCodeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
