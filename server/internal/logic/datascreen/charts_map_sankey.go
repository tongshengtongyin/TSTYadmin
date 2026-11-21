package datascreen

import (
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"

	api "xygo/api/admin"
	"xygo/internal/library/contexts"
	"xygo/internal/middleware"
)

func (s *sDataScreen) GetMap(ctx context.Context) (*api.DataScreenMapRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "map")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenMapRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	query := db.Model("xy_admin_dept d").
		LeftJoin("xy_school_info s", "s.dept_id = d.id AND s.status = 1").
		Where("d.dept_type IN (3,4,5)").
		Where("d.status", 1).
		Fields("d.name, d.region_code, COUNT(s.id) as school_count").
		Group("d.id")

	if visibleDeptIds != nil {
		query = query.Where("d.id", visibleDeptIds)
	}

	records, _ := query.All()

	list := make([]api.DataScreenMapItem, 0, len(records))
	for _, r := range records {
		name := r["name"].String()
		count := r["school_count"].Int()
		regionCode := r["region_code"].String()
		coords := getLiangshanCoords(regionCode)
		if coords != nil && count > 0 {
			list = append(list, api.DataScreenMapItem{
				Name:  name,
				Value: []float64{coords[0], coords[1], float64(count)},
			})
		}
	}

	res := &api.DataScreenMapRes{List: list}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetSankey(ctx context.Context) (*api.DataScreenSankeyRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "sankey")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenSankeyRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	query := db.Model("xy_learning_progress lp").
		LeftJoin("xy_learning_unit u", "u.id = lp.unit_id").
		LeftJoin("xy_learning_level l", "l.id = lp.level_id").
		LeftJoin("xy_child c", "c.id = lp.child_id").
		Where("c.status", 1).
		Fields("u.unit_name, l.level_name, COUNT(DISTINCT lp.child_id) as student_count").
		Group("u.id, l.id")

	if visibleDeptIds != nil {
		query = query.Where("c.school_dept_id", visibleDeptIds)
	}

	records, _ := query.All()

	nodeSet := make(map[string]bool)
	nodes := make([]api.DataScreenSankeyNode, 0)
	links := make([]api.DataScreenSankeyLink, 0)

	for _, r := range records {
		unitName := r["unit_name"].String()
		levelName := r["level_name"].String()
		count := r["student_count"].Int()

		if unitName == "" || levelName == "" {
			continue
		}

		if !nodeSet[unitName] {
			nodeSet[unitName] = true
			nodes = append(nodes, api.DataScreenSankeyNode{Name: unitName})
		}
		if !nodeSet[levelName] {
			nodeSet[levelName] = true
			nodes = append(nodes, api.DataScreenSankeyNode{Name: levelName})
		}

		links = append(links, api.DataScreenSankeyLink{
			Source: unitName,
			Target: levelName,
			Value:  count,
		})
	}

	res := &api.DataScreenSankeyRes{
		Data:  nodes,
		Links: links,
	}
	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func getLiangshanCoords(regionCode string) []float64 {
	coords := map[string][]float64{
		"513401": {102.2645, 27.8952},
		"513422": {101.5270, 26.8550},
		"513423": {102.1770, 28.0500},
		"513424": {103.2680, 27.8950},
		"513425": {102.5470, 27.7450},
		"513426": {102.8350, 27.0650},
		"513427": {102.7150, 27.8950},
		"513428": {103.7150, 28.1150},
		"513429": {104.2550, 27.8950},
		"513430": {102.8350, 28.3150},
		"513431": {103.2680, 27.8950},
		"513432": {103.2680, 28.3150},
		"513433": {102.8350, 27.8950},
		"513434": {102.8350, 28.3150},
		"513435": {102.8350, 27.8950},
		"513436": {102.8350, 28.3150},
		"513437": {102.8350, 27.8950},
	}
	if c, ok := coords[regionCode]; ok {
		return c
	}
	return nil
}

func (s *sDataScreen) getUserDeptId(ctx context.Context) uint64 {
	return contexts.GetDeptId(ctx)
}

func (s *sDataScreen) getUserDeptType(ctx context.Context) int {
	user := contexts.GetUser(ctx)
	if user == nil {
		return 0
	}
	var dept struct {
		DeptType int `json:"dept_type"`
	}
	_ = g.DB().Model("xy_admin_dept").Where("id", user.DeptId).Scan(&dept)
	return dept.DeptType
}