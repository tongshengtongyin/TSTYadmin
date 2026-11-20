package dashboard

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	api "xygo/api/admin"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/middleware"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

type sDashboard struct{}

func init() {
	service.RegisterDashboard(New())
}

func New() *sDashboard {
	return &sDashboard{}
}

func (s *sDashboard) GetIndex(ctx context.Context) (*api.DashboardIndexRes, error) {
	user := contexts.GetUser(ctx)
	if user == nil {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "未登录")
	}

	if consts.IsSuperRole(user.RoleKey) {
		return s.getSuperAdminDashboard(ctx)
	}

	var dept *entity.AdminDept
	if err := dao.AdminDept.Ctx(ctx).Where("id", user.DeptId).Scan(&dept); err != nil {
		return nil, err
	}
	if dept == nil {
		return s.getSuperAdminDashboard(ctx)
	}

	switch dept.DeptType {
	case 1, 2, 3, 4:
		return s.getRegionDashboard(ctx, dept)
	case 5:
		return s.getCommunityDashboard(ctx, dept)
	case 6:
		return s.getSchoolDashboard(ctx, dept)
	case 7:
		return s.getGradeDashboard(ctx, dept)
	case 8:
		return s.getClassDashboard(ctx, dept)
	default:
		return s.getSuperAdminDashboard(ctx)
	}
}

func (s *sDashboard) getSuperAdminDashboard(ctx context.Context) (*api.DashboardIndexRes, error) {
	db := g.DB()

	schoolCount, _ := db.Model("xy_school_info").Where("status", 1).Count()
	childCount, _ := db.Model("xy_child").Where("status", 1).Count()
	teacherCount, _ := db.Model("xy_teacher").Where("status", 1).Count()
	classCount, _ := db.Model("xy_class_info").Where("status", 1).Count()
	parentCount, _ := db.Model("xy_parent").Where("status", 1).Count()
	pendingAuditCount, _ := db.Model("xy_parent").Where("audit_status", 0).Count()

	activeChildCount := s.calcActiveChildCount(ctx, nil)
	totalStars := s.calcTotalStars(ctx, nil)

	coverageRate := 0.0
	if childCount > 0 {
		coverageRate = float64(activeChildCount) / float64(childCount) * 100
	}

	return &api.DashboardIndexRes{
		RoleType: "super_admin",
		Stats: api.DashboardStats{
			SchoolCount:        schoolCount,
			ChildCount:         childCount,
			ActiveChildCount:   activeChildCount,
			TeacherCount:       teacherCount,
			ClassCount:         classCount,
			ParentCount:        parentCount,
			CoverageRate:       coverageRate,
			TotalStars:         totalStars,
			PendingAuditCount:  pendingAuditCount,
		},
		QuickEntries: []api.QuickEntryItem{
			{Name: "学校管理", Path: "/education/school", Icon: "school"},
			{Name: "班级管理", Path: "/education/class", Icon: "class"},
			{Name: "幼儿管理", Path: "/education/child", Icon: "child"},
			{Name: "教师管理", Path: "/education/teacher", Icon: "teacher"},
			{Name: "家长管理", Path: "/education/parent", Icon: "parent"},
			{Name: "学习内容", Path: "/education/unit", Icon: "book"},
			{Name: "数据大屏", Path: "/education/data-screen", Icon: "chart"},
			{Name: "体验模块", Path: "/education/experience", Icon: "star"},
		},
	}, nil
}

func (s *sDashboard) getRegionDashboard(ctx context.Context, dept *entity.AdminDept) (*api.DashboardIndexRes, error) {
	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	cond := s.buildDeptCond(visibleDeptIds, "school_dept_id")

	db := g.DB()

	schoolCount, _ := db.Model("xy_school_info").Where("status", 1).Where(s.buildDeptCond(visibleDeptIds, "dept_id")).Count()
	childCount, _ := db.Model("xy_child").Where("status", 1).Where(cond).Count()
	teacherCount, _ := db.Model("xy_teacher").Where("status", 1).Where(cond).Count()
	classCount, _ := db.Model("xy_class_info").Where("status", 1).Where(cond).Count()
	pendingAuditCount, _ := db.Model("xy_parent").Where("audit_status", 0).Count()

	activeChildCount := s.calcActiveChildCount(ctx, visibleDeptIds)
	totalStars := s.calcTotalStars(ctx, visibleDeptIds)

	coverageRate := 0.0
	if childCount > 0 {
		coverageRate = float64(activeChildCount) / float64(childCount) * 100
	}

	return &api.DashboardIndexRes{
		RoleType: "region_admin",
		Stats: api.DashboardStats{
			SchoolCount:        schoolCount,
			ChildCount:         childCount,
			ActiveChildCount:   activeChildCount,
			TeacherCount:       teacherCount,
			ClassCount:         classCount,
			CoverageRate:       coverageRate,
			TotalStars:         totalStars,
			PendingAuditCount:  pendingAuditCount,
		},
		QuickEntries: []api.QuickEntryItem{
			{Name: "学校管理", Path: "/education/school", Icon: "school"},
			{Name: "数据大屏", Path: "/education/data-screen", Icon: "chart"},
			{Name: "学习报告", Path: "/education/learning-report", Icon: "report"},
		},
	}, nil
}

func (s *sDashboard) getCommunityDashboard(ctx context.Context, dept *entity.AdminDept) (*api.DashboardIndexRes, error) {
	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	cond := s.buildDeptCond(visibleDeptIds, "school_dept_id")

	db := g.DB()

	schoolCount, _ := db.Model("xy_school_info").Where("status", 1).Where(s.buildDeptCond(visibleDeptIds, "dept_id")).Count()
	childCount, _ := db.Model("xy_child").Where("status", 1).Where(cond).Count()
	classCount, _ := db.Model("xy_class_info").Where("status", 1).Where(cond).Count()
	pendingAuditCount, _ := db.Model("xy_parent").Where("audit_status", 0).Count()

	activeChildCount := s.calcActiveChildCount(ctx, visibleDeptIds)
	totalStars := s.calcTotalStars(ctx, visibleDeptIds)

	coverageRate := 0.0
	if childCount > 0 {
		coverageRate = float64(activeChildCount) / float64(childCount) * 100
	}

	return &api.DashboardIndexRes{
		RoleType: "community_admin",
		Stats: api.DashboardStats{
			SchoolCount:        schoolCount,
			ChildCount:         childCount,
			ActiveChildCount:   activeChildCount,
			ClassCount:         classCount,
			CoverageRate:       coverageRate,
			TotalStars:         totalStars,
			PendingAuditCount:  pendingAuditCount,
		},
		QuickEntries: []api.QuickEntryItem{
			{Name: "学校管理", Path: "/education/school", Icon: "school"},
			{Name: "幼儿管理", Path: "/education/child", Icon: "child"},
			{Name: "学习报告", Path: "/education/learning-report", Icon: "report"},
		},
	}, nil
}

func (s *sDashboard) getSchoolDashboard(ctx context.Context, dept *entity.AdminDept) (*api.DashboardIndexRes, error) {
	db := g.DB()

	childCount, _ := db.Model("xy_child").Where("status", 1).Where("school_dept_id", dept.Id).Count()
	teacherCount, _ := db.Model("xy_teacher").Where("status", 1).Where("school_dept_id", dept.Id).Count()
	classCount, _ := db.Model("xy_class_info").Where("status", 1).Where("school_dept_id", dept.Id).Count()
	pendingAuditCount, _ := db.Model("xy_parent").Where("audit_status", 0).Count()

	activeChildCount := s.calcActiveChildCountForSchool(ctx, dept.Id)
	totalStars := s.calcTotalStarsForSchool(ctx, dept.Id)

	coverageRate := 0.0
	if childCount > 0 {
		coverageRate = float64(activeChildCount) / float64(childCount) * 100
	}

	return &api.DashboardIndexRes{
		RoleType: "school_admin",
		Stats: api.DashboardStats{
			ChildCount:         childCount,
			ActiveChildCount:   activeChildCount,
			TeacherCount:       teacherCount,
			ClassCount:         classCount,
			CoverageRate:       coverageRate,
			TotalStars:         totalStars,
			PendingAuditCount:  pendingAuditCount,
		},
		QuickEntries: []api.QuickEntryItem{
			{Name: "班级管理", Path: "/education/class", Icon: "class"},
			{Name: "幼儿管理", Path: "/education/child", Icon: "child"},
			{Name: "教师管理", Path: "/education/teacher", Icon: "teacher"},
			{Name: "家长管理", Path: "/education/parent", Icon: "parent"},
			{Name: "学习报告", Path: "/education/learning-report", Icon: "report"},
			{Name: "报表导出", Path: "/education/report-export", Icon: "download"},
		},
	}, nil
}

func (s *sDashboard) getGradeDashboard(ctx context.Context, dept *entity.AdminDept) (*api.DashboardIndexRes, error) {
	db := g.DB()

	var classDeptIds []uint64
	_ = dao.AdminDeptClosure.Ctx(ctx).Fields("descendant").Where("ancestor", dept.Id).Scan(&classDeptIds)

	childCount := 0
	classCount, _ := db.Model("xy_class_info").Where("status", 1).Where("grade_dept_id", dept.Id).Count()

	if len(classDeptIds) > 0 {
		childCount, _ = db.Model("xy_child").Where("status", 1).Where("class_dept_id", classDeptIds).Count()
	}

	return &api.DashboardIndexRes{
		RoleType: "grade_admin",
		Stats: api.DashboardStats{
			ChildCount:  childCount,
			ClassCount:  classCount,
		},
		QuickEntries: []api.QuickEntryItem{
			{Name: "班级管理", Path: "/education/class", Icon: "class"},
			{Name: "幼儿管理", Path: "/education/child", Icon: "child"},
			{Name: "学习报告", Path: "/education/learning-report", Icon: "report"},
		},
	}, nil
}

func (s *sDashboard) getClassDashboard(ctx context.Context, dept *entity.AdminDept) (*api.DashboardIndexRes, error) {
	db := g.DB()

	childCount, _ := db.Model("xy_child").Where("status", 1).Where("class_dept_id", dept.Id).Count()

	activeChildCount := 0
	totalStars := 0

	statsRecords, _ := db.Model("xy_child_learning_stats").
		LeftJoin("xy_child", "xy_child.id = xy_child_learning_stats.child_id").
		Where("xy_child.status", 1).
		Where("xy_child.class_dept_id", dept.Id).
		Fields("xy_child_learning_stats.total_stars, xy_child_learning_stats.last_learning_date").
		All()

	if len(statsRecords) > 0 {
		threshold := gtime.Now().AddDate(0, 0, -30).Time
		for _, record := range statsRecords {
			totalStars += record["total_stars"].Int()
			lastDate := record["last_learning_date"].Time()
			if !lastDate.IsZero() && lastDate.After(threshold) {
				activeChildCount++
			}
		}
	}

	return &api.DashboardIndexRes{
		RoleType: "class_admin",
		Stats: api.DashboardStats{
			ChildCount:       childCount,
			ActiveChildCount: activeChildCount,
			TotalStars:       totalStars,
		},
		QuickEntries: []api.QuickEntryItem{
			{Name: "幼儿管理", Path: "/education/child", Icon: "child"},
			{Name: "学习报告", Path: "/education/learning-report", Icon: "report"},
		},
	}, nil
}

func (s *sDashboard) calcActiveChildCount(ctx context.Context, visibleDeptIds []uint64) int {
	db := g.DB()
	query := db.Model("xy_child_learning_stats").
		LeftJoin("xy_child", "xy_child.id = xy_child_learning_stats.child_id").
		Where("xy_child.status", 1).
		Fields("xy_child_learning_stats.last_learning_date")

	if visibleDeptIds != nil {
		query = query.Where("xy_child.school_dept_id", visibleDeptIds)
	}

	records, _ := query.All()
	if len(records) == 0 {
		return 0
	}

	threshold := gtime.Now().AddDate(0, 0, -30).Time
	count := 0
	for _, record := range records {
		lastDate := record["last_learning_date"].Time()
		if !lastDate.IsZero() && lastDate.After(threshold) {
			count++
		}
	}
	return count
}

func (s *sDashboard) calcTotalStars(ctx context.Context, visibleDeptIds []uint64) int {
	db := g.DB()
	query := db.Model("xy_child_learning_stats").
		LeftJoin("xy_child", "xy_child.id = xy_child_learning_stats.child_id").
		Where("xy_child.status", 1).
		Fields("xy_child_learning_stats.total_stars")

	if visibleDeptIds != nil {
		query = query.Where("xy_child.school_dept_id", visibleDeptIds)
	}

	records, _ := query.All()
	if len(records) == 0 {
		return 0
	}

	total := 0
	for _, record := range records {
		total += record["total_stars"].Int()
	}
	return total
}

func (s *sDashboard) calcActiveChildCountForSchool(ctx context.Context, schoolDeptId uint64) int {
	db := g.DB()
	records, _ := db.Model("xy_child_learning_stats").
		LeftJoin("xy_child", "xy_child.id = xy_child_learning_stats.child_id").
		Where("xy_child.status", 1).
		Where("xy_child.school_dept_id", schoolDeptId).
		Fields("xy_child_learning_stats.last_learning_date").
		All()

	if len(records) == 0 {
		return 0
	}

	threshold := gtime.Now().AddDate(0, 0, -30).Time
	count := 0
	for _, record := range records {
		lastDate := record["last_learning_date"].Time()
		if !lastDate.IsZero() && lastDate.After(threshold) {
			count++
		}
	}
	return count
}

func (s *sDashboard) calcTotalStarsForSchool(ctx context.Context, schoolDeptId uint64) int {
	db := g.DB()
	records, _ := db.Model("xy_child_learning_stats").
		LeftJoin("xy_child", "xy_child.id = xy_child_learning_stats.child_id").
		Where("xy_child.status", 1).
		Where("xy_child.school_dept_id", schoolDeptId).
		Fields("xy_child_learning_stats.total_stars").
		All()

	if len(records) == 0 {
		return 0
	}

	total := 0
	for _, record := range records {
		total += record["total_stars"].Int()
	}
	return total
}

func (s *sDashboard) buildDeptCond(visibleDeptIds []uint64, column string) string {
	if visibleDeptIds == nil {
		return "1=1"
	}
	if len(visibleDeptIds) == 0 {
		return "1=0"
	}
	ids := ""
	for i, id := range visibleDeptIds {
		if i > 0 {
			ids += ","
		}
		ids += g.NewVar(id).String()
	}
	return column + " IN (" + ids + ")"
}
