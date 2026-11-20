package app

import "github.com/gogf/gf/v2/frame/g"

type ExperienceVerifyReq struct {
	g.Meta `path:"/app/experience/verify" method:"post" tags:"AppExperience" summary:"Verify user token for experience module"`
}

type ExperienceVerifyRes struct {
	UserType  string `json:"userType"`
	UserId    uint64 `json:"userId"`
	FullName  string `json:"fullName"`
	Phone     string `json:"phone"`
	ChildId   uint64 `json:"childId"`
	ChildName string `json:"childName"`
}
