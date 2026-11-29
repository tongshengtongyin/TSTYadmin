package teacher

import (
	"context"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/security"
	"xygo/internal/model/do"
	"xygo/internal/model/entity"
	"xygo/internal/model/input/adminin"
	"xygo/internal/service"
	"xygo/utility"
)

type sTeacher struct{}

func init() {
	service.RegisterTeacher(New())
}

func New() *sTeacher {
	return &sTeacher{}
}

func (s *sTeacher) List(ctx context.Context, in *adminin.TeacherListInp) (*adminin.TeacherListModel, error) {
	builder := dao.Teacher.Ctx(ctx)

	if in.SchoolDeptId > 0 {
		builder = builder.Where("school_dept_id", in.SchoolDeptId)
	}
	if in.FullName != "" {
		builder = builder.WhereLike("full_name", "%"+in.FullName+"%")
	}
	if in.Phone != "" {
		builder = builder.WhereLike("phone", "%"+in.Phone+"%")
	}
	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	var list []*adminin.TeacherListItem
	err = builder.
		Page(in.Page, in.PageSize).
		OrderDesc("id").
		Scan(&list)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		if item.SchoolDeptId > 0 {
			var dept *entity.AdminDept
			_ = dao.AdminDept.Ctx(ctx).Where("id", item.SchoolDeptId).Scan(&dept)
			if dept != nil {
				item.SchoolName = dept.Name
			}
		}
		item.Phone = security.MaskMobile(item.Phone)
		item.Email = security.MaskEmail(item.Email)
	}

	return &adminin.TeacherListModel{
		List:  list,
		Total: total,
	}, nil
}

func (s *sTeacher) Detail(ctx context.Context, id uint64) (*adminin.TeacherListItem, error) {
	var teacher *entity.Teacher
	if err := dao.Teacher.Ctx(ctx).Where("id", id).Scan(&teacher); err != nil {
		return nil, err
	}
	if teacher == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "教师不存在")
	}

	item := &adminin.TeacherListItem{
		Id:            teacher.Id,
		UserId:        teacher.UserId,
		SchoolDeptId:  teacher.SchoolDeptId,
		TeacherNo:     teacher.TeacherNo,
		FullName:      teacher.FullName,
		Phone:         teacher.Phone,
		Email:         teacher.Email,
		AvatarUrl:     teacher.AvatarUrl,
		Status:        teacher.Status,
		LastLoginTime: int(teacher.LastLoginTime),
		CreateTime:    int(teacher.CreateTime),
		UpdateTime:    int(teacher.UpdateTime),
	}

	if teacher.SchoolDeptId > 0 {
		var dept *entity.AdminDept
		_ = dao.AdminDept.Ctx(ctx).Where("id", teacher.SchoolDeptId).Scan(&dept)
		if dept != nil {
			item.SchoolName = dept.Name
		}
	}

	return item, nil
}

func (s *sTeacher) Save(ctx context.Context, in *adminin.TeacherSaveInp) (uint64, error) {
	// 严格校验：新增时学校、姓名必填，防止脏数据入库
	if in.Id == 0 {
		if in.SchoolDeptId <= 0 {
			err := gerror.NewCode(consts.CodeInvalidParam, "所属学校必填")
			g.Log().Errorf(ctx, "保存教师[%s]校验失败: %v", in.FullName, err)
			return 0, err
		}
		if in.FullName == "" {
			err := gerror.NewCode(consts.CodeInvalidParam, "姓名必填")
			g.Log().Error(ctx, "保存教师校验失败: ", err)
			return 0, err
		}
	}

	if in.SchoolDeptId > 0 {
		var dept *entity.AdminDept
		if err := dao.AdminDept.Ctx(ctx).Where("id", in.SchoolDeptId).Scan(&dept); err != nil {
			return 0, err
		}
		if dept == nil {
			return 0, gerror.NewCode(consts.CodeDataNotFound, "学校部门不存在")
		}
		if dept.DeptType != 6 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "关联部门必须是学校类型")
		}
	}

	if in.TeacherNo != "" && in.SchoolDeptId > 0 {
		count, err := dao.Teacher.Ctx(ctx).
			Where("school_dept_id", in.SchoolDeptId).
			Where("teacher_no", in.TeacherNo).
			WhereNot("id", in.Id).
			Count()
		if err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "同一学校内教师编号已存在")
		}
	}

	if in.Phone != "" && len(in.Phone) != 11 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "手机号必须为11位数字")
	}

	now := utility.NowUnix()
	data := do.Teacher{
		UserId:       in.UserId,
		SchoolDeptId: in.SchoolDeptId,
		TeacherNo:    in.TeacherNo,
		FullName:     in.FullName,
		Phone:        in.Phone,
		Email:        in.Email,
		AvatarUrl:    in.AvatarUrl,
		Status:       in.Status,
		UpdateTime:   now,
	}

	if in.Id == 0 {
		data.CreateTime = now
		r, err := dao.Teacher.Ctx(ctx).Data(data).OmitNil().Insert()
		if err != nil {
			return 0, err
		}
		lastId, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}

		username := in.Phone
		if username == "" {
			username = in.TeacherNo
		}
		if username == "" {
			username = "teacher_" + g.NewVar(lastId).String()
		}

		existCount, _ := dao.AdminUser.Ctx(ctx).Where("username", username).Count()
		if existCount > 0 {
			username = "teacher_" + g.NewVar(lastId).String()
		}

		salt := grand.S(6)
		defaultPassword := "123456"
		passwordHash := gmd5.MustEncryptString(defaultPassword + salt)

		adminData := g.Map{
			"username":    username,
			"nickname":    in.FullName,
			"real_name":   in.FullName,
			"password":    passwordHash,
			"salt":        salt,
			"mobile":      in.Phone,
			"email":       in.Email,
			"dept_id":     in.SchoolDeptId,
			"status":      1,
			"is_super":    0,
			"create_time": now,
			"update_time": now,
		}
		_, _ = dao.AdminUser.Ctx(ctx).Data(adminData).Insert()

		return uint64(lastId), nil
	}

	_, err := dao.Teacher.Ctx(ctx).Data(data).OmitNil().Where("id", in.Id).Update()
	if err != nil {
		return 0, err
	}
	return in.Id, nil
}

func (s *sTeacher) Delete(ctx context.Context, id uint64) error {
	classCount, err := dao.ClassInfo.Ctx(ctx).Where("teacher_id", id).Count()
	if err != nil {
		return err
	}
	if classCount > 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "该教师还关联班级，无法删除")
	}

	_, err = dao.Teacher.Ctx(ctx).Where("id", id).Delete()
	return err
}
