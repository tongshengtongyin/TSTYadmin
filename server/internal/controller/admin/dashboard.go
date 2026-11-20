package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) DashboardIndex(ctx context.Context, req *api.DashboardIndexReq) (res *api.DashboardIndexRes, err error) {
	return service.Dashboard().GetIndex(ctx)
}
