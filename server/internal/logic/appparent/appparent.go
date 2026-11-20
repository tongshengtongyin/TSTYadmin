package appparent

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	api "xygo/api/app"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/service"
	"xygo/utility"
)

type sAppParent struct{}

func init() {
	service.RegisterAppParent(New())
}

func New() *sAppParent {
	return &sAppParent{}
}

func (s *sAppParent) BindChild(ctx context.Context, childId uint64, relationship string) error {
	parentId := contexts.GetDataUint64(ctx, "appParentId")
	if parentId == 0 {
		return gerror.NewCode(consts.CodeNotAuthorized, "仅家长账号可绑定幼儿")
	}

	var parent *entity.Parent
	if err := dao.Parent.Ctx(ctx).Where("id", parentId).Scan(&parent); err != nil {
		return err
	}
	if parent == nil {
		return gerror.NewCode(consts.CodeDataNotFound, "家长信息不存在")
	}

	var child *entity.Child
	if err := dao.Child.Ctx(ctx).Where("id", childId).Scan(&child); err != nil {
		return err
	}
	if child == nil {
		return gerror.NewCode(consts.CodeDataNotFound, "幼儿不存在")
	}

	count, err := dao.Parent.Ctx(ctx).
		Where("child_id", childId).
		Where("phone", parent.Phone).
		Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCode(consts.CodeDuplicateData, "您已绑定该幼儿")
	}

	now := utility.NowUnix()
	_, err = dao.Parent.Ctx(ctx).Data(g.Map{
		"user_id":      parent.UserId,
		"child_id":     childId,
		"full_name":    parent.FullName,
		"phone":        parent.Phone,
		"relationship": relationship,
		"audit_status": 0,
		"status":       1,
		"create_time":  now,
		"update_time":  now,
	}).Insert()
	if err != nil {
		return err
	}

	return nil
}

func (s *sAppParent) GetInfo(ctx context.Context) (*api.ParentInfoRes, error) {
	parentId := contexts.GetDataUint64(ctx, "appParentId")
	if parentId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "仅家长账号可获取家长信息")
	}

	var parent *entity.Parent
	if err := dao.Parent.Ctx(ctx).Where("id", parentId).Scan(&parent); err != nil {
		return nil, err
	}
	if parent == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "家长信息不存在")
	}

	var children []*entity.Parent
	err := dao.Parent.Ctx(ctx).
		Where("phone", parent.Phone).
		Where("status", 1).
		Scan(&children)
	if err != nil {
		return nil, err
	}

	childBriefs := make([]api.ChildBrief, 0, len(children))
	for _, p := range children {
		if p.ChildId > 0 {
			var child *entity.Child
			_ = dao.Child.Ctx(ctx).Where("id", p.ChildId).Scan(&child)
			if child != nil {
				childBriefs = append(childBriefs, api.ChildBrief{
					ChildId:     child.Id,
					ChildName:   child.FullName,
					AuditStatus: p.AuditStatus,
				})
			}
		}
	}

	return &api.ParentInfoRes{
		Id:       parent.Id,
		FullName: parent.FullName,
		Phone:    parent.Phone,
		Children: childBriefs,
	}, nil
}
