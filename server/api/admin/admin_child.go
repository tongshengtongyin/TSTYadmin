package admin

import (
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/model/input/adminin"
)

type ChildListReq struct {
	g.Meta `path:"/admin/child/list" method:"get" tags:"Child" summary:"幼儿列表"`
	adminin.ChildListInp
}

type ChildListRes struct {
	adminin.ChildListModel
}

type ChildDetailReq struct {
	g.Meta `path:"/admin/child/detail" method:"get" tags:"Child" summary:"幼儿详情"`
	adminin.ChildDetailInp
}

type ChildDetailRes struct {
	adminin.ChildListItem
}

type ChildSaveReq struct {
	g.Meta `path:"/admin/child/save" method:"post" tags:"Child" summary:"幼儿保存"`
	adminin.ChildSaveInp
}

type ChildSaveRes struct {
	Id uint64 `json:"id" dc:"幼儿ID"`
}

type ChildDeleteReq struct {
	g.Meta `path:"/admin/child/delete" method:"post" tags:"Child" summary:"幼儿删除"`
	adminin.ChildDeleteInp
}

type ChildDeleteRes struct{}
