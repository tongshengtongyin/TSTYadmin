package adminin

type ClassListInp struct {
	SchoolDeptId uint64 `p:"schoolDeptId" json:"schoolDeptId" dc:"学校部门ID筛选"`
	GradeDeptId  uint64 `p:"gradeDeptId"  json:"gradeDeptId"  dc:"年级部门ID筛选"`
	TeacherId    uint64 `p:"teacherId"    json:"teacherId"    dc:"教师ID筛选"`
	Status       int    `p:"status"       d:"-1" json:"status" dc:"状态:1启用,0禁用,-1全部"`
	Page         int    `p:"page"         d:"1" json:"page" dc:"页码"`
	PageSize     int    `p:"pageSize"     d:"20" json:"pageSize" dc:"每页数量"`
}

type ClassListItem struct {
	Id              uint64 `json:"id"              dc:"主键ID"`
	DeptId          uint64 `json:"deptId"          dc:"关联部门ID"`
	SchoolDeptId    uint64 `json:"schoolDeptId"    dc:"所属学校部门ID"`
	GradeDeptId     uint64 `json:"gradeDeptId"     dc:"所属年级部门ID"`
	TeacherId       uint64 `json:"teacherId"       dc:"班主任教师ID"`
	TeacherName     string `json:"teacherName"     dc:"班主任姓名"`
	MaxStudents     int    `json:"maxStudents"     dc:"最大学生数"`
	CurrentStudents int    `json:"currentStudents" dc:"当前学生数"`
	Description     string `json:"description"     dc:"班级描述"`
	Status          int    `json:"status"          dc:"状态"`
	DeptName        string `json:"deptName"        dc:"班级名称(来自部门表)"`
	CreateTime      int    `json:"createTime"      dc:"创建时间"`
	UpdateTime      int    `json:"updateTime"      dc:"更新时间"`
}

type ClassListModel struct {
	List  []*ClassListItem `json:"list"  dc:"数据列表"`
	Total int              `json:"total" dc:"总数"`
}

type ClassDetailInp struct {
	Id uint64 `p:"id" v:"required#班级ID不能为空" json:"id" dc:"班级ID"`
}

type ClassSaveInp struct {
	Id           uint64 `p:"id"           json:"id"           dc:"班级ID（为空表示新增）"`
	DeptId       uint64 `p:"deptId"       v:"required#部门ID不能为空" json:"deptId"       dc:"关联部门ID"`
	SchoolDeptId uint64 `p:"schoolDeptId" v:"required#学校部门ID不能为空" json:"schoolDeptId" dc:"所属学校部门ID"`
	GradeDeptId  uint64 `p:"gradeDeptId"  v:"required#年级部门ID不能为空" json:"gradeDeptId"  dc:"所属年级部门ID"`
	TeacherId    uint64 `p:"teacherId"    json:"teacherId"    dc:"班主任教师ID"`
	MaxStudents  int    `p:"maxStudents"  d:"30" json:"maxStudents" dc:"最大学生数"`
	Description  string `p:"description"  json:"description"  dc:"班级描述"`
	Status       int    `p:"status"       d:"1" json:"status" dc:"状态:0禁用,1启用"`
}

type ClassDeleteInp struct {
	Id uint64 `p:"id" v:"required#班级ID不能为空" json:"id" dc:"班级ID"`
}
