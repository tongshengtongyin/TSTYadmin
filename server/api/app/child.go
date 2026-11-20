package app

import "github.com/gogf/gf/v2/frame/g"

// ===================== 获取幼儿个人信息 =====================

type ChildProfileReq struct {
	g.Meta `path:"/api/v1/child/profile" method:"get" tags:"AppChild" summary:"Get child profile"`
}

type ChildProfileRes struct {
	ChildId   uint64      `json:"childId"`
	Username  string      `json:"username"`
	Nickname  string      `json:"nickname"`
	FullName  string      `json:"fullName"`
	Gender    int         `json:"gender"`
	BirthDate string      `json:"birthDate"`
	AgeYears  int         `json:"ageYears"`
	ClassInfo *ClassInfo  `json:"classInfo"`
	Stats     *ChildStats `json:"stats"`
}

type ClassInfo struct {
	ClassId     uint64 `json:"classId"`
	ClassName   string `json:"className"`
	Grade       string `json:"grade"`
	SchoolId    uint64 `json:"schoolId"`
	SchoolName  string `json:"schoolName"`
	TeacherId   uint64 `json:"teacherId"`
	TeacherName string `json:"teacherName"`
}

type ChildStats struct {
	TotalStars           int     `json:"totalStars"`
	CompletedLevels      int     `json:"completedLevels"`
	TotalLearningMinutes int     `json:"totalLearningMinutes"`
	ConsecutiveDays      int     `json:"consecutiveDays"`
	AvgScore             float64 `json:"avgScore"`
}

// ===================== 更新幼儿昵称 =====================

type UpdateChildProfileReq struct {
	g.Meta   `path:"/api/v1/child/profile" method:"put" tags:"AppChild" summary:"Update child profile"`
	Nickname string `json:"nickname"`
}

type UpdateChildProfileRes struct {
	Nickname  string `json:"nickname"`
	UpdatedAt int64  `json:"updatedAt"`
}

// ===================== 班级排名 =====================

type ClassRankingReq struct {
	g.Meta `path:"/api/v1/child/class-ranking" method:"get" tags:"AppChild" summary:"Get class ranking"`
}

type ClassRankingRes struct {
	TopList []RankingItem `json:"topList"`
}

type RankingItem struct {
	FullName   string `json:"fullName"`
	Nickname   string `json:"nickname"`
	TotalStars int    `json:"totalStars"`
}
