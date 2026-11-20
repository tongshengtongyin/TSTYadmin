package school

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/model/do"
	"xygo/internal/model/entity"
	"xygo/internal/model/input/adminin"
	"xygo/internal/service"
	"xygo/utility"
)

type sSchool struct{}

func init() {
	service.RegisterSchool(New())
}

func New() *sSchool {
	return &sSchool{}
}

func (s *sSchool) List(ctx context.Context, in *adminin.SchoolListInp) (*adminin.SchoolListModel, error) {
	builder := dao.SchoolInfo.Ctx(ctx)

	if in.DeptId > 0 {
		builder = builder.Where("dept_id", in.DeptId)
	}
	if in.SchoolCode != "" {
		builder = builder.WhereLike("school_code", "%"+in.SchoolCode+"%")
	}
	if in.SchoolType != "" {
		builder = builder.Where("school_type", in.SchoolType)
	}
	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	var list []*adminin.SchoolListItem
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
			item.ContactPerson = dept.ContactPerson
			item.ContactPhone = dept.ContactPhone
		}
	}

	return &adminin.SchoolListModel{
		List:  list,
		Total: total,
	}, nil
}

func (s *sSchool) Detail(ctx context.Context, id uint64) (*adminin.SchoolListItem, error) {
	var school *entity.SchoolInfo
	if err := dao.SchoolInfo.Ctx(ctx).Where("id", id).Scan(&school); err != nil {
		return nil, err
	}
	if school == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "学校不存在")
	}

	item := &adminin.SchoolListItem{
		Id:         school.Id,
		DeptId:     school.DeptId,
		SchoolCode: school.SchoolCode,
		SchoolType: school.SchoolType,
		Address:    school.Address,
		Status:     school.Status,
		CreateTime: int(school.CreateTime),
		UpdateTime: int(school.UpdateTime),
	}

	var dept *entity.AdminDept
	_ = dao.AdminDept.Ctx(ctx).Where("id", school.DeptId).Scan(&dept)
	if dept != nil {
		item.DeptName = dept.Name
		item.ContactPerson = dept.ContactPerson
		item.ContactPhone = dept.ContactPhone
	}

	return item, nil
}

func (s *sSchool) Save(ctx context.Context, in *adminin.SchoolSaveInp) (uint64, error) {
	var dept *entity.AdminDept
	if err := dao.AdminDept.Ctx(ctx).Where("id", in.DeptId).Scan(&dept); err != nil {
		return 0, err
	}
	if dept == nil {
		return 0, gerror.NewCode(consts.CodeDataNotFound, "关联部门不存在")
	}
	if dept.DeptType != 6 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "关联部门必须是学校类型")
	}

	if in.SchoolCode != "" {
		count, err := dao.SchoolInfo.Ctx(ctx).
			Where("school_code", in.SchoolCode).
			WhereNot("id", in.Id).
			Count()
		if err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "学校编码已存在")
		}
	}

	now := utility.NowUnix()
	data := do.SchoolInfo{
		DeptId:     in.DeptId,
		SchoolCode: in.SchoolCode,
		SchoolType: in.SchoolType,
		Address:    in.Address,
		Status:     in.Status,
		UpdateTime: now,
	}

	if in.Id == 0 {
		count, err := dao.SchoolInfo.Ctx(ctx).Where("dept_id", in.DeptId).Count()
		if err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "该部门已有学校信息")
		}
		data.CreateBy = 0
		data.CreateTime = now
		r, err := dao.SchoolInfo.Ctx(ctx).Data(data).OmitNil().Insert()
		if err != nil {
			return 0, err
		}
		lastId, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}
		return uint64(lastId), nil
	}

	_, err := dao.SchoolInfo.Ctx(ctx).Data(data).OmitNil().Where("id", in.Id).Update()
	if err != nil {
		return 0, err
	}
	return in.Id, nil
}

func (s *sSchool) Delete(ctx context.Context, id uint64) error {
	classCount, err := dao.ClassInfo.Ctx(ctx).Where("school_dept_id", id).Count()
	if err != nil {
		return err
	}
	if classCount > 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "该学校下还有班级，无法删除")
	}

	teacherCount, err := dao.Teacher.Ctx(ctx).Where("school_dept_id", id).Count()
	if err != nil {
		return err
	}
	if teacherCount > 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "该学校下还有教师，无法删除")
	}

	_, err = dao.SchoolInfo.Ctx(ctx).Where("id", id).Delete()
	return err
}
