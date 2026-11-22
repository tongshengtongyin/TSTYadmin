package adminin

type HomeworkListInp struct {
	Title      string `p:"title"      json:"title"      dc:"作业标题搜索"`
	ClassDeptId uint64 `p:"classId"    json:"classId"    dc:"班级部门ID筛选"`
	Status     int    `p:"status"     d:"-1" json:"status" dc:"状态:1已发布,0草稿,-1全部"`
	Page       int    `p:"page"       d:"1" json:"page" dc:"页码"`
	PageSize   int    `p:"pageSize"   d:"20" json:"pageSize" dc:"每页数量"`
}

type HomeworkListItem struct {
	Id          uint64 `json:"id"          dc:"主键ID"`
	Title       string `json:"title"       dc:"作业标题"`
	ClassDeptId uint64 `json:"classId"     dc:"班级部门ID"`
	ClassName   string `json:"className"   dc:"班级名称"`
	Content     string `json:"content"     dc:"作业内容"`
	Deadline    string `json:"deadline"    dc:"截止时间"`
	Status      int    `json:"status"      dc:"状态:0草稿,1已发布"`
	CreateTime  int    `json:"createTime"  dc:"创建时间"`
	UpdateTime  int    `json:"updateTime"  dc:"更新时间"`
}

type HomeworkListModel struct {
	List  []*HomeworkListItem `json:"list"  dc:"数据列表"`
	Total int                  `json:"total" dc:"总数"`
}

type HomeworkSaveInp struct {
	Id          uint64 `p:"id"          json:"id"          dc:"作业ID（为空表示新增）"`
	Title       string `p:"title"       v:"required#作业标题不能为空" json:"title" dc:"作业标题"`
	ClassDeptId uint64 `p:"classId"     v:"required#班级不能为空" json:"classId" dc:"班级部门ID"`
	Content     string `p:"content"     json:"content" dc:"作业内容"`
	Deadline    string `p:"deadline"    v:"required#截止时间不能为空" json:"deadline" dc:"截止时间"`
	Status      int    `p:"status"      d:"0" json:"status" dc:"状态:0草稿,1已发布"`
}

type HomeworkDeleteInp struct {
	Id uint64 `p:"id" v:"required#作业ID不能为空" json:"id" dc:"作业ID"`
}

type HomeworkPublishInp struct {
	Id uint64 `p:"id" v:"required#作业ID不能为空" json:"id" dc:"作业ID"`
}

type HomeworkWithdrawInp struct {
	Id uint64 `p:"id" v:"required#作业ID不能为空" json:"id" dc:"作业ID"`
}
