package adminin

type LearningLevelListInp struct {
	UnitId   uint64 `p:"unitId"   json:"unitId"   dc:"单元ID筛选"`
	LevelName string `p:"levelName" json:"levelName" dc:"关卡名称搜索"`
	Status   int    `p:"status"   d:"-1" json:"status" dc:"状态:1启用,0禁用,-1全部"`
	Page     int    `p:"page"     d:"1" json:"page" dc:"页码"`
	PageSize int    `p:"pageSize" d:"20" json:"pageSize" dc:"每页数量"`
}

type LearningLevelListItem struct {
	Id               uint64 `json:"id"               dc:"主键ID"`
	UnitId           uint64 `json:"unitId"           dc:"所属单元ID"`
	UnitName         string `json:"unitName"         dc:"所属单元名称"`
	LevelName        string `json:"levelName"        dc:"关卡名称"`
	Description      string `json:"description"      dc:"关卡描述"`
	SequenceNumber   int    `json:"sequenceNumber"   dc:"排序序号"`
	MinScoreToPass   int    `json:"minScoreToPass"   dc:"通关最低分数"`
	TimeLimitSeconds int    `json:"timeLimitSeconds" dc:"时间限制(秒)"`
	UnlockCondition  string `json:"unlockCondition"  dc:"解锁条件"`
	Status           int    `json:"status"           dc:"状态"`
	LessonCount      int    `json:"lessonCount"      dc:"课程数量"`
	CreateTime       int    `json:"createTime"       dc:"创建时间"`
	UpdateTime       int    `json:"updateTime"       dc:"更新时间"`
}

type LearningLevelListModel struct {
	List  []*LearningLevelListItem `json:"list"  dc:"数据列表"`
	Total int                      `json:"total" dc:"总数"`
}

type LearningLevelDetailInp struct {
	Id uint64 `p:"id" v:"required#关卡ID不能为空" json:"id" dc:"关卡ID"`
}

type LearningLevelSaveInp struct {
	Id               uint64 `p:"id"               json:"id"               dc:"关卡ID（为空表示新增）"`
	UnitId           uint64 `p:"unitId"           v:"required#单元ID不能为空" json:"unitId" dc:"所属单元ID"`
	LevelName        string `p:"levelName"        v:"required#关卡名称不能为空" json:"levelName" dc:"关卡名称"`
	Description      string `p:"description"      json:"description"      dc:"关卡描述"`
	SequenceNumber   int    `p:"sequenceNumber"   d:"0" json:"sequenceNumber" dc:"排序序号"`
	MinScoreToPass   int    `p:"minScoreToPass"   d:"60" json:"minScoreToPass" dc:"通关最低分数"`
	TimeLimitSeconds int    `p:"timeLimitSeconds" d:"0" json:"timeLimitSeconds" dc:"时间限制(秒)"`
	UnlockCondition  string `p:"unlockCondition"  json:"unlockCondition"  dc:"解锁条件"`
	Status           int    `p:"status"           d:"1" json:"status" dc:"状态:0禁用,1启用"`
}

type LearningLevelDeleteInp struct {
	Id uint64 `p:"id" v:"required#关卡ID不能为空" json:"id" dc:"关卡ID"`
}
