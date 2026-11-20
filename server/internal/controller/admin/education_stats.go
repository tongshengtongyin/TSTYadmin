package admin

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) EducationStats(ctx context.Context, req *api.EducationStatsReq) (res *api.EducationStatsRes, err error) {
	stats, err := service.EducationStats().GetStats(ctx)
	if err != nil {
		return nil, err
	}
	m := stats.(g.Map)
	res = &api.EducationStatsRes{
		SchoolCount:      g.NewVar(m["schoolCount"]).Int(),
		TeacherCount:     g.NewVar(m["teacherCount"]).Int(),
		ChildCount:       g.NewVar(m["childCount"]).Int(),
		ParentCount:      g.NewVar(m["parentCount"]).Int(),
		ClassCount:       g.NewVar(m["classCount"]).Int(),
		UnitCount:        g.NewVar(m["unitCount"]).Int(),
		LevelCount:       g.NewVar(m["levelCount"]).Int(),
		LessonCount:      g.NewVar(m["lessonCount"]).Int(),
		ActiveChildCount: g.NewVar(m["activeChildCount"]).Int(),
	}
	return res, nil
}
