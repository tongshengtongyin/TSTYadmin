package admin

import (
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/model/input/adminin"
)

type LearningUnitListReq struct {
	g.Meta `path:"/admin/learning-unit/list" method:"get" tags:"LearningUnit" summary:"学习单元列表"`
	adminin.LearningUnitListInp
}

type LearningUnitListRes struct {
	adminin.LearningUnitListModel
}

type LearningUnitDetailReq struct {
	g.Meta `path:"/admin/learning-unit/detail" method:"get" tags:"LearningUnit" summary:"学习单元详情"`
	adminin.LearningUnitDetailInp
}

type LearningUnitDetailRes struct {
	adminin.LearningUnitListItem
}

type LearningUnitSaveReq struct {
	g.Meta `path:"/admin/learning-unit/save" method:"post" tags:"LearningUnit" summary:"学习单元保存"`
	adminin.LearningUnitSaveInp
}

type LearningUnitSaveRes struct {
	Id uint64 `json:"id" dc:"单元ID"`
}

type LearningUnitDeleteReq struct {
	g.Meta `path:"/admin/learning-unit/delete" method:"post" tags:"LearningUnit" summary:"学习单元删除"`
	adminin.LearningUnitDeleteInp
}

type LearningUnitDeleteRes struct{}
