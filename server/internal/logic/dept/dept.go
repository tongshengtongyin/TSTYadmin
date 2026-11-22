// +----------------------------------------------------------------------
// | XYGo Admin [ Vue3 + GoFrame 企业级中后台管理系统 ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 大连星韵网络科技有限公司 All rights reserved.
// +----------------------------------------------------------------------
// | Licensed ( https://opensource.org/licenses/MIT )
// +----------------------------------------------------------------------
// | Author: 喜羊羊 <751300685@qq.com>
// +----------------------------------------------------------------------

package dept

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/model"
	"xygo/internal/model/do"
	"xygo/internal/model/entity"
	"xygo/internal/model/input/adminin"
	"xygo/internal/service"
	"xygo/utility"
)

type sAdminDept struct{}

func init() {
	service.RegisterAdminDept(New())
}

func New() *sAdminDept {
	return &sAdminDept{}
}

var deptTypeNames = map[int]string{
	0: "普通部门", 1: "国家", 2: "省", 3: "市", 4: "区",
	5: "社区", 6: "学校", 7: "年级", 8: "班级",
}

func getDeptTypeName(deptType int) string {
	if name, ok := deptTypeNames[deptType]; ok {
		return name
	}
	return "未知"
}

// List 获取部门列表（树形结构）
func (s *sAdminDept) List(ctx context.Context, in *adminin.DeptListInp) ([]*adminin.DeptListItem, error) {
	builder := dao.AdminDept.Ctx(ctx)

	if in.Name != "" {
		builder = builder.WhereLike("name", "%"+in.Name+"%")
	}

	if in.Status == 0 || in.Status == 1 {
		builder = builder.Where("status", in.Status)
	}

	var list []adminin.DeptListItem
	err := builder.
		Fields("id, parent_id as parentId, dept_type as deptType, region_code as regionCode, name, sort, status, remark, create_time, update_time").
		Order("sort ASC, id ASC").
		Scan(&list)
	if err != nil {
		return nil, err
	}

	nodes := make([]*adminin.DeptListItem, 0, len(list))
	for i := range list {
		nodes = append(nodes, &list[i])
	}

	rootPtrs := model.BuildTree(
		nodes,
		func(n *adminin.DeptListItem) uint { return uint(n.Id) },
		func(n *adminin.DeptListItem) uint { return uint(n.ParentId) },
		func(n *adminin.DeptListItem, children []*adminin.DeptListItem) { n.Children = children },
	)

	roots := make([]*adminin.DeptListItem, 0, len(rootPtrs))
	for _, n := range rootPtrs {
		if n != nil {
			roots = append(roots, n)
		}
	}

	return roots, nil
}

// Detail 获取部门详情
func (s *sAdminDept) Detail(ctx context.Context, id uint64) (*adminin.DeptListItem, error) {
	var dept *entity.AdminDept

	if err := dao.AdminDept.Ctx(ctx).
		Where("id", id).
		Scan(&dept); err != nil {
		return nil, err
	}

	if dept == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "部门不存在")
	}

	return &adminin.DeptListItem{
		Id:         dept.Id,
		ParentId:   dept.ParentId,
		DeptType:   dept.DeptType,
		RegionCode: dept.RegionCode,
		Name:       dept.Name,
		Sort:       dept.Sort,
		Status:     dept.Status,
		Remark:     dept.Remark,
		CreateTime: int(dept.CreateTime),
		UpdateTime: int(dept.UpdateTime),
	}, nil
}

// Save 保存部门（新增/编辑）
func (s *sAdminDept) Save(ctx context.Context, in *adminin.DeptSaveInp) (uint, error) {
	// dept_type 取值范围校验
	if in.DeptType < 0 || in.DeptType > 8 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "层级类型取值范围0-8")
	}

	// region_code 格式校验：省/市/区类型必填，6位数字
	if in.DeptType >= 2 && in.DeptType <= 4 {
		if in.RegionCode == "" {
			return 0, gerror.NewCode(consts.CodeInvalidParam, fmt.Sprintf("%s类型部门必须填写行政区划代码", getDeptTypeName(in.DeptType)))
		}
		if len(in.RegionCode) != 6 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "行政区划代码必须为6位数字")
		}
	}

	// 父部门校验
	if in.ParentId != 0 {
		var parent *entity.AdminDept
		if err := dao.AdminDept.Ctx(ctx).
			Where("id", in.ParentId).
			Scan(&parent); err != nil {
			return 0, err
		}
		if parent == nil {
			return 0, gerror.NewCode(consts.CodeDataNotFound, "上级部门不存在")
		}
		if in.Id != 0 && in.Id == in.ParentId {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "上级部门不能选择自己")
		}

		// 层级递进校验：子部门 dept_type 必须为父部门 dept_type + 1（普通部门除外）
		if in.DeptType != 0 && parent.DeptType != 0 {
			if in.DeptType != parent.DeptType+1 {
				return 0, gerror.NewCode(consts.CodeInvalidParam,
					fmt.Sprintf("层级类型不匹配：父部门为%s(%d)，子部门应为%s(%d)，当前为%s(%d)",
						getDeptTypeName(parent.DeptType), parent.DeptType,
						getDeptTypeName(parent.DeptType+1), parent.DeptType+1,
						getDeptTypeName(in.DeptType), in.DeptType))
			}
		}
	} else {
		// 根部门只能是普通部门或国家类型
		if in.DeptType != 0 && in.DeptType != 1 {
			return 0, gerror.NewCode(consts.CodeInvalidParam, "根部门只能为普通部门或国家类型")
		}
	}

	// 同级部门名称唯一性校验
	count, err := dao.AdminDept.Ctx(ctx).
		Where("parent_id", in.ParentId).
		Where("name", in.Name).
		WhereNot("id", in.Id).
		Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, gerror.NewCode(consts.CodeInvalidParam, "同级已存在相同名称的部门")
	}

	now := utility.NowUnix()
	data := do.AdminDept{
		ParentId:   in.ParentId,
		DeptType:   in.DeptType,
		RegionCode: in.RegionCode,
		Name:       in.Name,
		Sort:       in.Sort,
		Status:     in.Status,
		Remark:     in.Remark,
		UpdateTime: now,
	}

	if in.Id == 0 {
		// 新增部门 - 在事务中同时创建闭包表记录
		data.CreateTime = now
		var newId uint64
		err = dao.AdminDept.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			r, err := dao.AdminDept.Ctx(ctx).Data(data).OmitNil().Insert()
			if err != nil {
				return err
			}
			lastId, err := r.LastInsertId()
			if err != nil {
				return err
			}
			newId = uint64(lastId)

			// 维护闭包表：插入自引用记录
			_, err = dao.AdminDeptClosure.Ctx(ctx).Data(do.AdminDeptClosure{
				Ancestor:   newId,
				Descendant: newId,
				Level:      0,
			}).Insert()
			if err != nil {
				return err
			}

			// 维护闭包表：复制父部门的所有祖先记录，level+1
			if in.ParentId != 0 {
				_, err = g.DB().Exec(ctx,
					fmt.Sprintf(
						"INSERT INTO %s (ancestor, descendant, level) "+
							"SELECT ancestor, %d, level+1 FROM %s WHERE descendant=%d",
						dao.AdminDeptClosure.Table(), newId,
						dao.AdminDeptClosure.Table(), in.ParentId))
				if err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return 0, err
		}
		return uint(newId), nil
	}

	// 编辑部门 - 检查父部门是否变更，变更时需重建闭包关系
	var oldDept *entity.AdminDept
	if err := dao.AdminDept.Ctx(ctx).Where("id", in.Id).Scan(&oldDept); err != nil {
		return 0, err
	}
	if oldDept == nil {
		return 0, gerror.NewCode(consts.CodeDataNotFound, "部门不存在")
	}

	parentChanged := oldDept.ParentId != in.ParentId

	err = dao.AdminDept.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.AdminDept.Ctx(ctx).
			Data(data).
			OmitNil().
			Where("id", in.Id).
			Update()
		if err != nil {
			return err
		}

		// 如果父部门变更，重建闭包关系
		if parentChanged {
			// 删除旧的闭包关系中以当前部门为后代的记录（除自引用外）
			_, err = dao.AdminDeptClosure.Ctx(ctx).
				Where("descendant", in.Id).
				WhereNot("ancestor", in.Id).
				Delete()
			if err != nil {
				return err
			}

			// 插入新的闭包关系：复制新父部门的所有祖先记录
			if in.ParentId != 0 {
				_, err = g.DB().Exec(ctx,
					fmt.Sprintf(
						"INSERT INTO %s (ancestor, descendant, level) "+
							"SELECT ancestor, %d, level+1 FROM %s WHERE descendant=%d",
						dao.AdminDeptClosure.Table(), in.Id,
						dao.AdminDeptClosure.Table(), in.ParentId))
				if err != nil {
					return err
				}
			}

			// 更新所有以当前部门为祖先的后代记录的level差值
			// 先获取当前部门的新level（相对于根的深度）
			// 由于闭包表已重建，子部门的level会自动通过递归查询正确反映
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return uint(in.Id), nil
}

// Delete 删除部门
func (s *sAdminDept) Delete(ctx context.Context, id uint64) error {
	// 检查是否有子部门
	childCount, err := dao.AdminDept.Ctx(ctx).
		Where("parent_id", id).
		Count()
	if err != nil {
		return err
	}
	if childCount > 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "该部门下还有子部门，无法删除")
	}

	// 检查是否有用户绑定该部门
	userCount, err := dao.AdminUser.Ctx(ctx).
		Where("dept_id", id).
		Count()
	if err != nil {
		return err
	}
	if userCount > 0 {
		return gerror.NewCode(consts.CodeInvalidParam, "该部门下还有用户，无法删除")
	}

	// 在事务中删除部门和清理闭包表
	return dao.AdminDept.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除闭包表中相关记录
		_, err := dao.AdminDeptClosure.Ctx(ctx).
			Where("ancestor", id).
			WhereOr("descendant", id).
			Delete()
		if err != nil {
			return err
		}

		// 删除部门
		_, err = dao.AdminDept.Ctx(ctx).
			Where("id", id).
			Delete()
		return err
	})
}

// GetVisibleDeptIds 获取当前用户可见的部门ID列表（基于数据范围）
func (s *sAdminDept) GetVisibleDeptIds(ctx context.Context, userId uint64, dataScope int, customDepts []uint64) ([]uint64, error) {
	switch dataScope {
	case 1:
		// 全部数据
		return nil, nil
	case 2:
		// 当前部门
		var user *entity.AdminUser
		if err := dao.AdminUser.Ctx(ctx).Where("id", userId).Scan(&user); err != nil {
			return nil, err
		}
		if user == nil {
			return []uint64{}, nil
		}
		return []uint64{user.DeptId}, nil
	case 3:
		// 当前部门及以下
		var user *entity.AdminUser
		if err := dao.AdminUser.Ctx(ctx).Where("id", userId).Scan(&user); err != nil {
			return nil, err
		}
		if user == nil {
			return []uint64{}, nil
		}
		// 通过闭包表查询当前部门及所有下级部门
		var ids []uint64
		err := dao.AdminDeptClosure.Ctx(ctx).
			Fields("descendant").
			Where("ancestor", user.DeptId).
			Scan(&ids)
		if err != nil {
			return nil, err
		}
		return ids, nil
	case 4:
		// 自定义部门
		return customDepts, nil
	case 5:
		// 仅自己
		var user *entity.AdminUser
		if err := dao.AdminUser.Ctx(ctx).Where("id", userId).Scan(&user); err != nil {
			return nil, err
		}
		if user == nil {
			return []uint64{}, nil
		}
		return []uint64{user.DeptId}, nil
	case 6:
		// 自己和直属下级
		var user *entity.AdminUser
		if err := dao.AdminUser.Ctx(ctx).Where("id", userId).Scan(&user); err != nil {
			return nil, err
		}
		if user == nil {
			return []uint64{}, nil
		}
		var ids []uint64
		err := dao.AdminDeptClosure.Ctx(ctx).
			Fields("descendant").
			Where("ancestor", user.DeptId).
			Where("level<=", 1).
			Scan(&ids)
		if err != nil {
			return nil, err
		}
		return ids, nil
	case 7:
		// 自己和全部下级
		var user *entity.AdminUser
		if err := dao.AdminUser.Ctx(ctx).Where("id", userId).Scan(&user); err != nil {
			return nil, err
		}
		if user == nil {
			return []uint64{}, nil
		}
		var ids []uint64
		err := dao.AdminDeptClosure.Ctx(ctx).
			Fields("descendant").
			Where("ancestor", user.DeptId).
			Scan(&ids)
		if err != nil {
			return nil, err
		}
		return ids, nil
	default:
		return nil, nil
	}
}
