package admin

import (
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/model/input/adminin"
)

type SchoolListReq struct {
	g.Meta `path:"/admin/school/list" method:"get" tags:"School" summary:"学校列表"`
	adminin.SchoolListInp
}

type SchoolListRes struct {
	adminin.SchoolListModel
}

type SchoolDetailReq struct {
	g.Meta `path:"/admin/school/detail" method:"get" tags:"School" summary:"学校详情"`
	adminin.SchoolDetailInp
}

type SchoolDetailRes struct {
	adminin.SchoolListItem
}

type SchoolSaveReq struct {
	g.Meta `path:"/admin/school/save" method:"post" tags:"School" summary:"学校保存"`
	adminin.SchoolSaveInp
}

type SchoolSaveRes struct {
	Id uint64 `json:"id" dc:"学校ID"`
}

type SchoolDeleteReq struct {
	g.Meta `path:"/admin/school/delete" method:"post" tags:"School" summary:"学校删除"`
	adminin.SchoolDeleteInp
}

type SchoolDeleteRes struct{}
