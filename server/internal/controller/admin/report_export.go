package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) ReportExport(ctx context.Context, req *api.ReportExportReq) (res *api.ReportExportRes, err error) {
	return service.ReportExport().Export(ctx, req)
}
