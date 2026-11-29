package class

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/model/do"
	"xygo/internal/model/entity"
	"xygo/internal/model/input/adminin"
	"xygo/internal/service"
	"xygo/utility"
)

type sClass struct{}

func init() {
	service.RegisterClass(New())
}

func New() *sClass {
	return &sClass{}
}

func (s *sClass) List(ctx context.Context, in *adminin.ClassListInp) (*adminin.ClassListModel, error) {
	builder := dao.ClassInfo.Ctx(ctx)

	if in.SchoolDeptId > 0 {
		builder = builder.Where("school_dept_id", in.SchoolDeptId)
	}
	if in.GradeDeptId > 0 {
		builder = builder.Where("grade_dept_id", in.GradeDeptId)
	}
	if in.TeacherId > 0 {
		builder = builder.Where("teacher_id", in.TeacherId)
	}
	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	var list []*adminin.ClassListItem
	err = builder.
		Page(in.Page, in.PageSize).
		OrderDesc("id").
		Scan(&list)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		var dept *entity.AdminDept
		_ = dao.AdminDept.Ctx(ctx).Where("id", item.DeptId).Scan(&dept)
		if dept != nil {
			item.DeptName = dept.Name
		}
		if item.TeacherId > 0 {
			var teacher *entity.Teacher
			_ = dao.Teacher.Ctx(ctx).Where("id", item.TeacherId).Scan(&teacher)
			if teacher != nil {
				item.TeacherName = teacher.FullName
			}
		}
	}

	return &adminin.ClassListModel{
		List:  list,
		Total: total,
	}, nil
}

func (s *sClass) Detail(ctx context.Context, id uint64) (*adminin.ClassListItem, error) {
	var class *entity.ClassInfo
	if err := dao.ClassInfo.Ctx(ctx).Where("id", id).Scan(&class); err != nil {
		return nil, err
	}
	if class == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "班级不存在")
	}

	item := &adminin.ClassListItem{
		Id:              class.Id,
		DeptId:          class.DeptId,
		SchoolDeptId:    class.SchoolDeptId,
		GradeDeptId:     class.GradeDeptId,
		TeacherId:       class.TeacherId,
		MaxStudents:     class.MaxStudents,
		CurrentStudents: class.CurrentStudents,
		Description:     class.Description,
		Status:          class.Status,
		CreateTime:      int(class.CreateTime),
		UpdateTime:      int(class.UpdateTime),
	}

	var dept *entity.AdminDept
	_ = dao.AdminDept.Ctx(ctx).Where("id", class.DeptId).Scan(&dept)
	if dept != nil {
		item.DeptName = dept.Name
	}

	if class.TeacherId > 0 {
		var teacher *entity.Teacher
		_ = dao.Teacher.Ctx(ctx).Where("id", class.TeacherId).Scan(&teacher)
		if teacher != nil {
			item.TeacherName = teacher.FullName
		}
	}

	return item, nil
}

func (s *sClass) Save(ctx context.Context, in *adminin.ClassSaveInp) (uint64, error) {
	// 严格校验：新增时学校、年级必填，防止脏数据入库
	if in.Id == 0 {
		if in.SchoolDeptId <= 0 {
			err := gerror.NewCode(consts.CodeInvalidParam, "所属学校必填")
			g.Log().Errorf(ctx, "保存班级[部门:%d]校验失败: %v", in.DeptId, err)
			return 0, err
		}
		if in.GradeDeptId <= 0 {
			err := gerror.NewCode(consts.CodeInvalidParam, "所属年级必填")
			g.Log().Errorf(ctx, "保存班级[部门:%d]校验失败: %v", in.DeptId, err)
			return 0, err
		}
	}

	var dept *entity.AdminDept
	if err := dao.AdminDept.Ctx(ctx).Where("id", in.DeptId).Scan(&dept); err != nil {
		return 0, err
	}
	if dept == nil {
		return 0, gerror.NewCode(consts.CodeDataNotFound, "关联部门不存在")
	}
	if dept.DeptType != 8 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "关联部门必须是班级类型")
	}

	if in.MaxStudents < 1 || in.MaxStudents > 100 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "班级容量限制必须为1-100")
	}

	if in.GradeDeptId > 0 {
		var gradeDept *entity.AdminDept
		if err := dao.AdminDept.Ctx(ctx).Where("id", in.GradeDeptId).Scan(&gradeDept); err != nil {
			return 0, err
		}
		if gradeDept == nil {
			return 0, gerror.NewCode(consts.CodeDataNotFound, "年级部门不存在")
		}
		if gradeDept.DeptType != 7 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "年级部门必须是年级类型")
		}
	}

	if in.SchoolDeptId > 0 {
		var schoolDept *entity.AdminDept
		if err := dao.AdminDept.Ctx(ctx).Where("id", in.SchoolDeptId).Scan(&schoolDept); err != nil {
			return 0, err
		}
		if schoolDept == nil {
			return 0, gerror.NewCode(consts.CodeDataNotFound, "学校部门不存在")
		}
		if schoolDept.DeptType != 6 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "学校部门必须是学校类型")
		}
	}

	if in.TeacherId > 0 {
		var teacher *entity.Teacher
		if err := dao.Teacher.Ctx(ctx).Where("id", in.TeacherId).Scan(&teacher); err != nil {
			return 0, err
		}
		if teacher == nil {
			return 0, gerror.NewCode(consts.CodeDataNotFound, "教师不存在")
		}
		if in.SchoolDeptId > 0 && teacher.SchoolDeptId != in.SchoolDeptId {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "班主任必须属于同一学校")
		}
	}

	now := utility.NowUnix()
	data := do.ClassInfo{
		DeptId:       in.DeptId,
		SchoolDeptId: in.SchoolDeptId,
		GradeDeptId:  in.GradeDeptId,
		TeacherId:    in.TeacherId,
		MaxStudents:  in.MaxStudents,
		Description:  in.Description,
		Status:       in.Status,
		UpdateTime:   now,
	}

	if in.Id == 0 {
		count, err := dao.ClassInfo.Ctx(ctx).Where("dept_id", in.DeptId).Count()
		if err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "该部门已有班级信息")
		}
		data.CreateTime = now
		r, err := dao.ClassInfo.Ctx(ctx).Data(data).OmitNil().Insert()
		if err != nil {
			return 0, err
		}
		lastId, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}
		return uint64(lastId), nil
	}

	_, err := dao.ClassInfo.Ctx(ctx).Data(data).OmitNil().Where("id", in.Id).Update()
	if err != nil {
		return 0, err
	}
	return in.Id, nil
}

func (s *sClass) Delete(ctx context.Context, id uint64) error {
	childCount, err := dao.Child.Ctx(ctx).Where("class_dept_id", id).Count()
	if err != nil {
		return err
	}
	if childCount > 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "该班级下还有幼儿，无法删除")
	}

	_, err = dao.ClassInfo.Ctx(ctx).Where("id", id).Delete()
	return err
}
