package service

import (
	"context"

	api "xygo/api/admin"
)

type (
	IReportExport interface {
		Export(ctx context.Context, req *api.ReportExportReq) (*api.ReportExportRes, error)
	}
)

var (
	localReportExport IReportExport
)

func ReportExport() IReportExport {
	if localReportExport == nil {
		panic("implement not found for interface IReportExport, forgot register?")
	}
	return localReportExport
}

func RegisterReportExport(i IReportExport) {
	localReportExport = i
}
