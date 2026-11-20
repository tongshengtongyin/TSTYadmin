package admin

import (
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/model/input/adminin"
)

type LearningLessonListReq struct {
	g.Meta `path:"/admin/learning-lesson/list" method:"get" tags:"LearningLesson" summary:"学习课程列表"`
	adminin.LearningLessonListInp
}

type LearningLessonListRes struct {
	adminin.LearningLessonListModel
}

type LearningLessonDetailReq struct {
	g.Meta `path:"/admin/learning-lesson/detail" method:"get" tags:"LearningLesson" summary:"学习课程详情"`
	adminin.LearningLessonDetailInp
}

type LearningLessonDetailRes struct {
	adminin.LearningLessonListItem
}

type LearningLessonSaveReq struct {
	g.Meta `path:"/admin/learning-lesson/save" method:"post" tags:"LearningLesson" summary:"学习课程保存"`
	adminin.LearningLessonSaveInp
}

type LearningLessonSaveRes struct {
	Id uint64 `json:"id" dc:"课程ID"`
}

type LearningLessonDeleteReq struct {
	g.Meta `path:"/admin/learning-lesson/delete" method:"post" tags:"LearningLesson" summary:"学习课程删除"`
	adminin.LearningLessonDeleteInp
}

type LearningLessonDeleteRes struct{}
