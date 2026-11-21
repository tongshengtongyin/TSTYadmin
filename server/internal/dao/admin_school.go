package dao

import (
	"xygo/internal/dao/internal"
)

type adminSchoolDao struct {
	*internal.AdminSchoolDao
}

var (
	AdminSchool = adminSchoolDao{internal.NewAdminSchoolDao()}
)