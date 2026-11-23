package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) EducationStats(ctx context.Context, req *api.EducationStatsReq) (res *api.EducationStatsRes, err error) {
	return service.EducationStats().GetStats(ctx)
}
