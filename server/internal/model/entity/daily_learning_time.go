// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import "github.com/gogf/gf/v2/os/gtime"

// DailyLearningTime is the golang structure for table xy_daily_learning_time.
type DailyLearningTime struct {
	Id             uint64      `json:"id"             orm:"id"              description:"主键ID"`
	ChildId        uint64      `json:"childId"        orm:"child_id"        description:"幼儿ID"`
	LearnSeconds   int         `json:"learnSeconds"   orm:"learn_seconds"   description:"学习秒数"`
	AiChatSeconds  int         `json:"aiChatSeconds"  orm:"ai_chat_seconds" description:"AI对话秒数"`
	TotalSeconds   int         `json:"totalSeconds"   orm:"total_seconds"   description:"总秒数"`
	RecordDate     *gtime.Time `json:"recordDate"     orm:"record_date"     description:"记录日期"`
	CreateTime     uint        `json:"createTime"     orm:"create_time"     description:"创建时间"`
	UpdateTime     uint        `json:"updateTime"     orm:"update_time"     description:"更新时间"`
}
