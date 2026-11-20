package admin

import (
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/model/input/adminin"
)

type TeacherListReq struct {
	g.Meta `path:"/admin/teacher/list" method:"get" tags:"Teacher" summary:"教师列表"`
	adminin.TeacherListInp
}

type TeacherListRes struct {
	adminin.TeacherListModel
}

type TeacherDetailReq struct {
	g.Meta `path:"/admin/teacher/detail" method:"get" tags:"Teacher" summary:"教师详情"`
	adminin.TeacherDetailInp
}

type TeacherDetailRes struct {
	adminin.TeacherListItem
}

type TeacherSaveReq struct {
	g.Meta `path:"/admin/teacher/save" method:"post" tags:"Teacher" summary:"教师保存"`
	adminin.TeacherSaveInp
}

type TeacherSaveRes struct {
	Id uint64 `json:"id" dc:"教师ID"`
}

type TeacherDeleteReq struct {
	g.Meta `path:"/admin/teacher/delete" method:"post" tags:"Teacher" summary:"教师删除"`
	adminin.TeacherDeleteInp
}

type TeacherDeleteRes struct{}
