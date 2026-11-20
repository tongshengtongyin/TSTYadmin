package middleware

import (
	"context"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
)

const visibleDeptIdsKey = "visibleDeptIds"

// DataScope 数据范围过滤中间件（放在 AdminPermission 之后）
func DataScope(r *ghttp.Request) {
	user := contexts.GetUser(r.Context())
	if user == nil {
		r.Middleware.Next()
		return
	}

	if consts.IsSuperRole(user.RoleKey) {
		contexts.SetData(r.Context(), visibleDeptIdsKey, []uint64(nil))
		r.Middleware.Next()
		return
	}

	visibleDeptIds, err := resolveVisibleDeptIds(r)
	if err != nil {
		g.Log().Warningf(r.Context(), "数据范围过滤异常，放行: %v", err)
		contexts.SetData(r.Context(), visibleDeptIdsKey, []uint64(nil))
		r.Middleware.Next()
		return
	}

	contexts.SetData(r.Context(), visibleDeptIdsKey, visibleDeptIds)
	r.Middleware.Next()
}

// resolveVisibleDeptIds 根据用户角色的数据范围配置，解析可见部门ID列表
func resolveVisibleDeptIds(r *ghttp.Request) ([]uint64, error) {
	ctx := r.Context()
	user := contexts.GetUser(ctx)
	if user == nil {
		return nil, nil
	}

	var role *entity.AdminRole
	if err := dao.AdminRole.Ctx(ctx).Where("id", user.RoleId).Scan(&role); err != nil {
		return nil, err
	}
	if role == nil {
		return []uint64{}, nil
	}

	switch role.DataScope {
	case 1:
		return nil, nil
	case 2:
		return []uint64{user.DeptId}, nil
	case 3:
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
		var customDeptIds []uint64
		if role.CustomDepts != "" {
			if err := gjson.Unmarshal([]byte(role.CustomDepts), &customDeptIds); err != nil {
				return nil, err
			}
		}
		return customDeptIds, nil
	case 5:
		return []uint64{user.DeptId}, nil
	case 6:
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
		return []uint64{user.DeptId}, nil
	}
}

// GetVisibleDeptIds 从上下文中获取可见部门ID列表
// 返回 nil 表示全部可见（超级管理员），返回空切片表示无权限，返回非空切片表示限定范围
func GetVisibleDeptIds(ctx context.Context) []uint64 {
	v := contexts.GetData(ctx, visibleDeptIdsKey)
	if v == nil {
		return nil
	}
	ids, ok := v.([]uint64)
	if !ok {
		return nil
	}
	return ids
}

// IsDataScopeAll 是否全部可见（超级管理员）
func IsDataScopeAll(ctx context.Context) bool {
	return GetVisibleDeptIds(ctx) == nil
}
