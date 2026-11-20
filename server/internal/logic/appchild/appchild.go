package appchild

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	api "xygo/api/app"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/service"
	"xygo/utility"
)

type sAppChild struct{}

func init() {
	service.RegisterAppChild(New())
}

func New() *sAppChild {
	return &sAppChild{}
}

func getChildId(ctx context.Context) uint64 {
	childId := contexts.GetDataUint64(ctx, "appChildId")
	if childId > 0 {
		return childId
	}
	parentId := contexts.GetDataUint64(ctx, "appParentId")
	if parentId > 0 {
		var parent *entity.Parent
		_ = dao.Parent.Ctx(ctx).Where("id", parentId).Scan(&parent)
		if parent != nil {
			return parent.ChildId
		}
	}
	return 0
}

func (s *sAppChild) GetProfile(ctx context.Context) (*api.ChildProfileRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	var child *entity.Child
	err := dao.Child.Ctx(ctx).Where("id", childId).Scan(&child)
	if err != nil {
		return nil, err
	}
	if child == nil {
		return nil, gerror.NewCode(consts.CodeUserNotFound, "用户不存在")
	}

	res := &api.ChildProfileRes{
		ChildId:  child.Id,
		Username: child.Username,
		Nickname: child.Nickname,
		FullName: child.FullName,
		Gender:   child.Gender,
	}

	if child.BirthDate != nil {
		res.BirthDate = child.BirthDate.Format("Y-m-d")
		ageYears := calculateAge(child.BirthDate)
		res.AgeYears = ageYears
	}

	if child.ClassDeptId > 0 {
		var classInfo *entity.ClassInfo
		_ = dao.ClassInfo.Ctx(ctx).Where("dept_id", child.ClassDeptId).Where("status", 1).Scan(&classInfo)
		if classInfo != nil {
			var schoolName string
			if child.SchoolDeptId > 0 {
				var schoolInfo *entity.SchoolInfo
				_ = dao.SchoolInfo.Ctx(ctx).Where("dept_id", child.SchoolDeptId).Where("status", 1).Scan(&schoolInfo)
				if schoolInfo != nil {
					schoolName = getDeptName(ctx, child.SchoolDeptId)
				}
			}

			var teacherName string
			if classInfo.TeacherId > 0 {
				var teacher *entity.Teacher
				_ = dao.Teacher.Ctx(ctx).Where("id", classInfo.TeacherId).Scan(&teacher)
				if teacher != nil {
					teacherName = teacher.FullName
				}
			}

			className := getDeptName(ctx, child.ClassDeptId)
			gradeName := ""
			if classInfo.GradeDeptId > 0 {
				gradeName = getDeptName(ctx, classInfo.GradeDeptId)
			}

			res.ClassInfo = &api.ClassInfo{
				ClassId:     classInfo.Id,
				ClassName:   className,
				Grade:       gradeName,
				SchoolId:    child.SchoolDeptId,
				SchoolName:  schoolName,
				TeacherId:   classInfo.TeacherId,
				TeacherName: teacherName,
			}
		}
	}

	var stats *entity.ChildLearningStats
	_ = dao.ChildLearningStats.Ctx(ctx).Where("child_id", childId).Scan(&stats)
	if stats != nil {
		res.Stats = &api.ChildStats{
			TotalStars:           stats.TotalStars,
			CompletedLevels:      stats.TotalLevelsCompleted,
			TotalLearningMinutes: stats.TotalMinutes,
			ConsecutiveDays:      stats.ConsecutiveDays,
			AvgScore:             stats.AvgScore,
		}
	} else {
		res.Stats = &api.ChildStats{}
	}

	return res, nil
}

func (s *sAppChild) UpdateProfile(ctx context.Context, nickname string) (*api.UpdateChildProfileRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	if len(nickname) > 0 && (len(nickname) < 2 || len(nickname) > 10) {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "昵称长度应为2-10位")
	}

	if nickname == "" {
		var child *entity.Child
		_ = dao.Child.Ctx(ctx).Where("id", childId).Scan(&child)
		if child != nil {
			nickname = child.Nickname
		}
	}

	now := utility.NowUnix()
	_, err := dao.Child.Ctx(ctx).
		Data(g.Map{"nickname": nickname, "update_time": now}).
		Where("id", childId).
		Update()
	if err != nil {
		return nil, err
	}

	return &api.UpdateChildProfileRes{
		Nickname:  nickname,
		UpdatedAt: now,
	}, nil
}

func (s *sAppChild) GetClassRanking(ctx context.Context) (*api.ClassRankingRes, error) {
	childId := getChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "无法确定幼儿身份")
	}

	var child *entity.Child
	_ = dao.Child.Ctx(ctx).Where("id", childId).Scan(&child)
	if child == nil || child.ClassDeptId == 0 {
		return &api.ClassRankingRes{TopList: []api.RankingItem{}}, nil
	}

	var classInfo *entity.ClassInfo
	_ = dao.ClassInfo.Ctx(ctx).Where("dept_id", child.ClassDeptId).Where("status", 1).Scan(&classInfo)
	if classInfo == nil {
		return &api.ClassRankingRes{TopList: []api.RankingItem{}}, nil
	}

	var classmates []*entity.Child
	_ = dao.Child.Ctx(ctx).Where("class_dept_id", child.ClassDeptId).Where("status", 1).Scan(&classmates)
	if len(classmates) == 0 {
		return &api.ClassRankingRes{TopList: []api.RankingItem{}}, nil
	}

	childIds := make([]uint64, 0, len(classmates))
	for _, c := range classmates {
		childIds = append(childIds, c.Id)
	}

	var statsList []*entity.ChildLearningStats
	_ = dao.ChildLearningStats.Ctx(ctx).Where("child_id IN (?)", childIds).Scan(&statsList)

	statsMap := make(map[uint64]int)
	for _, st := range statsList {
		statsMap[st.ChildId] = st.TotalStars
	}

	type rankingEntry struct {
		FullName   string
		Nickname   string
		TotalStars int
	}
	var entries []rankingEntry
	for _, c := range classmates {
		entries = append(entries, rankingEntry{
			FullName:   c.FullName,
			Nickname:   c.Nickname,
			TotalStars: statsMap[c.Id],
		})
	}

	for i := 0; i < len(entries); i++ {
		for j := i + 1; j < len(entries); j++ {
			if entries[j].TotalStars > entries[i].TotalStars {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}

	topCount := 3
	if len(entries) < topCount {
		topCount = len(entries)
	}

	topList := make([]api.RankingItem, 0, topCount)
	for i := 0; i < topCount; i++ {
		topList = append(topList, api.RankingItem{
			FullName:   entries[i].FullName,
			Nickname:   entries[i].Nickname,
			TotalStars: entries[i].TotalStars,
		})
	}

	return &api.ClassRankingRes{TopList: topList}, nil
}

func calculateAge(birthDate *gtime.Time) int {
	if birthDate == nil {
		return 0
	}
	now := time.Now()
	birth := birthDate.Time
	age := now.Year() - birth.Year()
	if now.Month() < birth.Month() || (now.Month() == birth.Month() && now.Day() < birth.Day()) {
		age--
	}
	if age < 0 {
		age = 0
	}
	return age
}

func getDeptName(ctx context.Context, deptId uint64) string {
	if deptId == 0 {
		return ""
	}
	val, _ := g.DB().Ctx(ctx).Model("admin_dept").Where("id", deptId).Value("name")
	return val.String()
}
