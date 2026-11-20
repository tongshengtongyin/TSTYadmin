// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// LearningLesson is the golang structure for table xy_learning_lesson.
type LearningLesson struct {
	Id              uint64 `json:"id"              orm:"id"                description:"主键ID"`
	LevelId         uint64 `json:"levelId"         orm:"level_id"          description:"所属关卡ID"`
	ContentType     string `json:"contentType"     orm:"content_type"      description:"内容类型"`
	ContentValue    string `json:"contentValue"    orm:"content_value"     description:"内容值"`
	Pinyin          string `json:"pinyin"          orm:"pinyin"            description:"拼音"`
	Tone            int    `json:"tone"            orm:"tone"              description:"声调"`
	AudioUrl        string `json:"audioUrl"        orm:"audio_url"         description:"音频地址"`
	ImageUrl        string `json:"imageUrl"        orm:"image_url"         description:"图片地址"`
	VideoUrl        string `json:"videoUrl"        orm:"video_url"         description:"视频地址"`
	ExampleWord     string `json:"exampleWord"     orm:"example_word"      description:"示例词语"`
	ExampleSentence string `json:"exampleSentence" orm:"example_sentence"  description:"示例句子"`
	Tips            string `json:"tips"            orm:"tips"              description:"学习提示"`
	Status          int    `json:"status"          orm:"status"            description:"状态:0禁用,1启用"`
	CreateBy        uint64 `json:"createBy"        orm:"create_by"         description:"创建人"`
	CreateTime      uint   `json:"createTime"      orm:"create_time"       description:"创建时间"`
	UpdateTime      uint   `json:"updateTime"      orm:"update_time"       description:"更新时间"`
}
