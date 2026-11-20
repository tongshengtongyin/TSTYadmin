// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type LearningLessonDao struct {
	table    string
	group    string
	columns  LearningLessonColumns
	handlers []gdb.ModelHandler
}

type LearningLessonColumns struct {
	Id              string
	LevelId         string
	ContentType     string
	ContentValue    string
	Pinyin          string
	Tone            string
	AudioUrl        string
	ImageUrl        string
	VideoUrl        string
	ExampleWord     string
	ExampleSentence string
	Tips            string
	Status          string
	CreateBy        string
	CreateTime      string
	UpdateTime      string
}

var learningLessonColumns = LearningLessonColumns{
	Id:              "id",
	LevelId:         "level_id",
	ContentType:     "content_type",
	ContentValue:    "content_value",
	Pinyin:          "pinyin",
	Tone:            "tone",
	AudioUrl:        "audio_url",
	ImageUrl:        "image_url",
	VideoUrl:        "video_url",
	ExampleWord:     "example_word",
	ExampleSentence: "example_sentence",
	Tips:            "tips",
	Status:          "status",
	CreateBy:        "create_by",
	CreateTime:      "create_time",
	UpdateTime:      "update_time",
}

func NewLearningLessonDao(handlers ...gdb.ModelHandler) *LearningLessonDao {
	return &LearningLessonDao{
		group:    "default",
		table:    "xy_learning_lesson",
		columns:  learningLessonColumns,
		handlers: handlers,
	}
}

func (dao *LearningLessonDao) DB() gdb.DB { return g.DB(dao.group) }
func (dao *LearningLessonDao) Table() string { return dao.table }
func (dao *LearningLessonDao) Columns() LearningLessonColumns { return dao.columns }
func (dao *LearningLessonDao) Group() string { return dao.group }

func (dao *LearningLessonDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

func (dao *LearningLessonDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
