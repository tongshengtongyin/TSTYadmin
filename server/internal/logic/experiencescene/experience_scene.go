package experiencescene

import (
	"context"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"

	api "xygo/api/admin"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/model/do"
	"xygo/internal/model/entity"
	"xygo/internal/service"
	"xygo/utility"
)

type sExperienceScene struct{}

func init() {
	service.RegisterExperienceScene(New())
}

func New() *sExperienceScene {
	return &sExperienceScene{}
}

func (s *sExperienceScene) List(ctx context.Context, in *api.ExperienceSceneListReq) (*api.ExperienceSceneListRes, error) {
	builder := dao.ExperienceScene.Ctx(ctx)

	if in.SceneName != "" {
		builder = builder.WhereLike("scene_name", "%"+in.SceneName+"%")
	}
	if in.SceneType != "" {
		builder = builder.Where("scene_type", in.SceneType)
	}
	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	total, err := builder.Count()
	if err != nil {
		return nil, err
	}

	var scenes []*entity.ExperienceScene
	err = builder.
		Page(in.Page, in.PageSize).
		OrderAsc("sort").
		OrderDesc("id").
		Scan(&scenes)
	if err != nil {
		return nil, err
	}

	list := make([]api.ExperienceSceneListItem, 0, len(scenes))
	for _, sc := range scenes {
		list = append(list, api.ExperienceSceneListItem{
			Id:         sc.Id,
			SceneName:  sc.SceneName,
			SceneType:  sc.SceneType,
			Config:     sc.Config,
			Status:     sc.Status,
			Sort:       sc.Sort,
			Remark:     sc.Remark,
			CreateTime: int(sc.CreateTime),
			UpdateTime: int(sc.UpdateTime),
		})
	}

	return &api.ExperienceSceneListRes{
		List:  list,
		Total: total,
	}, nil
}

func (s *sExperienceScene) Detail(ctx context.Context, id uint64) (*api.ExperienceSceneDetailRes, error) {
	var scene *entity.ExperienceScene
	if err := dao.ExperienceScene.Ctx(ctx).Where("id", id).Scan(&scene); err != nil {
		return nil, err
	}
	if scene == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "体验场景不存在")
	}

	return &api.ExperienceSceneDetailRes{
		ExperienceSceneListItem: api.ExperienceSceneListItem{
			Id:         scene.Id,
			SceneName:  scene.SceneName,
			SceneType:  scene.SceneType,
			Config:     scene.Config,
			Status:     scene.Status,
			Sort:       scene.Sort,
			Remark:     scene.Remark,
			CreateTime: int(scene.CreateTime),
			UpdateTime: int(scene.UpdateTime),
		},
	}, nil
}

func (s *sExperienceScene) Save(ctx context.Context, in *api.ExperienceSceneSaveReq) (uint64, error) {
	if in.Config != "" && !gjson.Valid(in.Config) {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "场景配置必须为有效的JSON格式")
	}

	now := utility.NowUnix()
	data := do.ExperienceScene{
		SceneName: in.SceneName,
		SceneType: in.SceneType,
		Config:    in.Config,
		Status:    in.Status,
		Sort:      in.Sort,
		Remark:    in.Remark,
		UpdateTime: now,
	}

	if in.Id == 0 {
		data.CreateTime = now
		r, err := dao.ExperienceScene.Ctx(ctx).Data(data).OmitNil().Insert()
		if err != nil {
			return 0, err
		}
		lastId, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}
		return uint64(lastId), nil
	}

	_, err := dao.ExperienceScene.Ctx(ctx).Data(data).OmitNil().Where("id", in.Id).Update()
	if err != nil {
		return 0, err
	}
	return in.Id, nil
}

func (s *sExperienceScene) Delete(ctx context.Context, id uint64) error {
	_, err := dao.ExperienceScene.Ctx(ctx).Where("id", id).Delete()
	return err
}
