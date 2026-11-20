package admin

import (
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/model/input/adminin"
)

type ParentListReq struct {
	g.Meta `path:"/admin/parent/list" method:"get" tags:"Parent" summary:"家长列表"`
	adminin.ParentListInp
}

type ParentListRes struct {
	adminin.ParentListModel
}

type ParentDetailReq struct {
	g.Meta `path:"/admin/parent/detail" method:"get" tags:"Parent" summary:"家长详情"`
	adminin.ParentDetailInp
}

type ParentDetailRes struct {
	adminin.ParentListItem
}

type ParentSaveReq struct {
	g.Meta `path:"/admin/parent/save" method:"post" tags:"Parent" summary:"家长保存"`
	adminin.ParentSaveInp
}

type ParentSaveRes struct {
	Id uint64 `json:"id" dc:"家长ID"`
}

type ParentDeleteReq struct {
	g.Meta `path:"/admin/parent/delete" method:"post" tags:"Parent" summary:"家长删除"`
	adminin.ParentDeleteInp
}

type ParentDeleteRes struct{}
