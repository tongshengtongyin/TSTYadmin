package admin

import (
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/model/input/adminin"
)

type ClassListReq struct {
	g.Meta `path:"/admin/class/list" method:"get" tags:"Class" summary:"班级列表"`
	adminin.ClassListInp
}

type ClassListRes struct {
	adminin.ClassListModel
}

type ClassDetailReq struct {
	g.Meta `path:"/admin/class/detail" method:"get" tags:"Class" summary:"班级详情"`
	adminin.ClassDetailInp
}

type ClassDetailRes struct {
	adminin.ClassListItem
}

type ClassSaveReq struct {
	g.Meta `path:"/admin/class/save" method:"post" tags:"Class" summary:"班级保存"`
	adminin.ClassSaveInp
}

type ClassSaveRes struct {
	Id uint64 `json:"id" dc:"班级ID"`
}

type ClassDeleteReq struct {
	g.Meta `path:"/admin/class/delete" method:"post" tags:"Class" summary:"班级删除"`
	adminin.ClassDeleteInp
}

type ClassDeleteRes struct{}
