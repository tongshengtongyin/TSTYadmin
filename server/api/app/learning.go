package app

import "github.com/gogf/gf/v2/frame/g"

// ===================== 获取关卡学习内容 =====================

type LevelContentReq struct {
	g.Meta  `path:"/api/v1/learning/levels/{levelId}/content" method:"get" tags:"AppLearning" summary:"Get level content"`
	LevelId uint64 `json:"levelId" v:"required#关卡ID不能为空"`
}

type LevelContentRes struct {
	LevelId          uint64 `json:"levelId"`
	LevelName        string `json:"levelName"`
	UnitId           uint64 `json:"unitId"`
	UnitName         string `json:"unitName"`
	MinScoreToPass   int    `json:"minScoreToPass"`
	TimeLimitSeconds int    `json:"timeLimitSeconds"`
	ContentType      string `json:"contentType"`
	ContentValue     string `json:"contentValue"`
	PinyinText       string `json:"pinyinText"`
	ExampleWord      string `json:"exampleWord"`
	ExampleSentence  string `json:"exampleSentence"`
	Tips             string `json:"tips"`
}

// ===================== 获取单元学习进度 =====================

type UnitProgressReq struct {
	g.Meta `path:"/api/v1/learning/units/{unitId}/progress" method:"get" tags:"AppLearning" summary:"Get unit progress"`
	UnitId uint64 `json:"unitId" v:"required#单元ID不能为空"`
}

type UnitProgressRes struct {
	UnitId          uint64              `json:"unitId"`
	UnitName        string              `json:"unitName"`
	UnitType        string              `json:"unitType"`
	TotalLevels     int                 `json:"totalLevels"`
	CompletedLevels int                 `json:"completedLevels"`
	CompletionRate  float64             `json:"completionRate"`
	AvgScore        float64             `json:"avgScore"`
	TotalStars      int                 `json:"totalStars"`
	Levels          []LevelProgressItem `json:"levels"`
}

// ===================== 提交测评结果 =====================

type SubmitEvaluationReq struct {
	g.Meta         `path:"/api/v1/learning/levels/{levelId}/submit-evaluation" method:"post" tags:"AppLearning" summary:"Submit evaluation"`
	LevelId        uint64 `json:"levelId" v:"required#关卡ID不能为空"`
	LessonId       uint64 `json:"lessonId"`
	Score          int    `json:"score" v:"required#分数不能为空"`
	Duration       int    `json:"duration"`
	DeviceId       string `json:"deviceId"`
	AccuracyScore  int    `json:"accuracyScore"`
	FluencyScore   int    `json:"fluencyScore"`
	ToneScore      int    `json:"toneScore"`
	PhoneScore     int    `json:"phoneScore"`
	IntegrityScore int    `json:"integrityScore"`
	IsRejected     bool   `json:"isRejected"`
	ExceptInfo     int    `json:"exceptInfo"`
}

type SubmitEvaluationRes struct {
	ProgressId        uint64 `json:"progressId"`
	LevelId           uint64 `json:"levelId"`
	Score             int    `json:"score"`
	Stars             int    `json:"stars"`
	IsPassed          bool   `json:"isPassed"`
	Attempts          int    `json:"attempts"`
	CompletedAt       int64  `json:"completedAt"`
	NextLevelUnlocked bool   `json:"nextLevelUnlocked"`
	NextLevelId       uint64 `json:"nextLevelId"`
}

// ===================== 记录学习时长 =====================

type RecordDurationReq struct {
	g.Meta       `path:"/api/v1/learning/duration" method:"post" tags:"AppLearning" summary:"Record learning duration"`
	Duration     int    `json:"duration" v:"required#时长不能为空"`
	ActivityType string `json:"activityType" v:"required#活动类型不能为空"`
}

type RecordDurationRes struct {
	Recorded   bool `json:"recorded"`
	TodayTotal int  `json:"todayTotal"`
}

// ===================== ISE鉴权 =====================

type IseAuthReq struct {
	g.Meta `path:"/api/v1/learning/ise/auth" method:"get" tags:"AppLearning" summary:"Get ISE auth"`
}

type IseAuthRes struct {
	Authorization string `json:"authorization"`
	Date          string `json:"date"`
	Host          string `json:"host"`
	AppId         string `json:"appId"`
}

// ===================== TTS鉴权 =====================

type TtsAuthReq struct {
	g.Meta `path:"/api/v1/learning/tts/auth" method:"get" tags:"AppLearning" summary:"Get TTS auth"`
}

type TtsAuthRes struct {
	Authorization string `json:"authorization"`
	Date          string `json:"date"`
	Host          string `json:"host"`
	AppId         string `json:"appId"`
	ServiceType   string `json:"serviceType"`
}
