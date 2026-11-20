// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// LearningUnit is the golang structure of table xy_learning_unit for DAO operations.
type LearningUnit struct {
	g.Meta          `orm:"table:xy_learning_unit, do:true"`
	Id              any
	UnitName        any
	UnitType        any
	Description     any
	DifficultyLevel any
	SequenceNumber  any
	IconUrl         any
	BannerUrl       any
	Status          any
	CreateBy        any
	CreateTime      any
	UpdateTime      any
}
