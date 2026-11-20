// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// LearningLevel is the golang structure for table xy_learning_level.
type LearningLevel struct {
	Id               uint64 `json:"id"               orm:"id"                 description:"主键ID"`
	UnitId           uint64 `json:"unitId"           orm:"unit_id"            description:"所属单元ID"`
	LevelName        string `json:"levelName"        orm:"level_name"         description:"关卡名称"`
	Description      string `json:"description"      orm:"description"        description:"关卡描述"`
	SequenceNumber   int    `json:"sequenceNumber"   orm:"sequence_number"    description:"排序序号"`
	MinScoreToPass   int    `json:"minScoreToPass"   orm:"min_score_to_pass"  description:"通关最低分数"`
	TimeLimitSeconds int    `json:"timeLimitSeconds" orm:"time_limit_seconds" description:"时间限制(秒)"`
	UnlockCondition  string `json:"unlockCondition"  orm:"unlock_condition"   description:"解锁条件"`
	Status           int    `json:"status"           orm:"status"             description:"状态:0禁用,1启用"`
	CreateBy         uint64 `json:"createBy"         orm:"create_by"          description:"创建人"`
	CreateTime       uint   `json:"createTime"       orm:"create_time"        description:"创建时间"`
	UpdateTime       uint   `json:"updateTime"       orm:"update_time"        description:"更新时间"`
}
