package adminin

type LearningLessonListInp struct {
	LevelId     uint64 `p:"levelId"     json:"levelId"     dc:"关卡ID筛选"`
	ContentType string `p:"contentType" json:"contentType" dc:"内容类型筛选"`
	Status      int    `p:"status"      d:"-1" json:"status" dc:"状态:1启用,0禁用,-1全部"`
	Page        int    `p:"page"        d:"1" json:"page" dc:"页码"`
	PageSize    int    `p:"pageSize"    d:"20" json:"pageSize" dc:"每页数量"`
}

type LearningLessonListItem struct {
	Id              uint64 `json:"id"              dc:"主键ID"`
	LevelId         uint64 `json:"levelId"         dc:"所属关卡ID"`
	LevelName       string `json:"levelName"       dc:"所属关卡名称"`
	ContentType     string `json:"contentType"     dc:"内容类型"`
	ContentValue    string `json:"contentValue"    dc:"内容值"`
	Pinyin          string `json:"pinyin"          dc:"拼音"`
	Tone            int    `json:"tone"            dc:"声调"`
	AudioUrl        string `json:"audioUrl"        dc:"音频地址"`
	ImageUrl        string `json:"imageUrl"        dc:"图片地址"`
	VideoUrl        string `json:"videoUrl"        dc:"视频地址"`
	ExampleWord     string `json:"exampleWord"     dc:"示例词语"`
	ExampleSentence string `json:"exampleSentence" dc:"示例句子"`
	Tips            string `json:"tips"            dc:"学习提示"`
	Status          int    `json:"status"          dc:"状态"`
	CreateTime      int    `json:"createTime"      dc:"创建时间"`
	UpdateTime      int    `json:"updateTime"      dc:"更新时间"`
}

type LearningLessonListModel struct {
	List  []*LearningLessonListItem `json:"list"  dc:"数据列表"`
	Total int                       `json:"total" dc:"总数"`
}

type LearningLessonDetailInp struct {
	Id uint64 `p:"id" v:"required#课程ID不能为空" json:"id" dc:"课程ID"`
}

type LearningLessonSaveInp struct {
	Id              uint64 `p:"id"              json:"id"              dc:"课程ID（为空表示新增）"`
	LevelId         uint64 `p:"levelId"         v:"required#关卡ID不能为空" json:"levelId" dc:"所属关卡ID"`
	ContentType     string `p:"contentType"     d:"pinyin" json:"contentType" dc:"内容类型"`
	ContentValue    string `p:"contentValue"    v:"required#内容值不能为空" json:"contentValue" dc:"内容值"`
	Pinyin          string `p:"pinyin"          json:"pinyin"          dc:"拼音"`
	Tone            int    `p:"tone"            d:"0" json:"tone" dc:"声调:0轻声,1一声,2二声,3三声,4四声"`
	AudioUrl        string `p:"audioUrl"        json:"audioUrl"        dc:"音频地址"`
	ImageUrl        string `p:"imageUrl"        json:"imageUrl"        dc:"图片地址"`
	VideoUrl        string `p:"videoUrl"        json:"videoUrl"        dc:"视频地址"`
	ExampleWord     string `p:"exampleWord"     json:"exampleWord"     dc:"示例词语"`
	ExampleSentence string `p:"exampleSentence" json:"exampleSentence" dc:"示例句子"`
	Tips            string `p:"tips"            json:"tips"            dc:"学习提示"`
	Status          int    `p:"status"          d:"1" json:"status" dc:"状态:0禁用,1启用"`
}

type LearningLessonDeleteInp struct {
	Id uint64 `p:"id" v:"required#课程ID不能为空" json:"id" dc:"课程ID"`
}
