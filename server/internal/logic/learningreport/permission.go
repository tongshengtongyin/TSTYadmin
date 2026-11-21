package learningreport

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
)

func checkReportPermission(ctx context.Context, classDeptId uint64) error {
	user := contexts.GetUser(ctx)
	if user == nil {
		return gerror.NewCode(consts.CodeNotAuthorized, "未登录")
	}

	if consts.IsSuperRole(user.RoleKey) {
		return nil
	}

	if user.RoleKey == "teacher" {
		return checkTeacherPermission(ctx, user.Id, classDeptId)
	}

	return checkAdminPermission(ctx, user.Id, classDeptId)
}

func checkAdminPermission(ctx context.Context, adminUserId, classDeptId uint64) error {
	schoolDeptId, err := findSchoolDeptId(ctx, classDeptId)
	if err != nil {
		return err
	}

	count, err := dao.AdminSchool.Ctx(ctx).
		Where("admin_user_id", adminUserId).
		Where("school_dept_id", schoolDeptId).
		Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return gerror.NewCode(consts.CodeNotBoundSchool, "未绑定该园所")
	}
	return nil
}

func checkTeacherPermission(ctx context.Context, teacherUserId, classDeptId uint64) error {
	var classInfo *entity.ClassInfo
	err := dao.ClassInfo.Ctx(ctx).Where("dept_id", classDeptId).Scan(&classInfo)
	if err != nil {
		return err
	}
	if classInfo == nil {
		return gerror.NewCode(consts.CodeDataNotFound, "班级不存在")
	}

	if classInfo.TeacherId == 0 {
		return gerror.NewCode(consts.CodeNotClassTeacher, "该班级未分配教师")
	}

	var teacher *entity.Teacher
	err = dao.Teacher.Ctx(ctx).Where("id", classInfo.TeacherId).Scan(&teacher)
	if err != nil {
		return err
	}
	if teacher == nil || teacher.UserId != teacherUserId {
		return gerror.NewCode(consts.CodeNotClassTeacher, "非该班级授课教师")
	}
	return nil
}

func findSchoolDeptId(ctx context.Context, deptId uint64) (uint64, error) {
	var dept *entity.AdminDept
	err := dao.AdminDept.Ctx(ctx).Where("id", deptId).Scan(&dept)
	if err != nil {
		return 0, err
	}
	if dept == nil {
		return 0, gerror.NewCode(consts.CodeDataNotFound, "部门不存在")
	}

	if dept.DeptType == 6 {
		return dept.Id, nil
	}

	if dept.ParentId == 0 {
		return 0, gerror.NewCode(consts.CodeDataNotFound, "未找到所属园所")
	}

	return findSchoolDeptId(ctx, dept.ParentId)
}

func checkChildInClass(ctx context.Context, classDeptId, childId uint64) error {
	count, err := dao.Child.Ctx(ctx).
		Where("id", childId).
		Where("class_dept_id", classDeptId).
		Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return gerror.NewCode(consts.CodeDataNotFound, "该幼儿不在指定班级中")
	}
	return nil
}

func parseTimeRange(beginTime, endTime string) (int64, int64) {
	var beginTs, endTs int64
	if beginTime != "" {
		if t, err := gtime.StrToTime(beginTime); err == nil {
			beginTs = t.Unix()
		}
	}
	if endTime != "" {
		if t, err := gtime.StrToTime(endTime); err == nil {
			endTs = t.Unix()
		}
	}
	return beginTs, endTs
}