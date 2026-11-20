// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// LearningProgress is the golang structure of table xy_learning_progress for DAO operations.
type LearningProgress struct {
	g.Meta          `orm:"table:xy_learning_progress, do:true"`
	Id              any
	ChildId         any
	LessonId        any
	LevelId         any
	UnitId          any
	Score           any
	DurationSeconds any
	Completed       any
	CompletedTime   any
	CreateTime      any
}
