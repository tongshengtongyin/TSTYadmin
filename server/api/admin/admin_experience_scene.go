package admin

import "github.com/gogf/gf/v2/frame/g"

type ExperienceSceneListReq struct {
	g.Meta    `path:"/admin/education/experience-scene" method:"get" tags:"education" summary:"体验场景列表"`
	SceneName string `p:"sceneName" json:"sceneName" dc:"场景名称搜索"`
	SceneType string `p:"sceneType" json:"sceneType" dc:"场景类型筛选"`
	Status    int    `p:"status" d:"-1" json:"status" dc:"状态:1启用,0禁用,-1全部"`
	Page      int    `p:"page" d:"1" json:"page" dc:"页码"`
	PageSize  int    `p:"pageSize" d:"20" json:"pageSize" dc:"每页数量"`
}

type ExperienceSceneListRes struct {
	List  []ExperienceSceneListItem `json:"list"`
	Total int                       `json:"total"`
}

type ExperienceSceneListItem struct {
	Id        uint64 `json:"id"`
	SceneName string `json:"sceneName"`
	SceneType string `json:"sceneType"`
	Config    string `json:"config"`
	Status    int    `json:"status"`
	Sort      int    `json:"sort"`
	Remark    string `json:"remark"`
	CreateTime int   `json:"createTime"`
	UpdateTime int   `json:"updateTime"`
}

type ExperienceSceneDetailReq struct {
	g.Meta `path:"/admin/education/experience-scene/detail" method:"get" tags:"education" summary:"体验场景详情"`
	Id     uint64 `p:"id" v:"required#场景ID不能为空" json:"id"`
}

type ExperienceSceneDetailRes struct {
	ExperienceSceneListItem
}

type ExperienceSceneSaveReq struct {
	g.Meta    `path:"/admin/education/experience-scene/save" method:"post" tags:"education" summary:"保存体验场景"`
	Id        uint64 `p:"id" json:"id" dc:"场景ID（为空表示新增）"`
	SceneName string `p:"sceneName" v:"required#场景名称不能为空" json:"sceneName"`
	SceneType string `p:"sceneType" d:"pinyin" json:"sceneType" dc:"场景类型"`
	Config    string `p:"config" json:"config" dc:"场景配置(JSON)"`
	Status    int    `p:"status" d:"1" json:"status" dc:"状态:0禁用,1启用"`
	Sort      int    `p:"sort" d:"0" json:"sort" dc:"排序"`
	Remark    string `p:"remark" json:"remark" dc:"备注"`
}

type ExperienceSceneSaveRes struct {
	Id uint64 `json:"id"`
}

type ExperienceSceneDeleteReq struct {
	g.Meta `path:"/admin/education/experience-scene/delete" method:"post" tags:"education" summary:"删除体验场景"`
	Id     uint64 `p:"id" v:"required#场景ID不能为空" json:"id"`
}

type ExperienceSceneDeleteRes struct{}
