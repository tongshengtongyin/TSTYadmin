package datascreen

import (
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	api "xygo/api/admin"
	"xygo/internal/middleware"
)

func (s *sDataScreen) GetPie(ctx context.Context) (*api.DataScreenPieRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "pie")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenPieRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	userDeptId := s.getUserDeptId(ctx)
	deptType := s.getUserDeptType(ctx)

	var depts []struct {
		Id   uint64 `json:"id"`
		Name string `json:"name"`
	}

	query := db.Model("xy_admin_dept").Where("dept_type", deptType).Where("status", 1)
	if visibleDeptIds != nil {
		query = query.Where("id", visibleDeptIds)
	} else {
		var descendantIds []uint64
		_ = db.Model("xy_admin_dept_closure").Fields("descendant").Where("ancestor", userDeptId).Scan(&descendantIds)
		if len(descendantIds) > 0 {
			query = query.Where("id", descendantIds)
		}
	}
	_ = query.Scan(&depts)

	list := make([]api.DataScreenPieItem, 0, len(depts))
	for _, dept := range depts {
		count, _ := db.Model("xy_school_info").Where("status", 1).Where("dept_id", dept.Id).Count()
		if count > 0 {
			list = append(list, api.DataScreenPieItem{
				Value: count,
				Name:  dept.Name,
			})
		}
	}

	res := &api.DataScreenPieRes{List: list}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetLine(ctx context.Context, days int) (*api.DataScreenLineRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "line")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenLineRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	endTime := gtime.Now().Unix()
	beginTime := gtime.Now().AddDate(0, 0, -days).Unix()

	query := db.Model("xy_learning_progress lp").
		LeftJoin("xy_child c", "c.id = lp.child_id").
		Where("lp.completed_time >= ?", beginTime).
		Where("lp.completed_time < ?", endTime).
		Fields("HOUR(FROM_UNIXTIME(lp.completed_time)) as hour, SUM(lp.duration_seconds) as study_time, COUNT(DISTINCT lp.child_id) as active_count").
		Group("hour")

	if visibleDeptIds != nil {
		query = query.Where("c.school_dept_id", visibleDeptIds)
	}

	records, _ := query.All()

	list := make([]api.DataScreenLineItem, 0, 24)
	hourMap := make(map[int]api.DataScreenLineItem)
	for _, r := range records {
		hourMap[r["hour"].Int()] = api.DataScreenLineItem{
			Hour:        r["hour"].Int(),
			StudyTime:   r["study_time"].Int(),
			ActiveCount: r["active_count"].Int(),
		}
	}
	for h := 0; h < 24; h++ {
		if item, ok := hourMap[h]; ok {
			list = append(list, item)
		} else {
			list = append(list, api.DataScreenLineItem{Hour: h, StudyTime: 0, ActiveCount: 0})
		}
	}

	res := &api.DataScreenLineRes{List: list}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetRadar(ctx context.Context) (*api.DataScreenRadarRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "radar")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenRadarRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	query := db.Model("xy_learning_progress lp").
		LeftJoin("xy_child c", "c.id = lp.child_id").
		LeftJoin("xy_admin_dept d", "d.id = c.class_dept_id").
		Where("c.status", 1).
		Fields("d.name as class_name, AVG(lp.accuracy_score) as accuracy, AVG(lp.fluency_score) as fluency, AVG(lp.tone_score) as tone, AVG(lp.phone_score) as phone, AVG(lp.integrity_score) as integrity").
		Group("c.class_dept_id")

	if visibleDeptIds != nil {
		query = query.Where("c.school_dept_id", visibleDeptIds)
	}

	records, _ := query.All()

	list := make([]api.DataScreenRadarItem, 0, len(records))
	for _, r := range records {
		className := r["class_name"].String()
		if className == "" {
			continue
		}
		list = append(list, api.DataScreenRadarItem{
			Value: []int{
				r["accuracy"].Int(),
				r["fluency"].Int(),
				r["tone"].Int(),
				r["phone"].Int(),
				r["integrity"].Int(),
			},
			Name: className,
		})
	}

	res := &api.DataScreenRadarRes{List: list}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetGauge(ctx context.Context) (*api.DataScreenGaugeRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "gauge")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenGaugeRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	query := db.Model("xy_child_learning_stats cls").
		LeftJoin("xy_child c", "c.id = cls.child_id").
		Where("c.status", 1).
		Fields("AVG(cls.avg_score) as avg_score")

	if visibleDeptIds != nil {
		query = query.Where("c.school_dept_id", visibleDeptIds)
	}

	record, _ := query.One()
	value := record["avg_score"].Float64()

	res := &api.DataScreenGaugeRes{
		Value: value,
		Name:  "综合评分",
	}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetTree(ctx context.Context) (*api.DataScreenTreeRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "tree")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenTreeRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	query := db.Model("xy_admin_dept d").
		LeftJoin("xy_child c", "c.school_dept_id = d.id").
		Where("d.dept_type", 6).
		Where("d.status", 1).
		Where("c.status", 1).
		Fields("d.name, COUNT(c.id) as child_count").
		Group("d.id")

	if visibleDeptIds != nil {
		query = query.Where("d.id", visibleDeptIds)
	}

	records, _ := query.All()

	list := make([]api.DataScreenTreeItem, 0, len(records))
	for _, r := range records {
		name := r["name"].String()
		count := r["child_count"].Int()
		if count > 0 {
			list = append(list, api.DataScreenTreeItem{
				Name:  name,
				Value: count,
			})
		}
	}

	res := &api.DataScreenTreeRes{List: list}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}