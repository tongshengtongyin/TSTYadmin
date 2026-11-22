package entity

type Homework struct {
	Id          uint64 `json:"id"          orm:"id"           description:"主键ID"`
	Title       string `json:"title"       orm:"title"        description:"作业标题"`
	ClassDeptId uint64 `json:"classDeptId" orm:"class_dept_id" description:"班级部门ID"`
	Content     string `json:"content"     orm:"content"      description:"作业内容"`
	Deadline    string `json:"deadline"    orm:"deadline"     description:"截止时间"`
	Status      int    `json:"status"      orm:"status"       description:"状态:0草稿,1已发布"`
	CreateBy    uint64 `json:"createBy"    orm:"create_by"    description:"创建人"`
	CreateTime  uint   `json:"createTime"  orm:"create_time"  description:"创建时间"`
	UpdateTime  uint   `json:"updateTime"  orm:"update_time"  description:"更新时间"`
}
