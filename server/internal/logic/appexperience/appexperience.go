package appexperience

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"

	api "xygo/api/app"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

type sAppExperience struct{}

func init() {
	service.RegisterAppExperience(New())
}

func New() *sAppExperience {
	return &sAppExperience{}
}

func (s *sAppExperience) GetScenes(ctx context.Context) ([]api.ExperienceSceneItem, error) {
	var scenes []*entity.ExperienceScene
	err := dao.ExperienceScene.Ctx(ctx).
		Where("status", 1).
		OrderAsc("sort").
		Scan(&scenes)
	if err != nil {
		return nil, err
	}

	list := make([]api.ExperienceSceneItem, 0, len(scenes))
	for _, sc := range scenes {
		list = append(list, api.ExperienceSceneItem{
			Id:        sc.Id,
			SceneName: sc.SceneName,
			SceneType: sc.SceneType,
			Config:    sc.Config,
		})
	}
	return list, nil
}

func (s *sAppExperience) Verify(ctx context.Context) (*api.ExperienceVerifyRes, error) {
	userType := gconv.String(contexts.GetData(ctx, "appUserType"))
	userId := contexts.GetDataUint64(ctx, "appUserId")

	res := &api.ExperienceVerifyRes{
		UserType: userType,
		UserId:   userId,
	}

	if userType == "parent" {
		var parent *entity.Parent
		_ = dao.Parent.Ctx(ctx).Where("id", userId).Scan(&parent)
		if parent != nil {
			res.FullName = parent.FullName
			res.Phone = parent.Phone
			if parent.ChildId > 0 {
				var child *entity.Child
				_ = dao.Child.Ctx(ctx).Where("id", parent.ChildId).Scan(&child)
				if child != nil {
					res.ChildId = child.Id
					res.ChildName = child.FullName
				}
			}
		}
	} else if userType == "child" {
		var child *entity.Child
		_ = dao.Child.Ctx(ctx).Where("id", userId).Scan(&child)
		if child != nil {
			res.ChildId = child.Id
			res.ChildName = child.FullName
		}
	}

	return res, nil
}
