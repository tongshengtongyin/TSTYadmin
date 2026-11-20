// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type DeviceLoginDao struct {
	table    string
	group    string
	columns  DeviceLoginColumns
	handlers []gdb.ModelHandler
}

type DeviceLoginColumns struct {
	Id           string
	UserId       string
	DeviceId     string
	DeviceType   string
	DeviceName   string
	AppVersion   string
	RefreshToken string
	TokenExpire  string
	LastLoginIp  string
	LastLoginAt  string
	CreateTime   string
	UpdateTime   string
}

var deviceLoginColumns = DeviceLoginColumns{
	Id:           "id",
	UserId:       "user_id",
	DeviceId:     "device_id",
	DeviceType:   "device_type",
	DeviceName:   "device_name",
	AppVersion:   "app_version",
	RefreshToken: "refresh_token",
	TokenExpire:  "token_expire",
	LastLoginIp:  "last_login_ip",
	LastLoginAt:  "last_login_at",
	CreateTime:   "create_time",
	UpdateTime:   "update_time",
}

func NewDeviceLoginDao(handlers ...gdb.ModelHandler) *DeviceLoginDao {
	return &DeviceLoginDao{
		group:    "default",
		table:    "xy_device_login",
		columns:  deviceLoginColumns,
		handlers: handlers,
	}
}

func (dao *DeviceLoginDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *DeviceLoginDao) Table() string { return dao.table }
func (dao *DeviceLoginDao) Columns() DeviceLoginColumns { return dao.columns }
func (dao *DeviceLoginDao) Group() string { return dao.group }

func (dao *DeviceLoginDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *DeviceLoginDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
