package educationstats

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/service"
)

type sEducationStats struct{}

func init() {
	service.RegisterEducationStats(NewEducationStats())
}

func NewEducationStats() *sEducationStats {
	return &sEducationStats{}
}

func (s *sEducationStats) GetStats(ctx context.Context) (stats interface{}, err error) {
	db := g.DB()

	schoolCount, _ := db.Model("xy_school_info").Where("status", 1).Count()
	teacherCount, _ := db.Model("xy_teacher").Where("status", 1).Count()
	childCount, _ := db.Model("xy_child").Where("status", 1).Count()
	parentCount, _ := db.Model("xy_parent").Where("status", 1).Count()
	classCount, _ := db.Model("xy_class_info").Where("status", 1).Count()
	unitCount, _ := db.Model("xy_learning_unit").Where("status", 1).Count()
	levelCount, _ := db.Model("xy_learning_level").Where("status", 1).Count()
	lessonCount, _ := db.Model("xy_learning_lesson").Where("status", 1).Count()
	activeChildCount, _ := db.Model("xy_child_learning_stats").Where("last_learn_time > 0").Count()

	return g.Map{
		"schoolCount":      schoolCount,
		"teacherCount":     teacherCount,
		"childCount":       childCount,
		"parentCount":      parentCount,
		"classCount":       classCount,
		"unitCount":        unitCount,
		"levelCount":       levelCount,
		"lessonCount":      lessonCount,
		"activeChildCount": activeChildCount,
	}, nil
}
