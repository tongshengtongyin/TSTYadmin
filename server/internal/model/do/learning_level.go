// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// LearningLevel is the golang structure of table xy_learning_level for DAO operations.
type LearningLevel struct {
	g.Meta            `orm:"table:xy_learning_level, do:true"`
	Id                any
	UnitId            any
	LevelName         any
	Description       any
	SequenceNumber    any
	MinScoreToPass    any
	TimeLimitSeconds  any
	UnlockCondition   any
	Status            any
	CreateBy          any
	CreateTime        any
	UpdateTime        any
}
