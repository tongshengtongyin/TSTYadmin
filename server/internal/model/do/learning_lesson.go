// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import "github.com/gogf/gf/v2/frame/g"

// LearningLesson is the golang structure of table xy_learning_lesson for DAO operations.
type LearningLesson struct {
	g.Meta          `orm:"table:xy_learning_lesson, do:true"`
	Id              any
	LevelId         any
	ContentType     any
	ContentValue    any
	Pinyin          any
	Tone            any
	AudioUrl        any
	ImageUrl        any
	VideoUrl        any
	ExampleWord     any
	ExampleSentence any
	Tips            any
	Status          any
	CreateBy        any
	CreateTime      any
	UpdateTime      any
}
