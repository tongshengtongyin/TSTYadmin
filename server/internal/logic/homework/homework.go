package homework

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

type sHomework struct{}

func init() {
	service.RegisterHomework(New())
}

func New() *sHomework {
	return &sHomework{}
}

func (s *sHomework) List(ctx context.Context, in *adminin.HomeworkListInp) (*adminin.HomeworkListModel, error) {
	builder := dao.Homework.Ctx(ctx)

	if in.Title != "" {
		builder = builder.WhereLike("title", "%"+in.Title+"%")
	}
	if in.ClassDeptId > 0 {
		builder = builder.Where("class_dept_id", in.ClassDeptId)
	}
	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	var list []*adminin.HomeworkListItem
	err = builder.
		Page(in.Page, in.PageSize).
		OrderDesc("id").
		Scan(&list)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		var dept *entity.AdminDept
		_ = dao.AdminDept.Ctx(ctx).Where("id", item.ClassDeptId).Scan(&dept)
		if dept != nil {
			item.ClassName = dept.Name
		}
	}

	return &adminin.HomeworkListModel{
		List:  list,
		Total: total,
	}, nil
}

func (s *sHomework) Save(ctx context.Context, in *adminin.HomeworkSaveInp) (uint64, error) {
	var dept *entity.AdminDept
	if err := dao.AdminDept.Ctx(ctx).Where("id", in.ClassDeptId).Scan(&dept); err != nil {
		return 0, err
	}
	if dept == nil {
		return 0, gerror.NewCode(consts.CodeDataNotFound, "班级部门不存在")
	}
	if dept.DeptType != 8 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "关联部门必须是班级类型")
	}

	now := utility.NowUnix()
	data := do.Homework{
		Title:       in.Title,
		ClassDeptId: in.ClassDeptId,
		Content:     in.Content,
		Deadline:    in.Deadline,
		Status:      in.Status,
		UpdateTime:  now,
	}

	if in.Id == 0 {
		data.CreateTime = now
		r, err := dao.Homework.Ctx(ctx).Data(data).OmitNil().Insert()
		if err != nil {
			return 0, err
		}
		lastId, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}
		return uint64(lastId), nil
	}

	_, err := dao.Homework.Ctx(ctx).Data(data).OmitNil().Where("id", in.Id).Update()
	if err != nil {
		return 0, err
	}
	return in.Id, nil
}

func (s *sHomework) Delete(ctx context.Context, id uint64) error {
	_, err := dao.Homework.Ctx(ctx).Where("id", id).Delete()
	return err
}

func (s *sHomework) Publish(ctx context.Context, id uint64) error {
	_, err := dao.Homework.Ctx(ctx).
		Data(do.Homework{Status: 1, UpdateTime: utility.NowUnix()}).
		Where("id", id).
		Update()
	return err
}

func (s *sHomework) Withdraw(ctx context.Context, id uint64) error {
	_, err := dao.Homework.Ctx(ctx).
		Data(do.Homework{Status: 0, UpdateTime: utility.NowUnix()}).
		Where("id", id).
		Update()
	return err
}
