// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// DailyLearningSummary is the golang structure of table xy_daily_learning_summary for DAO operations.
type DailyLearningSummary struct {
	g.Meta       `orm:"table:xy_daily_learning_summary, do:true"`
	Id           any
	ChildId      any
	ClassDeptId  any
	SchoolDeptId any
	SummaryDate  any
	LessonCount  any
	TotalMinutes any
	AvgScore     any
	TotalStars   any
	CreateTime   any
}
