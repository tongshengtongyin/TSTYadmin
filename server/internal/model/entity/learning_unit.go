// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// LearningUnit is the golang structure for table xy_learning_unit.
type LearningUnit struct {
	Id              uint64 `json:"id"              orm:"id"                description:"主键ID"`
	UnitName        string `json:"unitName"        orm:"unit_name"         description:"单元名称"`
	UnitType        string `json:"unitType"        orm:"unit_type"         description:"单元类型"`
	Description     string `json:"description"     orm:"description"       description:"单元描述"`
	DifficultyLevel int    `json:"difficultyLevel" orm:"difficulty_level"  description:"难度等级"`
	SequenceNumber  int    `json:"sequenceNumber"  orm:"sequence_number"   description:"排序序号"`
	IconUrl         string `json:"iconUrl"         orm:"icon_url"          description:"图标地址"`
	BannerUrl       string `json:"bannerUrl"       orm:"banner_url"        description:"横幅地址"`
	Status          int    `json:"status"          orm:"status"            description:"状态:0禁用,1启用"`
	CreateBy        uint64 `json:"createBy"        orm:"create_by"         description:"创建人"`
	CreateTime      uint   `json:"createTime"      orm:"create_time"       description:"创建时间"`
	UpdateTime      uint   `json:"updateTime"      orm:"update_time"       description:"更新时间"`
}
