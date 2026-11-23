package dao

import "xygo/internal/dao/internal"

type registrationCodeDao struct {
	*internal.RegistrationCodeDao
}

var (
	RegistrationCode = registrationCodeDao{internal.NewRegistrationCodeDao()}
)
