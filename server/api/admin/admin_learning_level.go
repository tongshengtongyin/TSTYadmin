package admin

import (
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/model/input/adminin"
)

type LearningLevelListReq struct {
	g.Meta `path:"/admin/learning-level/list" method:"get" tags:"LearningLevel" summary:"学习关卡列表"`
	adminin.LearningLevelListInp
}

type LearningLevelListRes struct {
	adminin.LearningLevelListModel
}

type LearningLevelDetailReq struct {
	g.Meta `path:"/admin/learning-level/detail" method:"get" tags:"LearningLevel" summary:"学习关卡详情"`
	adminin.LearningLevelDetailInp
}

type LearningLevelDetailRes struct {
	adminin.LearningLevelListItem
}

type LearningLevelSaveReq struct {
	g.Meta `path:"/admin/learning-level/save" method:"post" tags:"LearningLevel" summary:"学习关卡保存"`
	adminin.LearningLevelSaveInp
}

type LearningLevelSaveRes struct {
	Id uint64 `json:"id" dc:"关卡ID"`
}

type LearningLevelDeleteReq struct {
	g.Meta `path:"/admin/learning-level/delete" method:"post" tags:"LearningLevel" summary:"学习关卡删除"`
	adminin.LearningLevelDeleteInp
}

type LearningLevelDeleteRes struct{}
