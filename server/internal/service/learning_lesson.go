package service

import (
	"context"
	"xygo/internal/model/input/adminin"
)

type (
	ILearningLesson interface {
		List(ctx context.Context, in *adminin.LearningLessonListInp) (*adminin.LearningLessonListModel, error)
		Detail(ctx context.Context, id uint64) (*adminin.LearningLessonListItem, error)
		Save(ctx context.Context, in *adminin.LearningLessonSaveInp) (uint64, error)
		Delete(ctx context.Context, id uint64) error
	}
)

var (
	localLearningLesson ILearningLesson
)

func LearningLesson() ILearningLesson {
	if localLearningLesson == nil {
		panic("implement not found for interface ILearningLesson, forgot register?")
	}
	return localLearningLesson
}

func RegisterLearningLesson(i ILearningLesson) {
	localLearningLesson = i
}
