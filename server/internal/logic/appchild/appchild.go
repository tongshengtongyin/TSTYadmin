package appchild

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	api "xygo/api/app"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

type sAppChild struct{}

func init() {
	service.RegisterAppChild(New())
}

func New() *sAppChild {
	return &sAppChild{}
}

func (s *sAppChild) GetProfile(ctx context.Context, childId uint64) (*api.ChildProfileRes, error) {
	if childId == 0 {
		childId = contexts.GetDataUint64(ctx, "appChildId")
	}
	if childId == 0 {
		parentId := contexts.GetDataUint64(ctx, "appParentId")
		if parentId > 0 {
			var parent *entity.Parent
			_ = dao.Parent.Ctx(ctx).Where("id", parentId).Scan(&parent)
			if parent != nil {
				childId = parent.ChildId
			}
		}
	}
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	var child *entity.Child
	if err := dao.Child.Ctx(ctx).Where("id", childId).Scan(&child); err != nil {
		return nil, err
	}
	if child == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "幼儿不存在")
	}

	schoolName := ""
	className := ""
	if child.SchoolDeptId > 0 {
		var dept *entity.AdminDept
		_ = dao.AdminDept.Ctx(ctx).Where("id", child.SchoolDeptId).Scan(&dept)
		if dept != nil {
			schoolName = dept.Name
		}
	}
	if child.ClassDeptId > 0 {
		var dept *entity.AdminDept
		_ = dao.AdminDept.Ctx(ctx).Where("id", child.ClassDeptId).Scan(&dept)
		if dept != nil {
			className = dept.Name
		}
	}

	return &api.ChildProfileRes{
		Id:         child.Id,
		FullName:   child.FullName,
		Nickname:   child.Nickname,
		Gender:     child.Gender,
		AvatarUrl:  child.AvatarUrl,
		SchoolName: schoolName,
		ClassName:  className,
	}, nil
}
