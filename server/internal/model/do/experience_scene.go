package do

import "github.com/gogf/gf/v2/frame/g"

type ExperienceScene struct {
	g.Meta     `orm:"table:xy_experience_scene, do:true"`
	Id         any
	SceneName  any
	SceneType  any
	Config     any
	Status     any
	Sort       any
	Remark     any
	CreateBy   any
	CreateTime any
	UpdateTime any
}
