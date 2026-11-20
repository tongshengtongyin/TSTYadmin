// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// ChildLearningStats is the golang structure of table xy_child_learning_stats for DAO operations.
type ChildLearningStats struct {
	g.Meta             `orm:"table:xy_child_learning_stats, do:true"`
	Id                 any
	ChildId            any
	TotalLessons       any
	TotalStars         any
	AvgScore           any
	TotalMinutes       any
	ConsecutiveDays    any
	LastLearningDate   any
	UpdateTime         any
}
