// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import "github.com/gogf/gf/v2/os/gtime"

// ChildLearningStats is the golang structure for table xy_child_learning_stats.
type ChildLearningStats struct {
	Id                uint64      `json:"id"                orm:"id"                  description:"主键ID"`
	ChildId           uint64      `json:"childId"           orm:"child_id"            description:"幼儿ID"`
	TotalLessons      int         `json:"totalLessons"      orm:"total_lessons"       description:"总课次"`
	TotalLevelsCompleted int      `json:"totalLevelsCompleted" orm:"total_levels_completed" description:"总关卡完成数"`
	TotalUnitsCompleted  int      `json:"totalUnitsCompleted"  orm:"total_units_completed"  description:"总单元完成数"`
	TotalStars        int         `json:"totalStars"        orm:"total_stars"         description:"总星星数"`
	AvgScore          float64     `json:"avgScore"          orm:"avg_score"           description:"平均分"`
	TotalMinutes      int         `json:"totalMinutes"      orm:"total_minutes"       description:"总学习分钟"`
	ConsecutiveDays   int         `json:"consecutiveDays"   orm:"consecutive_days"    description:"连续学习天数"`
	LongestStreakDays int         `json:"longestStreakDays" orm:"longest_streak_days" description:"最长连续学习天数"`
	LastLearningDate  *gtime.Time `json:"lastLearningDate"  orm:"last_learning_date"  description:"最后学习日期"`
	UpdateTime        uint        `json:"updateTime"        orm:"update_time"         description:"更新时间"`
}
