package admin

import (
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/model/input/adminin"
)

type HomeworkListReq struct {
	g.Meta `path:"/admin/homework/list" method:"get" tags:"Homework" summary:"作业列表"`
	adminin.HomeworkListInp
}

type HomeworkListRes struct {
	adminin.HomeworkListModel
}

type HomeworkSaveReq struct {
	g.Meta `path:"/admin/homework/save" method:"post" tags:"Homework" summary:"作业保存"`
	adminin.HomeworkSaveInp
}

type HomeworkSaveRes struct {
	Id uint64 `json:"id" dc:"作业ID"`
}

type HomeworkDeleteReq struct {
	g.Meta `path:"/admin/homework/delete" method:"post" tags:"Homework" summary:"作业删除"`
	adminin.HomeworkDeleteInp
}

type HomeworkDeleteRes struct{}

type HomeworkPublishReq struct {
	g.Meta `path:"/admin/homework/publish" method:"post" tags:"Homework" summary:"作业发布"`
	adminin.HomeworkPublishInp
}

type HomeworkPublishRes struct{}

type HomeworkWithdrawReq struct {
	g.Meta `path:"/admin/homework/withdraw" method:"post" tags:"Homework" summary:"作业撤回"`
	adminin.HomeworkWithdrawInp
}

type HomeworkWithdrawRes struct{}
