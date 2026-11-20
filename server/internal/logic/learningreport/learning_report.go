package learningreport

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	api "xygo/api/admin"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

type sLearningReport struct{}

func init() {
	service.RegisterLearningReport(New())
}

func New() *sLearningReport {
	return &sLearningReport{}
}

func (s *sLearningReport) GetChildReport(ctx context.Context, childId uint64) (*api.LearningReportRes, error) {
	var child *entity.Child
	if err := dao.Child.Ctx(ctx).Where("id", childId).Scan(&child); err != nil {
		return nil, err
	}
	if child == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "幼儿不存在")
	}

	var stats *entity.ChildLearningStats
	_ = dao.ChildLearningStats.Ctx(ctx).Where("child_id", childId).Scan(&stats)

	res := &api.LearningReportRes{
		ChildId:   childId,
		ChildName: child.FullName,
	}

	if stats != nil {
		res.TotalLessons = stats.TotalLessons
		res.TotalStars = stats.TotalStars
		res.AvgScore = int(stats.AvgScore)
		res.TotalMinutes = stats.TotalMinutes
		res.ConsecutiveDays = stats.ConsecutiveDays
		res.LongestStreakDays = stats.LongestStreakDays
		res.TotalLevelsCompleted = stats.TotalLevelsCompleted
		res.TotalUnitsCompleted = stats.TotalUnitsCompleted
	}

	var statuses []*entity.ChildLevelStatus
	_ = dao.ChildLevelStatus.Ctx(ctx).Where("child_id", childId).Scan(&statuses)

	levelProgress := make([]api.ReportLevelProgress, 0, len(statuses))
	for _, st := range statuses {
		item := api.ReportLevelProgress{
			LevelId:   st.LevelId,
			Status:    st.Status,
			BestScore: st.BestScore,
			BestStars: st.BestStars,
		}

		var level *entity.LearningLevel
		_ = dao.LearningLevel.Ctx(ctx).Where("id", st.LevelId).Scan(&level)
		if level != nil {
			item.LevelName = level.LevelName
			item.UnitId = level.UnitId

			var unit *entity.LearningUnit
			_ = dao.LearningUnit.Ctx(ctx).Where("id", level.UnitId).Scan(&unit)
			if unit != nil {
				item.UnitName = unit.UnitName
			}
		}

		levelProgress = append(levelProgress, item)
	}
	res.LevelProgress = levelProgress

	return res, nil
}

func (s *sLearningReport) GetClassReport(ctx context.Context, classDeptId uint64) (*api.ClassLearningReportRes, error) {
	var dept *entity.AdminDept
	_ = dao.AdminDept.Ctx(ctx).Where("id", classDeptId).Scan(&dept)

	res := &api.ClassLearningReportRes{
		ClassDeptId: classDeptId,
	}
	if dept != nil {
		res.ClassName = dept.Name
	}

	var children []*entity.Child
	_ = dao.Child.Ctx(ctx).Where("class_dept_id", classDeptId).Where("status", 1).Scan(&children)

	res.TotalChildren = len(children)
	childReports := make([]api.ClassChildReportItem, 0, len(children))
	activeCount := 0
	totalLessons := 0
	totalStars := 0
	totalScore := 0
	totalMinutes := 0

	for _, child := range children {
		var stats *entity.ChildLearningStats
		_ = dao.ChildLearningStats.Ctx(ctx).Where("child_id", child.Id).Scan(&stats)

		item := api.ClassChildReportItem{
			ChildId:   child.Id,
			ChildName: child.FullName,
		}

		if stats != nil {
			item.TotalLessons = stats.TotalLessons
			item.TotalStars = stats.TotalStars
			item.AvgScore = int(stats.AvgScore)
			item.TotalMinutes = stats.TotalMinutes
			item.ConsecutiveDays = stats.ConsecutiveDays

			if stats.TotalLessons > 0 {
				activeCount++
			}
			totalLessons += stats.TotalLessons
			totalStars += stats.TotalStars
			totalScore += int(stats.AvgScore)
			totalMinutes += stats.TotalMinutes
		}

		childReports = append(childReports, item)
	}

	res.ActiveChildren = activeCount
	res.TotalLessons = totalLessons
	res.TotalStars = totalStars
	if activeCount > 0 {
		res.AvgScore = totalScore / activeCount
	}
	res.TotalMinutes = totalMinutes
	res.ChildReports = childReports

	return res, nil
}

func (s *sLearningReport) GetSchoolReport(ctx context.Context, schoolDeptId uint64) (*api.SchoolLearningReportRes, error) {
	var dept *entity.AdminDept
	_ = dao.AdminDept.Ctx(ctx).Where("id", schoolDeptId).Scan(&dept)

	res := &api.SchoolLearningReportRes{
		SchoolDeptId: schoolDeptId,
	}
	if dept != nil {
		res.SchoolName = dept.Name
	}

	var classDepts []*entity.AdminDept
	_ = dao.AdminDept.Ctx(ctx).Where("parent_id", schoolDeptId).Where("dept_type", 8).Scan(&classDepts)

	var allChildren []*entity.Child
	_ = dao.Child.Ctx(ctx).Where("school_dept_id", schoolDeptId).Where("status", 1).Scan(&allChildren)

	res.TotalChildren = len(allChildren)

	classReports := make([]api.SchoolClassReportItem, 0, len(classDepts))
	schoolActive := 0
	schoolLessons := 0
	schoolStars := 0
	schoolScore := 0
	schoolMinutes := 0

	for _, classDept := range classDepts {
		item := api.SchoolClassReportItem{
			ClassDeptId: classDept.Id,
			ClassName:   classDept.Name,
		}

		var classChildren []*entity.Child
		_ = dao.Child.Ctx(ctx).Where("class_dept_id", classDept.Id).Where("status", 1).Scan(&classChildren)
		item.TotalChildren = len(classChildren)

		classActive := 0
		classLessons := 0
		classStars := 0
		classScore := 0
		classMinutes := 0

		for _, child := range classChildren {
			var stats *entity.ChildLearningStats
			_ = dao.ChildLearningStats.Ctx(ctx).Where("child_id", child.Id).Scan(&stats)
			if stats != nil && stats.TotalLessons > 0 {
				classActive++
				classLessons += stats.TotalLessons
				classStars += stats.TotalStars
				classScore += int(stats.AvgScore)
				classMinutes += stats.TotalMinutes
			}
		}

		item.ActiveChildren = classActive
		item.TotalLessons = classLessons
		item.TotalStars = classStars
		if classActive > 0 {
			item.AvgScore = classScore / classActive
		}
		item.TotalMinutes = classMinutes

		schoolActive += classActive
		schoolLessons += classLessons
		schoolStars += classStars
		schoolScore += classScore
		schoolMinutes += classMinutes

		classReports = append(classReports, item)
	}

	res.ActiveChildren = schoolActive
	res.TotalLessons = schoolLessons
	res.TotalStars = schoolStars
	if schoolActive > 0 {
		res.AvgScore = schoolScore / schoolActive
	}
	res.TotalMinutes = schoolMinutes
	res.ClassReports = classReports

	return res, nil
}
