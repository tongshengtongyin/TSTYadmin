// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ChildLevelStatus is the golang structure for table xy_child_level_status.
type ChildLevelStatus struct {
	Id                  uint64 `json:"id"                  orm:"id"                   description:"主键ID"`
	ChildId             uint64 `json:"childId"             orm:"child_id"             description:"幼儿ID"`
	LevelId             uint64 `json:"levelId"             orm:"level_id"             description:"关卡ID"`
	Status              string `json:"status"              orm:"status"               description:"状态"`
	BestScore           int    `json:"bestScore"           orm:"best_score"           description:"最高得分"`
	BestStars           int    `json:"bestStars"           orm:"best_stars"           description:"最高星星数"`
	AttemptCount        int    `json:"attemptCount"        orm:"attempt_count"        description:"尝试次数"`
	FirstCompletedTime  uint   `json:"firstCompletedTime"  orm:"first_completed_time" description:"首次完成时间"`
	LastPlayedTime      uint   `json:"lastPlayedTime"      orm:"last_played_time"     description:"最后游玩时间"`
	UpdateTime          uint   `json:"updateTime"          orm:"update_time"          description:"更新时间"`
}
