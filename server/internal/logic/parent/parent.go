package parent

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/security"
	"xygo/internal/model/do"
	"xygo/internal/model/entity"
	"xygo/internal/model/input/adminin"
	"xygo/internal/service"
	"xygo/utility"
)

type sParent struct{}

func init() {
	service.RegisterParent(New())
}

func New() *sParent {
	return &sParent{}
}

func (s *sParent) List(ctx context.Context, in *adminin.ParentListInp) (*adminin.ParentListModel, error) {
	builder := dao.Parent.Ctx(ctx)

	if in.ChildId > 0 {
		builder = builder.Where("child_id", in.ChildId)
	}
	if in.FullName != "" {
		builder = builder.WhereLike("full_name", "%"+in.FullName+"%")
	}
	if in.Phone != "" {
		builder = builder.WhereLike("phone", "%"+in.Phone+"%")
	}
	if in.Relationship != "" {
		builder = builder.Where("relationship", in.Relationship)
	}
	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	var list []*adminin.ParentListItem
	err = builder.
		Page(in.Page, in.PageSize).
		OrderDesc("id").
		Scan(&list)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		if item.ChildId > 0 {
			var child *entity.Child
			_ = dao.Child.Ctx(ctx).Where("id", item.ChildId).Scan(&child)
			if child != nil {
				item.ChildName = child.FullName
			}
		}
		item.Phone = security.MaskMobile(item.Phone)
	}

	return &adminin.ParentListModel{
		List:  list,
		Total: total,
	}, nil
}

func (s *sParent) Detail(ctx context.Context, id uint64) (*adminin.ParentListItem, error) {
	var parent *entity.Parent
	if err := dao.Parent.Ctx(ctx).Where("id", id).Scan(&parent); err != nil {
		return nil, err
	}
	if parent == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "家长不存在")
	}

	item := &adminin.ParentListItem{
		Id:            parent.Id,
		UserId:        parent.UserId,
		ChildId:       parent.ChildId,
		FullName:      parent.FullName,
		Phone:         parent.Phone,
		Relationship:  parent.Relationship,
		Status:        parent.Status,
		LastLoginTime: int(parent.LastLoginTime),
		CreateTime:    int(parent.CreateTime),
		UpdateTime:    int(parent.UpdateTime),
	}

	if parent.ChildId > 0 {
		var child *entity.Child
		_ = dao.Child.Ctx(ctx).Where("id", parent.ChildId).Scan(&child)
		if child != nil {
			item.ChildName = child.FullName
		}
	}

	return item, nil
}

func (s *sParent) Save(ctx context.Context, in *adminin.ParentSaveInp) (uint64, error) {
	if in.ChildId > 0 {
		var child *entity.Child
		if err := dao.Child.Ctx(ctx).Where("id", in.ChildId).Scan(&child); err != nil {
			return 0, err
		}
		if child == nil {
			return 0, gerror.NewCode(consts.CodeDataNotFound, "关联幼儿不存在")
		}
	}

	if in.Phone != "" && len(in.Phone) != 11 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "手机号必须为11位数字")
	}

	now := utility.NowUnix()
	data := do.Parent{
		UserId:       in.UserId,
		ChildId:      in.ChildId,
		FullName:     in.FullName,
		Phone:        in.Phone,
		Relationship: in.Relationship,
		Status:       in.Status,
		UpdateTime:   now,
	}

	if in.Id == 0 {
		data.AuditStatus = 0
		data.CreateTime = now
		r, err := dao.Parent.Ctx(ctx).Data(data).OmitNil().Insert()
		if err != nil {
			return 0, err
		}
		lastId, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}
		return uint64(lastId), nil
	}

	_, err := dao.Parent.Ctx(ctx).Data(data).OmitNil().Where("id", in.Id).Update()
	if err != nil {
		return 0, err
	}
	return in.Id, nil
}

func (s *sParent) Audit(ctx context.Context, id uint64, auditStatus int) error {
	if auditStatus < 0 || auditStatus > 2 {
		return gerror.NewCode(consts.CodeInvalidParam, "审核状态取值范围0-2")
	}
	_, err := dao.Parent.Ctx(ctx).
		Data(do.Parent{AuditStatus: auditStatus}).
		Where("id", id).
		Update()
	return err
}

func (s *sParent) Delete(ctx context.Context, id uint64) error {
	_, err := dao.Parent.Ctx(ctx).Where("id", id).Delete()
	return err
}
