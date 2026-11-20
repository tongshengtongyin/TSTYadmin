package reportexport

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	api "xygo/api/admin"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/middleware"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

type sReportExport struct{}

func init() {
	service.RegisterReportExport(New())
}

func New() *sReportExport {
	return &sReportExport{}
}

func (s *sReportExport) Export(ctx context.Context, req *api.ReportExportReq) (*api.ReportExportRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	switch req.ReportType {
	case "child":
		return s.exportChildReport(ctx, req.DeptId)
	case "class":
		return s.exportClassReport(ctx, req.DeptId)
	case "school":
		return s.exportSchoolReport(ctx, req.DeptId)
	default:
		return nil, gerror.NewCode(consts.CodeInvalidParam, "不支持的报表类型")
	}
}

func (s *sReportExport) exportChildReport(ctx context.Context, deptId uint64) (*api.ReportExportRes, error) {
	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	query := db.Model("xy_child").
		LeftJoin("xy_class_info", "xy_class_info.dept_id = xy_child.class_dept_id").
		LeftJoin("xy_child_learning_stats", "xy_child_learning_stats.child_id = xy_child.id").
		Where("xy_child.status", 1).
		Fields("xy_child.full_name, xy_child.child_no, xy_class_info.description as class_name, " +
			"xy_child_learning_stats.total_lessons, xy_child_learning_stats.total_stars, " +
			"xy_child_learning_stats.avg_score, xy_child_learning_stats.total_minutes, " +
			"xy_child_learning_stats.consecutive_days")

	if visibleDeptIds != nil {
		query = query.Where("xy_child.school_dept_id", visibleDeptIds)
	}
	if deptId > 0 {
		query = query.Where("xy_child.school_dept_id", deptId)
	}

	records, err := query.All()
	if err != nil {
		return nil, err
	}

	var sb strings.Builder
	sb.WriteString("姓名,幼儿编号,班级,总课次,总星星,平均分,总学习分钟,连续学习天数\n")
	for _, record := range records {
		sb.WriteString(fmt.Sprintf("%s,%s,%s,%d,%d,%.1f,%d,%d\n",
			record["full_name"].String(),
			record["child_no"].String(),
			record["class_name"].String(),
			record["total_lessons"].Int(),
			record["total_stars"].Int(),
			record["avg_score"].Float64(),
			record["total_minutes"].Int(),
			record["consecutive_days"].Int(),
		))
	}

	return &api.ReportExportRes{
		FileName: fmt.Sprintf("幼儿学习报表_%s.csv", g.NewVar(deptId).String()),
		Content:  sb.String(),
		Format:   "csv",
	}, nil
}

func (s *sReportExport) exportClassReport(ctx context.Context, deptId uint64) (*api.ReportExportRes, error) {
	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	query := db.Model("xy_class_info").
		LeftJoin("xy_admin_dept", "xy_admin_dept.id = xy_class_info.dept_id").
		LeftJoin("xy_teacher", "xy_teacher.id = xy_class_info.teacher_id").
		Where("xy_class_info.status", 1).
		Fields("xy_admin_dept.name as class_name, xy_teacher.full_name as teacher_name, " +
			"xy_class_info.current_students, xy_class_info.max_students")

	if visibleDeptIds != nil {
		query = query.Where("xy_class_info.school_dept_id", visibleDeptIds)
	}
	if deptId > 0 {
		query = query.Where("xy_class_info.school_dept_id", deptId)
	}

	records, err := query.All()
	if err != nil {
		return nil, err
	}

	var sb strings.Builder
	sb.WriteString("班级名称,班主任,当前学生数,最大学生数\n")
	for _, record := range records {
		sb.WriteString(fmt.Sprintf("%s,%s,%d,%d\n",
			record["class_name"].String(),
			record["teacher_name"].String(),
			record["current_students"].Int(),
			record["max_students"].Int(),
		))
	}

	return &api.ReportExportRes{
		FileName: fmt.Sprintf("班级报表_%s.csv", g.NewVar(deptId).String()),
		Content:  sb.String(),
		Format:   "csv",
	}, nil
}

func (s *sReportExport) exportSchoolReport(ctx context.Context, deptId uint64) (*api.ReportExportRes, error) {
	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	query := db.Model("xy_school_info").
		LeftJoin("xy_admin_dept", "xy_admin_dept.id = xy_school_info.dept_id").
		Where("xy_school_info.status", 1).
		Fields("xy_admin_dept.name as school_name, xy_school_info.school_code, xy_school_info.school_type, " +
			"xy_school_info.address")

	if visibleDeptIds != nil {
		query = query.Where("xy_school_info.dept_id", visibleDeptIds)
	}
	if deptId > 0 {
		query = query.Where("xy_school_info.dept_id", deptId)
	}

	records, err := query.All()
	if err != nil {
		return nil, err
	}

	var sb strings.Builder
	sb.WriteString("学校名称,学校编码,学校类型,地址\n")
	for _, record := range records {
		sb.WriteString(fmt.Sprintf("%s,%s,%s,%s\n",
			record["school_name"].String(),
			record["school_code"].String(),
			record["school_type"].String(),
			record["address"].String(),
		))
	}

	return &api.ReportExportRes{
		FileName: fmt.Sprintf("学校报表_%s.csv", g.NewVar(deptId).String()),
		Content:  sb.String(),
		Format:   "csv",
	}, nil
}

func (s *sReportExport) checkPermission(ctx context.Context) error {
	user := contexts.GetUser(ctx)
	if user == nil {
		return gerror.NewCode(consts.CodeNotAuthorized, "未登录")
	}

	if consts.IsSuperRole(user.RoleKey) {
		return nil
	}

	var dept *entity.AdminDept
	if err := dao.AdminDept.Ctx(ctx).Where("id", user.DeptId).Scan(&dept); err != nil {
		return err
	}
	if dept == nil {
		return gerror.NewCode(consts.CodeDataNotFound, "部门不存在")
	}

	if dept.DeptType > 6 {
		return gerror.NewCode(consts.CodeNoPermission, "仅学校级及以上管理员可导出报表")
	}

	return nil
}
