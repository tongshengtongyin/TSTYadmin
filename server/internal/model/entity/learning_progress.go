// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// LearningProgress is the golang structure for table xy_learning_progress.
type LearningProgress struct {
	Id              uint64 `json:"id"              orm:"id"                description:"主键ID"`
	ChildId         uint64 `json:"childId"         orm:"child_id"          description:"幼儿ID"`
	LessonId        uint64 `json:"lessonId"        orm:"lesson_id"         description:"课程ID"`
	LevelId         uint64 `json:"levelId"         orm:"level_id"          description:"关卡ID"`
	UnitId          uint64 `json:"unitId"          orm:"unit_id"           description:"单元ID"`
	Score           int    `json:"score"           orm:"score"             description:"得分"`
	AccuracyScore   int    `json:"accuracyScore"   orm:"accuracy_score"    description:"准确度得分"`
	FluencyScore    int    `json:"fluencyScore"    orm:"fluency_score"     description:"流畅度得分"`
	ToneScore       int    `json:"toneScore"       orm:"tone_score"        description:"声调得分"`
	PhoneScore      int    `json:"phoneScore"      orm:"phone_score"       description:"音素得分"`
	IntegrityScore  int    `json:"integrityScore"  orm:"integrity_score"   description:"完整度得分"`
	Stars           int    `json:"stars"           orm:"stars"             description:"星星数(1-3)"`
	IsPassed        int    `json:"isPassed"        orm:"is_passed"         description:"是否通过通关线:0否,1是"`
	DurationSeconds int    `json:"durationSeconds" orm:"duration_seconds"  description:"学习时长(秒)"`
	Completed       int    `json:"completed"       orm:"completed"         description:"是否完成"`
	IsRejected      int    `json:"isRejected"      orm:"is_rejected"       description:"是否被拒绝:0否,1是"`
	ExceptInfo      int    `json:"exceptInfo"      orm:"except_info"       description:"异常信息码"`
	CompletedTime   uint   `json:"completedTime"   orm:"completed_time"    description:"完成时间"`
	CreateTime      uint   `json:"createTime"      orm:"create_time"       description:"创建时间"`
}
