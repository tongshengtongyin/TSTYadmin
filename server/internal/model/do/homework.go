package do

import "github.com/gogf/gf/v2/frame/g"

type Homework struct {
	g.Meta      `orm:"table:xy_homework, do:true"`
	Id          any
	Title       any
	ClassDeptId any
	Content     any
	Deadline    any
	Status      any
	CreateBy    any
	CreateTime  any
	UpdateTime  any
}
