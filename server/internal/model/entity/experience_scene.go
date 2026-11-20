// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ExperienceScene is the golang structure for table xy_experience_scene.
type ExperienceScene struct {
	Id        uint64 `json:"id"        orm:"id"         description:"主键ID"`
	SceneName string `json:"sceneName" orm:"scene_name" description:"场景名称"`
	SceneType string `json:"sceneType" orm:"scene_type" description:"场景类型"`
	Config    string `json:"config"    orm:"config"     description:"场景配置(JSON)"`
	Status    int    `json:"status"    orm:"status"     description:"状态:0禁用,1启用"`
	Sort      int    `json:"sort"      orm:"sort"       description:"排序"`
	Remark    string `json:"remark"    orm:"remark"     description:"备注"`
	CreateBy  uint64 `json:"createBy"  orm:"create_by"  description:"创建人"`
	CreateTime uint   `json:"createTime" orm:"create_time" description:"创建时间"`
	UpdateTime uint   `json:"updateTime" orm:"update_time" description:"更新时间"`
}
