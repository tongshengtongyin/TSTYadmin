package dao

import "xygo/internal/dao/internal"

type homeworkDao struct {
	*internal.HomeworkDao
}

var (
	Homework = homeworkDao{internal.NewHomeworkDao()}
)
