package adminin

type LearningUnitListInp struct {
	UnitName string `p:"unitName" json:"unitName" dc:"单元名称搜索"`
	UnitType string `p:"unitType" json:"unitType" dc:"单元类型筛选"`
	Status   int    `p:"status"   d:"-1" json:"status" dc:"状态:1启用,0禁用,-1全部"`
	Page     int    `p:"page"     d:"1" json:"page" dc:"页码"`
	PageSize int    `p:"pageSize" d:"20" json:"pageSize" dc:"每页数量"`
}

type LearningUnitListItem struct {
	Id              uint64 `json:"id"              dc:"主键ID"`
	UnitName        string `json:"unitName"        dc:"单元名称"`
	UnitType        string `json:"unitType"        dc:"单元类型"`
	Description     string `json:"description"     dc:"单元描述"`
	DifficultyLevel int    `json:"difficultyLevel" dc:"难度等级"`
	SequenceNumber  int    `json:"sequenceNumber"  dc:"排序序号"`
	IconUrl         string `json:"iconUrl"         dc:"图标地址"`
	BannerUrl       string `json:"bannerUrl"       dc:"横幅地址"`
	Status          int    `json:"status"          dc:"状态"`
	LevelCount      int    `json:"levelCount"      dc:"关卡数量"`
	CreateTime      int    `json:"createTime"      dc:"创建时间"`
	UpdateTime      int    `json:"updateTime"      dc:"更新时间"`
}

type LearningUnitListModel struct {
	List  []*LearningUnitListItem `json:"list"  dc:"数据列表"`
	Total int                     `json:"total" dc:"总数"`
}

type LearningUnitDetailInp struct {
	Id uint64 `p:"id" v:"required#单元ID不能为空" json:"id" dc:"单元ID"`
}

type LearningUnitSaveInp struct {
	Id              uint64 `p:"id"              json:"id"              dc:"单元ID（为空表示新增）"`
	UnitName        string `p:"unitName"        v:"required#单元名称不能为空" json:"unitName" dc:"单元名称"`
	UnitType        string `p:"unitType"        d:"normal" json:"unitType" dc:"单元类型"`
	Description     string `p:"description"     json:"description"     dc:"单元描述"`
	DifficultyLevel int    `p:"difficultyLevel" d:"1" json:"difficultyLevel" dc:"难度等级:1简单,2中等,3困难"`
	SequenceNumber  int    `p:"sequenceNumber"  d:"0" json:"sequenceNumber" dc:"排序序号"`
	IconUrl         string `p:"iconUrl"         json:"iconUrl"         dc:"图标地址"`
	BannerUrl       string `p:"bannerUrl"       json:"bannerUrl"       dc:"横幅地址"`
	Status          int    `p:"status"          d:"1" json:"status" dc:"状态:0禁用,1启用"`
}

type LearningUnitDeleteInp struct {
	Id uint64 `p:"id" v:"required#单元ID不能为空" json:"id" dc:"单元ID"`
}
