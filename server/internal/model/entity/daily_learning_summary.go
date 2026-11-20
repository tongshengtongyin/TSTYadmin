// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import "github.com/gogf/gf/v2/os/gtime"

// DailyLearningSummary is the golang structure for table xy_daily_learning_summary.
type DailyLearningSummary struct {
	Id            uint64      `json:"id"            orm:"id"             description:"主键ID"`
	ChildId       uint64      `json:"childId"       orm:"child_id"       description:"幼儿ID"`
	ClassDeptId   uint64      `json:"classDeptId"   orm:"class_dept_id"  description:"班级部门ID"`
	SchoolDeptId  uint64      `json:"schoolDeptId"  orm:"school_dept_id" description:"学校部门ID"`
	SummaryDate   *gtime.Time `json:"summaryDate"   orm:"summary_date"   description:"汇总日期"`
	LessonCount   int         `json:"lessonCount"   orm:"lesson_count"   description:"课次数"`
	TotalMinutes  int         `json:"totalMinutes"  orm:"total_minutes"  description:"学习总分钟"`
	AvgScore      float64     `json:"avgScore"      orm:"avg_score"      description:"平均分"`
	TotalStars    int         `json:"totalStars"    orm:"total_stars"    description:"获得星星数"`
	CreateTime    uint        `json:"createTime"    orm:"create_time"    description:"创建时间"`
}
