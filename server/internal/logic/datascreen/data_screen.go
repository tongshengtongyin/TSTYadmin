package datascreen

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	api "xygo/api/admin"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/middleware"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

const (
	cachePrefix = "data_screen:"
	cacheTTL    = 300
)

type sDataScreen struct{}

func init() {
	service.RegisterDataScreen(New())
}

func New() *sDataScreen {
	return &sDataScreen{}
}

func (s *sDataScreen) GetOverview(ctx context.Context) (*api.DataScreenOverviewRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	cacheKey := s.buildCacheKey(ctx, "overview")
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenOverviewRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)
	db := g.DB()

	schoolCount, _ := db.Model("xy_school_info").Where("status", 1).Where(s.buildDeptCond(visibleDeptIds, "dept_id")).Count()
	childCount, _ := db.Model("xy_child").Where("status", 1).Where(s.buildDeptCond(visibleDeptIds, "school_dept_id")).Count()
	teacherCount, _ := db.Model("xy_teacher").Where("status", 1).Where(s.buildDeptCond(visibleDeptIds, "school_dept_id")).Count()
	classCount, _ := db.Model("xy_class_info").Where("status", 1).Where(s.buildDeptCond(visibleDeptIds, "school_dept_id")).Count()
	parentCount, _ := db.Model("xy_parent").Where("status", 1).Count()

	activeChildCount := 0
	totalLearningMinutes := 0
	totalStars := 0
	var avgScore float64

	statsQuery := db.Model("xy_child_learning_stats").
		LeftJoin("xy_child", "xy_child.id = xy_child_learning_stats.child_id").
		Where("xy_child.status", 1).
		Fields("xy_child_learning_stats.total_minutes, xy_child_learning_stats.total_stars, xy_child_learning_stats.avg_score, xy_child_learning_stats.last_learning_date")

	if visibleDeptIds != nil {
		statsQuery = statsQuery.Where("xy_child.school_dept_id", visibleDeptIds)
	}

	statsRecords, _ := statsQuery.All()

	if len(statsRecords) > 0 {
		totalScore := 0.0
		threshold := gtime.Now().AddDate(0, 0, -30).Time
		for _, record := range statsRecords {
			totalLearningMinutes += record["total_minutes"].Int()
			totalStars += record["total_stars"].Int()
			totalScore += record["avg_score"].Float64()
			lastDate := record["last_learning_date"].Time()
			if !lastDate.IsZero() && lastDate.After(threshold) {
				activeChildCount++
			}
		}
		avgScore = totalScore / float64(len(statsRecords))
	}

	coverageRate := 0.0
	if childCount > 0 {
		coverageRate = float64(activeChildCount) / float64(childCount) * 100
	}

	avgLearningMinutes := 0
	if activeChildCount > 0 {
		avgLearningMinutes = totalLearningMinutes / activeChildCount
	}

	res := &api.DataScreenOverviewRes{
		SchoolCount:          schoolCount,
		ChildCount:           childCount,
		ActiveChildCount:     activeChildCount,
		CoverageRate:         coverageRate,
		AvgLearningMinutes:   avgLearningMinutes,
		TotalLearningMinutes: totalLearningMinutes,
		TeacherCount:         teacherCount,
		ClassCount:           classCount,
		ParentCount:          parentCount,
		AvgScore:             avgScore,
		TotalStars:           totalStars,
	}

	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetRegionRank(ctx context.Context, deptType int) (*api.DataScreenRegionRankRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	if deptType < 2 || deptType > 6 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "deptType取值范围2-6")
	}

	cacheKey := s.buildCacheKey(ctx, fmt.Sprintf("region_rank_%d", deptType))
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenRegionRankRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	userDeptId := contexts.GetDeptId(ctx)
	visibleDeptIds := middleware.GetVisibleDeptIds(ctx)

	var deptIds []uint64
	if visibleDeptIds != nil {
		deptIds = visibleDeptIds
	} else {
		var ids []uint64
		_ = dao.AdminDeptClosure.Ctx(ctx).Fields("descendant").Where("ancestor", userDeptId).Scan(&ids)
		deptIds = ids
	}

	if len(deptIds) == 0 {
		deptIds = []uint64{userDeptId}
	}

	var depts []*entity.AdminDept
	_ = dao.AdminDept.Ctx(ctx).
		Where("dept_type", deptType).
		Where("id", deptIds).
		Where("status", 1).
		Order("id").
		Scan(&depts)

	rankList := make([]api.RegionRankItem, 0, len(depts))
	for _, dept := range depts {
		item := s.buildRegionRankItem(ctx, dept)
		rankList = append(rankList, item)
	}

	res := &api.DataScreenRegionRankRes{
		DeptType: deptType,
		RankList: rankList,
	}

	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) GetSchoolRank(ctx context.Context, deptId uint64) (*api.DataScreenSchoolRankRes, error) {
	if err := s.checkPermission(ctx); err != nil {
		return nil, err
	}

	if deptId == 0 {
		deptId = contexts.GetDeptId(ctx)
	}

	cacheKey := s.buildCacheKey(ctx, fmt.Sprintf("school_rank_%d", deptId))
	if data, err := g.Redis().Get(ctx, cacheKey); err == nil && data != nil && !data.IsEmpty() {
		var res api.DataScreenSchoolRankRes
		if json.Unmarshal(data.Bytes(), &res) == nil {
			return &res, nil
		}
	}

	var schoolDepts []*entity.AdminDept
	_ = dao.AdminDept.Ctx(ctx).
		Where("dept_type", 6).
		Where("status", 1).
		Where("parent_id", deptId).
		Order("id").
		Scan(&schoolDepts)

	if len(schoolDepts) == 0 {
		var descendantIds []uint64
		_ = dao.AdminDeptClosure.Ctx(ctx).Fields("descendant").Where("ancestor", deptId).Scan(&descendantIds)
		if len(descendantIds) > 0 {
			_ = dao.AdminDept.Ctx(ctx).
				Where("dept_type", 6).
				Where("status", 1).
				Where("id", descendantIds).
				Order("id").
				Scan(&schoolDepts)
		}
	}

	rankList := make([]api.SchoolRankItem, 0, len(schoolDepts))
	for _, dept := range schoolDepts {
		item := s.buildSchoolRankItem(ctx, dept)
		rankList = append(rankList, item)
	}

	res := &api.DataScreenSchoolRankRes{
		RankList: rankList,
	}

	s.setCache(ctx, cacheKey, res)
	return res, nil
}

func (s *sDataScreen) buildRegionRankItem(ctx context.Context, dept *entity.AdminDept) api.RegionRankItem {
	db := g.DB()
	childCount, _ := db.Model("xy_child").Where("status", 1).Where("school_dept_id", dept.Id).Count()
	schoolCount, _ := db.Model("xy_school_info").Where("status", 1).Where("dept_id", dept.Id).Count()

	var descendantIds []uint64
	_ = dao.AdminDeptClosure.Ctx(ctx).Fields("descendant").Where("ancestor", dept.Id).Scan(&descendantIds)

	activeChildCount := 0
	totalMinutes := 0
	totalStars := 0
	var avgScore float64

	if len(descendantIds) > 0 {
		statsRecords, _ := db.Model("xy_child_learning_stats").
			LeftJoin("xy_child", "xy_child.id = xy_child_learning_stats.child_id").
			Where("xy_child.status", 1).
			Where("xy_child.school_dept_id", descendantIds).
			Fields("xy_child_learning_stats.total_minutes, xy_child_learning_stats.total_stars, xy_child_learning_stats.avg_score, xy_child_learning_stats.last_learning_date").
			All()

		if len(statsRecords) > 0 {
			totalScore := 0.0
			threshold := gtime.Now().AddDate(0, 0, -30).Time
			for _, record := range statsRecords {
				totalMinutes += record["total_minutes"].Int()
				totalStars += record["total_stars"].Int()
				totalScore += record["avg_score"].Float64()
				lastDate := record["last_learning_date"].Time()
				if !lastDate.IsZero() && lastDate.After(threshold) {
					activeChildCount++
				}
			}
			avgScore = totalScore / float64(len(statsRecords))
		}
	}

	coverageRate := 0.0
	if childCount > 0 {
		coverageRate = float64(activeChildCount) / float64(childCount) * 100
	}

	avgLearningMinutes := 0
	if activeChildCount > 0 {
		avgLearningMinutes = totalMinutes / activeChildCount
	}

	return api.RegionRankItem{
		DeptId:             dept.Id,
		DeptName:           dept.Name,
		SchoolCount:        schoolCount,
		ChildCount:         childCount,
		ActiveChildCount:   activeChildCount,
		CoverageRate:       coverageRate,
		AvgLearningMinutes: avgLearningMinutes,
		AvgScore:           avgScore,
		TotalStars:         totalStars,
	}
}

func (s *sDataScreen) buildSchoolRankItem(ctx context.Context, dept *entity.AdminDept) api.SchoolRankItem {
	db := g.DB()
	childCount, _ := db.Model("xy_child").Where("status", 1).Where("school_dept_id", dept.Id).Count()
	classCount, _ := db.Model("xy_class_info").Where("status", 1).Where("school_dept_id", dept.Id).Count()

	activeChildCount := 0
	totalMinutes := 0
	totalStars := 0
	var avgScore float64

	statsRecords, _ := db.Model("xy_child_learning_stats").
		LeftJoin("xy_child", "xy_child.id = xy_child_learning_stats.child_id").
		Where("xy_child.status", 1).
		Where("xy_child.school_dept_id", dept.Id).
		Fields("xy_child_learning_stats.total_minutes, xy_child_learning_stats.total_stars, xy_child_learning_stats.avg_score, xy_child_learning_stats.last_learning_date").
		All()

	if len(statsRecords) > 0 {
		totalScore := 0.0
		threshold := gtime.Now().AddDate(0, 0, -30).Time
		for _, record := range statsRecords {
			totalMinutes += record["total_minutes"].Int()
			totalStars += record["total_stars"].Int()
			totalScore += record["avg_score"].Float64()
			lastDate := record["last_learning_date"].Time()
			if !lastDate.IsZero() && lastDate.After(threshold) {
				activeChildCount++
			}
		}
		avgScore = totalScore / float64(len(statsRecords))
	}

	coverageRate := 0.0
	if childCount > 0 {
		coverageRate = float64(activeChildCount) / float64(childCount) * 100
	}

	avgLearningMinutes := 0
	if activeChildCount > 0 {
		avgLearningMinutes = totalMinutes / activeChildCount
	}

	return api.SchoolRankItem{
		SchoolDeptId:       dept.Id,
		SchoolName:         dept.Name,
		ChildCount:         childCount,
		ActiveChildCount:   activeChildCount,
		CoverageRate:       coverageRate,
		AvgLearningMinutes: avgLearningMinutes,
		AvgScore:           avgScore,
		TotalStars:         totalStars,
		ClassCount:         classCount,
	}
}

func (s *sDataScreen) checkPermission(ctx context.Context) error {
	user := contexts.GetUser(ctx)
	if user == nil {
		return gerror.NewCode(consts.CodeNotAuthorized, "未登录")
	}

	if consts.IsSuperRole(user.RoleKey) {
		return nil
	}

	var dept *entity.AdminDept
	if err := dao.AdminDept.Ctx(ctx).Where("id", user.DeptId).Scan(&dept); err != nil {
		return err
	}
	if dept == nil {
		return gerror.NewCode(consts.CodeDataNotFound, "部门不存在")
	}

	if dept.DeptType > 4 {
		return gerror.NewCode(consts.CodeNoPermission, "仅区级及以上管理员可访问数据大屏")
	}

	return nil
}

func (s *sDataScreen) buildDeptCond(visibleDeptIds []uint64, column string) string {
	if visibleDeptIds == nil {
		return "1=1"
	}
	if len(visibleDeptIds) == 0 {
		return "1=0"
	}
	return fmt.Sprintf("%s IN (%s)", column, joinUint64s(visibleDeptIds))
}

func joinUint64s(ids []uint64) string {
	result := ""
	for i, id := range ids {
		if i > 0 {
			result += ","
		}
		result += fmt.Sprintf("%d", id)
	}
	return result
}

func (s *sDataScreen) buildCacheKey(ctx context.Context, suffix string) string {
	userId := contexts.GetUserId(ctx)
	return fmt.Sprintf("%s%d_%s", cachePrefix, userId, suffix)
}

func (s *sDataScreen) setCache(ctx context.Context, key string, res any) {
	data, err := json.Marshal(res)
	if err != nil {
		return
	}
	_ = g.Redis().SetEX(ctx, key, string(data), int64(cacheTTL))
}
