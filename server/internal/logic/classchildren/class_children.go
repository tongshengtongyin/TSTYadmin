package classchildren

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"

	api "xygo/api/admin"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

type sClassChildren struct{}

func init() {
	service.RegisterClassChildren(New())
}

func New() *sClassChildren {
	return &sClassChildren{}
}

func (s *sClassChildren) List(ctx context.Context, classId uint64, status int, username, fullName string, page, pageSize int) (*api.ClassChildrenListRes, error) {
	if err := s.checkPermission(ctx, classId); err != nil {
		return nil, err
	}

	var classInfo *entity.ClassInfo
	err := dao.ClassInfo.Ctx(ctx).Where("dept_id", classId).Scan(&classInfo)
	if err != nil {
		return nil, err
	}
	if classInfo == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "班级不存在")
	}

	query := dao.Child.Ctx(ctx).Where("class_dept_id", classId)
	if status > 0 {
		query = query.Where("status", status)
	}
	if username != "" {
		query = query.WhereLike("username", "%"+username+"%")
	}
	if fullName != "" {
		query = query.WhereLike("full_name", "%"+fullName+"%")
	}

	total, err := query.Count()
	if err != nil {
		return nil, err
	}

	var children []entity.Child
	err = query.Page(page, pageSize).OrderDesc("id").Scan(&children)
	if err != nil {
		return nil, err
	}

	list := make([]api.ClassChildrenItem, 0, len(children))
	for _, c := range children {
		list = append(list, api.ClassChildrenItem{
			Id:          c.Id,
			ChildNo:     c.ChildNo,
			Username:    c.Username,
			FullName:    c.FullName,
			Gender:      c.Gender,
			Status:      c.Status,
			AvatarUrl:   c.AvatarUrl,
			ClassDeptId: c.ClassDeptId,
		})
	}

	return &api.ClassChildrenListRes{
		List:  list,
		Total: total,
	}, nil
}

func (s *sClassChildren) Add(ctx context.Context, classId, childId uint64) (*api.ClassChildrenAddRes, error) {
	if err := s.checkPermission(ctx, classId); err != nil {
		return nil, err
	}

	var classInfo *entity.ClassInfo
	err := dao.ClassInfo.Ctx(ctx).Where("dept_id", classId).Scan(&classInfo)
	if err != nil {
		return nil, err
	}
	if classInfo == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "班级不存在")
	}

	if classInfo.CurrentStudents >= classInfo.MaxStudents {
		return nil, gerror.NewCode(consts.CodeClassFull, "班级已满员")
	}

	var child *entity.Child
	err = dao.Child.Ctx(ctx).Where("id", childId).Scan(&child)
	if err != nil {
		return nil, err
	}
	if child == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "幼儿不存在")
	}

	_, err = dao.Child.Ctx(ctx).Where("id", childId).Update(g.Map{
		"class_dept_id":  classId,
		"school_dept_id": classInfo.SchoolDeptId,
	})
	if err != nil {
		return nil, err
	}

	_, err = dao.ClassInfo.Ctx(ctx).Where("dept_id", classId).Increment("current_students", 1)
	if err != nil {
		return nil, err
	}

	return &api.ClassChildrenAddRes{Success: true}, nil
}

func (s *sClassChildren) Create(ctx context.Context, req *api.ClassChildrenCreateReq) (*api.ClassChildrenCreateRes, error) {
	if err := s.checkPermission(ctx, req.ClassId); err != nil {
		return nil, err
	}

	var classInfo *entity.ClassInfo
	err := dao.ClassInfo.Ctx(ctx).Where("dept_id", req.ClassId).Scan(&classInfo)
	if err != nil {
		return nil, err
	}
	if classInfo == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "班级不存在")
	}

	if classInfo.CurrentStudents >= classInfo.MaxStudents {
		return nil, gerror.NewCode(consts.CodeClassFull, "班级已满员")
	}

	if req.IdCard != "" && len(req.IdCard) != 18 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "身份证号必须为18位")
	}

	schoolDeptId := classInfo.SchoolDeptId
	count, err := dao.Child.Ctx(ctx).
		Where("school_dept_id", schoolDeptId).
		Where("child_no", req.ChildNo).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.NewCode(consts.CodeChildNoDuplicate, "同一学校内幼儿编号已存在")
	}

	passwordHash, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	result, err := dao.Child.Ctx(ctx).Insert(g.Map{
		"class_dept_id":  req.ClassId,
		"school_dept_id": schoolDeptId,
		"child_no":       req.ChildNo,
		"username":       req.Username,
		"password_hash":  passwordHash,
		"full_name":      req.FullName,
		"gender":         req.Gender,
		"id_card":        req.IdCard,
		"status":         1,
	})
	if err != nil {
		return nil, err
	}

	childId, _ := result.LastInsertId()

	_, err = dao.ClassInfo.Ctx(ctx).Where("dept_id", req.ClassId).Increment("current_students", 1)
	if err != nil {
		return nil, err
	}

	return &api.ClassChildrenCreateRes{ChildId: uint64(childId)}, nil
}

func (s *sClassChildren) Remove(ctx context.Context, classId, childId uint64) (*api.ClassChildrenRemoveRes, error) {
	if err := s.checkPermission(ctx, classId); err != nil {
		return nil, err
	}

	var child *entity.Child
	err := dao.Child.Ctx(ctx).Where("id", childId).Where("class_dept_id", classId).Scan(&child)
	if err != nil {
		return nil, err
	}
	if child == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "该幼儿不在指定班级中")
	}

	_, err = dao.Child.Ctx(ctx).Where("id", childId).Update(g.Map{
		"class_dept_id": 0,
	})
	if err != nil {
		return nil, err
	}

	_, err = dao.ClassInfo.Ctx(ctx).Where("dept_id", classId).Decrement("current_students", 1)
	if err != nil {
		return nil, err
	}

	return &api.ClassChildrenRemoveRes{Success: true}, nil
}

func (s *sClassChildren) ChangeStatus(ctx context.Context, classId, childId uint64, status int) (*api.ClassChildrenChangeStatusRes, error) {
	if err := s.checkPermission(ctx, classId); err != nil {
		return nil, err
	}

	_, err := dao.Child.Ctx(ctx).
		Where("id", childId).
		Where("class_dept_id", classId).
		Update(g.Map{"status": status})
	if err != nil {
		return nil, err
	}

	return &api.ClassChildrenChangeStatusRes{Success: true}, nil
}

func (s *sClassChildren) checkPermission(ctx context.Context, classDeptId uint64) error {
	return checkClassChildrenPermission(ctx, classDeptId)
}

func hashPassword(password string) (string, error) {
	if len(password) < 6 || len(password) > 20 {
		return "", gerror.NewCode(consts.CodeInvalidParam, "密码长度应为6-20位")
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
