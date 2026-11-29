package child

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/model/do"
	"xygo/internal/model/entity"
	"xygo/internal/model/input/adminin"
	"xygo/internal/service"
	"xygo/utility"
)

type sChild struct{}

func init() {
	service.RegisterChild(New())
}

func New() *sChild {
	return &sChild{}
}

func (s *sChild) List(ctx context.Context, in *adminin.ChildListInp) (*adminin.ChildListModel, error) {
	builder := dao.Child.Ctx(ctx)

	if in.ClassDeptId > 0 {
		builder = builder.Where("class_dept_id", in.ClassDeptId)
	}
	if in.SchoolDeptId > 0 {
		builder = builder.Where("school_dept_id", in.SchoolDeptId)
	}
	if in.FullName != "" {
		builder = builder.WhereLike("full_name", "%"+in.FullName+"%")
	}
	if in.Gender == 1 || in.Gender == 2 {
		builder = builder.Where("gender", in.Gender)
	}
	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	var list []*adminin.ChildListItem
	err = builder.
		Page(in.Page, in.PageSize).
		OrderDesc("id").
		Scan(&list)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		if item.ClassDeptId > 0 {
			var dept *entity.AdminDept
			_ = dao.AdminDept.Ctx(ctx).Where("id", item.ClassDeptId).Scan(&dept)
			if dept != nil {
				item.ClassName = dept.Name
			}
		}
		if item.SchoolDeptId > 0 {
			var dept *entity.AdminDept
			_ = dao.AdminDept.Ctx(ctx).Where("id", item.SchoolDeptId).Scan(&dept)
			if dept != nil {
				item.SchoolName = dept.Name
			}
		}
	}

	return &adminin.ChildListModel{
		List:  list,
		Total: total,
	}, nil
}

func (s *sChild) Detail(ctx context.Context, id uint64) (*adminin.ChildListItem, error) {
	var child *entity.Child
	if err := dao.Child.Ctx(ctx).Where("id", id).Scan(&child); err != nil {
		return nil, err
	}
	if child == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "幼儿不存在")
	}

	item := &adminin.ChildListItem{
		Id:           child.Id,
		UserId:       child.UserId,
		ClassDeptId:  child.ClassDeptId,
		SchoolDeptId: child.SchoolDeptId,
		ChildNo:      child.ChildNo,
		FullName:     child.FullName,
		Nickname:     child.Nickname,
		Gender:       child.Gender,
		AvatarUrl:    child.AvatarUrl,
		Status:       child.Status,
		CreateTime:   int(child.CreateTime),
		UpdateTime:   int(child.UpdateTime),
	}

	if child.BirthDate != nil {
		item.BirthDate = child.BirthDate.Format("Y-m-d")
	}

	if child.ClassDeptId > 0 {
		var dept *entity.AdminDept
		_ = dao.AdminDept.Ctx(ctx).Where("id", child.ClassDeptId).Scan(&dept)
		if dept != nil {
			item.ClassName = dept.Name
		}
	}
	if child.SchoolDeptId > 0 {
		var dept *entity.AdminDept
		_ = dao.AdminDept.Ctx(ctx).Where("id", child.SchoolDeptId).Scan(&dept)
		if dept != nil {
			item.SchoolName = dept.Name
		}
	}

	return item, nil
}

func (s *sChild) Save(ctx context.Context, in *adminin.ChildSaveInp) (uint64, error) {
	// 严格校验：新增时学校、班级、编号必填，防止脏数据入库
	if in.Id == 0 {
		if in.SchoolDeptId <= 0 {
			err := gerror.NewCode(consts.CodeInvalidParam, "所属学校必填")
			g.Log().Errorf(ctx, "保存幼儿[%s]校验失败: %v", in.FullName, err)
			return 0, err
		}
		if in.ClassDeptId <= 0 {
			err := gerror.NewCode(consts.CodeInvalidParam, "所属班级必填")
			g.Log().Errorf(ctx, "保存幼儿[%s]校验失败: %v", in.FullName, err)
			return 0, err
		}
		if in.ChildNo == "" {
			err := gerror.NewCode(consts.CodeInvalidParam, "幼儿编号必填")
			g.Log().Errorf(ctx, "保存幼儿[%s]校验失败: %v", in.FullName, err)
			return 0, err
		}
		if in.FullName == "" {
			err := gerror.NewCode(consts.CodeInvalidParam, "姓名必填")
			g.Log().Error(ctx, "保存幼儿校验失败: ", err)
			return 0, err
		}
	}

	if in.ClassDeptId > 0 {
		var dept *entity.AdminDept
		if err := dao.AdminDept.Ctx(ctx).Where("id", in.ClassDeptId).Scan(&dept); err != nil {
			return 0, err
		}
		if dept == nil {
			return 0, gerror.NewCode(consts.CodeDataNotFound, "班级部门不存在")
		}
		if dept.DeptType != 8 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "班级部门必须是班级类型")
		}

		var classInfo *entity.ClassInfo
		if err := dao.ClassInfo.Ctx(ctx).Where("dept_id", in.ClassDeptId).Scan(&classInfo); err != nil {
			return 0, err
		}
		if classInfo != nil {
			if in.SchoolDeptId > 0 && classInfo.SchoolDeptId != in.SchoolDeptId {
				return 0, gerror.NewCode(consts.CodeInvalidParam, "班级所属学校与选择的学校不一致")
			}
			if in.Id == 0 && classInfo.MaxStudents > 0 && classInfo.CurrentStudents >= classInfo.MaxStudents {
				return 0, gerror.NewCode(consts.CodeInvalidParam, "班级已满员，无法继续添加幼儿")
			}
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

	if in.ChildNo != "" && in.SchoolDeptId > 0 {
		count, err := dao.Child.Ctx(ctx).
			Where("school_dept_id", in.SchoolDeptId).
			Where("child_no", in.ChildNo).
			WhereNot("id", in.Id).
			Count()
		if err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "同一学校内幼儿编号已存在")
		}
	}

	if in.IdCard != "" && len(in.IdCard) != 18 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "身份证号必须为18位")
	}

	now := utility.NowUnix()
	data := do.Child{
		UserId:       in.UserId,
		ClassDeptId:  in.ClassDeptId,
		SchoolDeptId: in.SchoolDeptId,
		ChildNo:      in.ChildNo,
		FullName:     in.FullName,
		Nickname:     in.Nickname,
		Gender:       in.Gender,
		IdCard:       in.IdCard,
		AvatarUrl:    in.AvatarUrl,
		Status:       in.Status,
		UpdateTime:   now,
	}

	if in.BirthDate != "" {
		data.BirthDate = in.BirthDate
	}

	if in.Id == 0 {
		data.CreateTime = now
		r, err := dao.Child.Ctx(ctx).Data(data).OmitNil().Insert()
		if err != nil {
			return 0, err
		}
		lastId, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}

		if in.ClassDeptId > 0 {
			_, _ = dao.ClassInfo.Ctx(ctx).
				Where("dept_id", in.ClassDeptId).
				Increment("current_students", 1)
		}

		defaultPassword := "123456"
		passwordHash, _ := bcrypt.GenerateFromPassword([]byte(defaultPassword), bcrypt.DefaultCost)
		parentData := g.Map{
			"child_id":      uint64(lastId),
			"full_name":     in.FullName + "家长",
			"password_hash": string(passwordHash),
			"relationship":  "家长",
			"audit_status":  1,
			"status":        1,
			"create_time":   now,
			"update_time":   now,
		}
		_, _ = dao.Parent.Ctx(ctx).Data(parentData).Insert()

		return uint64(lastId), nil
	}

	_, err := dao.Child.Ctx(ctx).Data(data).OmitNil().Where("id", in.Id).Update()
	if err != nil {
		return 0, err
	}
	return in.Id, nil
}

func (s *sChild) Delete(ctx context.Context, id uint64) error {
	parentCount, err := dao.Parent.Ctx(ctx).Where("child_id", id).Count()
	if err != nil {
		return err
	}
	if parentCount > 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "该幼儿还关联家长，无法删除")
	}

	var child *entity.Child
	_ = dao.Child.Ctx(ctx).Where("id", id).Scan(&child)

	_, err = dao.Child.Ctx(ctx).Where("id", id).Delete()
	if err != nil {
		return err
	}

	if child != nil && child.ClassDeptId > 0 {
		_, _ = dao.ClassInfo.Ctx(ctx).
			Where("dept_id", child.ClassDeptId).
			Decrement("current_students", 1)
	}

	return nil
}
