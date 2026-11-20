// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// ChildLevelStatus is the golang structure of table xy_child_level_status for DAO operations.
type ChildLevelStatus struct {
	g.Meta              `orm:"table:xy_child_level_status, do:true"`
	Id                  any
	ChildId             any
	LevelId             any
	Status              any
	BestScore           any
	AttemptCount        any
	FirstCompletedTime  any
	LastPlayedTime      any
	UpdateTime          any
}
