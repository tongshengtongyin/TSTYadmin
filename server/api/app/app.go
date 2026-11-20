package app

import "github.com/gogf/gf/v2/frame/g"

// ===================== 发送验证码 =====================

type SendCodeReq struct {
	g.Meta `path:"/app/auth/send-code" method:"post" tags:"AppAuth" summary:"Send verification code"`
	Phone  string `json:"phone" v:"required#手机号不能为空"`
}

type SendCodeRes struct {
	Success bool `json:"success"`
}

// ===================== 验证码登录 =====================

type LoginByCodeReq struct {
	g.Meta `path:"/app/auth/login" method:"post" tags:"AppAuth" summary:"Login by code"`
	Phone  string `json:"phone" v:"required#手机号不能为空"`
	Code   string `json:"code" v:"required#验证码不能为空"`
}

type LoginRes struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int64  `json:"expiresIn"`
	UserType     string `json:"userType"`
	UserId       uint64 `json:"userId"`
}

// ===================== 密码登录 =====================

type LoginByPasswordReq struct {
	g.Meta   `path:"/app/auth/login-password" method:"post" tags:"AppAuth" summary:"Login by password"`
	Phone    string `json:"phone" v:"required#手机号不能为空"`
	Password string `json:"password" v:"required#密码不能为空"`
}

// ===================== 刷新令牌 =====================

type RefreshReq struct {
	g.Meta       `path:"/app/auth/refresh" method:"post" tags:"AppAuth" summary:"Refresh token"`
	RefreshToken string `json:"refreshToken" v:"required#刷新令牌不能为空"`
}

type RefreshRes struct {
	AccessToken string `json:"accessToken"`
	ExpiresIn   int64  `json:"expiresIn"`
}

// ===================== 获取学习单元列表 =====================

type LearningUnitsReq struct {
	g.Meta `path:"/app/learning/units" method:"get" tags:"AppLearning" summary:"Get learning units"`
}

type LearningUnitsRes struct {
	List []LearningUnitItem `json:"list"`
}

type LearningUnitItem struct {
	Id             uint64 `json:"id"`
	Name           string `json:"name"`
	SequenceNumber int    `json:"sequenceNumber"`
	DifficultyLevel int   `json:"difficultyLevel"`
	Status         int    `json:"status"`
}

// ===================== 获取学习关卡列表 =====================

type LearningLevelsReq struct {
	g.Meta   `path:"/app/learning/levels" method:"get" tags:"AppLearning" summary:"Get learning levels"`
	UnitId   uint64 `json:"unitId"`
}

type LearningLevelsRes struct {
	List []LearningLevelItem `json:"list"`
}

type LearningLevel0Item struct {
	Id              uint64 `json:"id"`
	UnitId          uint64 `json:"unitId"`
	Name            string `json:"name"`
	SequenceNumber  int    `json:"sequenceNumber"`
	MinScoreToPass  int    `json:"minScoreToPass"`
	Status          int    `json:"status"`
}

type LearningLevelItem struct {
	Id              uint64 `json:"id"`
	UnitId          uint64 `json:"unitId"`
	Name            string `json:"name"`
	SequenceNumber  int    `json:"sequenceNumber"`
	MinScoreToPass  int    `json:"minScoreToPass"`
	Status          int    `json:"status"`
}

// ===================== 获取学习课次列表 =====================

type LearningLessonsReq struct {
	g.Meta   `path:"/app/learning/lessons" method:"get" tags:"AppLearning" summary:"Get learning lessons"`
	LevelId  uint64 `json:"levelId"`
}

type LearningLessonsRes struct {
	List []LearningLessonItem `json:"list"`
}

type LearningLessonItem struct {
	Id          uint64 `json:"id"`
	LevelId     uint64 `json:"levelId"`
	Name        string `json:"name"`
	Tone        int    `json:"tone"`
	Status      int    `json:"status"`
	AudioUrl    string `json:"audioUrl"`
}

// ===================== 提交学习结果 =====================

type SubmitLearningReq struct {
	g.Meta         `path:"/app/learning/submit" method:"post" tags:"AppLearning" summary:"Submit learning result"`
	LessonId       uint64 `json:"lessonId"`
	Score          int    `json:"score"`
	AccuracyScore  int    `json:"accuracyScore"`
	FluencyScore   int    `json:"fluencyScore"`
	ToneScore      int    `json:"toneScore"`
	PhoneScore     int    `json:"phoneScore"`
	IntegrityScore int    `json:"integrityScore"`
	Stars          int    `json:"stars"`
	IsPassed       int    `json:"isPassed"`
	DurationSeconds int   `json:"durationSeconds"`
	Nonce          string `json:"nonce"`
}

type SubmitLearningRes struct {
	Success bool `json:"success"`
}

// ===================== 获取学习报告 =====================

type LearningReportReq struct {
	g.Meta   `path:"/app/learning/report" method:"get" tags:"AppLearning" summary:"Get learning report"`
	ChildId  uint64 `json:"childId"`
}

type LearningReportRes struct {
	TotalLessons      int `json:"totalLessons"`
	TotalStars        int `json:"totalStars"`
	AvgScore          int `json:"avgScore"`
	TotalMinutes      int `json:"totalMinutes"`
	ConsecutiveDays   int `json:"consecutiveDays"`
	TotalLevelsCompleted int `json:"totalLevelsCompleted"`
	TotalUnitsCompleted  int `json:"totalUnitsCompleted"`
}

// ===================== 获取学习进度 =====================

type LearningProgressReq struct {
	g.Meta   `path:"/app/learning/progress" method:"get" tags:"AppLearning" summary:"Get learning progress"`
	ChildId  uint64 `json:"childId"`
}

type LearningProgressRes struct {
	Levels []LevelProgressItem `json:"levels"`
}

type LevelProgressItem struct {
	LevelId    uint64 `json:"levelId"`
	Status     string `json:"status"`
	BestScore  int    `json:"bestScore"`
	BestStars  int    `json:"bestStars"`
}

// ===================== 家长关联幼儿 =====================

type BindChildReq struct {
	g.Meta       `path:"/app/parent/bind-child" method:"post" tags:"AppParent" summary:"Bind child"`
	ChildId      uint64 `json:"childId" v:"required#幼儿ID不能为空"`
	Relationship string `json:"relationship" v:"required#关系不能为空"`
}

type BindChildRes struct {
	Success bool `json:"success"`
}

// ===================== 获取家长信息 =====================

type ParentInfoReq struct {
	g.Meta `path:"/app/parent/info" method:"get" tags:"AppParent" summary:"Get parent info"`
}

type ParentInfoRes struct {
	Id           uint64         `json:"id"`
	FullName     string         `json:"fullName"`
	Phone        string         `json:"phone"`
	Children     []ChildBrief   `json:"children"`
}

type ChildBrief struct {
	ChildId     uint64 `json:"childId"`
	ChildName   string `json:"childName"`
	AuditStatus int    `json:"auditStatus"`
}

// ===================== 获取幼儿档案 =====================

type ChildProfileReq struct {
	g.Meta   `path:"/app/child/profile" method:"get" tags:"AppChild" summary:"Get child profile"`
	ChildId  uint64 `json:"childId"`
}

type ChildProfileRes struct {
	Id          uint64 `json:"id"`
	FullName    string `json:"fullName"`
	Nickname    string `json:"nickname"`
	Gender      int    `json:"gender"`
	AvatarUrl   string `json:"avatarUrl"`
	SchoolName  string `json:"schoolName"`
	ClassName   string `json:"className"`
}

// ===================== 体验模块场景列表 =====================

type ExperienceScenesReq struct {
	g.Meta `path:"/app/experience/scenes" method:"get" tags:"AppExperience" summary:"Get experience scenes"`
}

type ExperienceScenesRes struct {
	List []ExperienceSceneItem `json:"list"`
}

type ExperienceSceneItem struct {
	Id        uint64 `json:"id"`
	SceneName string `json:"sceneName"`
	SceneType string `json:"sceneType"`
	Config    string `json:"config"`
}
