package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) ClassChildrenList(ctx context.Context, req *api.ClassChildrenListReq) (res *api.ClassChildrenListRes, err error) {
	page := req.Page
	if page == 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	return service.ClassChildren().List(ctx, req.ClassId, req.Status, req.Username, req.FullName, page, pageSize)
}

func (c *ControllerV1) ClassChildrenAdd(ctx context.Context, req *api.ClassChildrenAddReq) (res *api.ClassChildrenAddRes, err error) {
	return service.ClassChildren().Add(ctx, req.ClassId, req.ChildId)
}

func (c *ControllerV1) ClassChildrenCreate(ctx context.Context, req *api.ClassChildrenCreateReq) (res *api.ClassChildrenCreateRes, err error) {
	return service.ClassChildren().Create(ctx, req)
}

func (c *ControllerV1) ClassChildrenRemove(ctx context.Context, req *api.ClassChildrenRemoveReq) (res *api.ClassChildrenRemoveRes, err error) {
	return service.ClassChildren().Remove(ctx, req.ClassId, req.ChildId)
}

func (c *ControllerV1) ClassChildrenChangeStatus(ctx context.Context, req *api.ClassChildrenChangeStatusReq) (res *api.ClassChildrenChangeStatusRes, err error) {
	return service.ClassChildren().ChangeStatus(ctx, req.ClassId, req.ChildId, req.Status)
}

func (c *ControllerV1) ClassChildrenImportTemplate(ctx context.Context, req *api.ClassChildrenImportTemplateReq) (res *api.ClassChildrenImportTemplateRes, err error) {
	return service.ClassChildren().ImportTemplate(ctx, req.ClassId)
}

func (c *ControllerV1) ClassChildrenImportCheck(ctx context.Context, req *api.ClassChildrenImportCheckReq) (res *api.ClassChildrenImportCheckRes, err error) {
	return service.ClassChildren().ImportCheck(ctx, req.ClassId, nil)
}

func (c *ControllerV1) ClassChildrenImportCommit(ctx context.Context, req *api.ClassChildrenImportCommitReq) (res *api.ClassChildrenImportCommitRes, err error) {
	return service.ClassChildren().ImportCommit(ctx, req.ClassId, req.ImportToken)
}

func (c *ControllerV1) ClassChildrenExport(ctx context.Context, req *api.ClassChildrenExportReq) (res *api.ClassChildrenExportRes, err error) {
	return service.ClassChildren().Export(ctx, req.ClassId, req.ChildIds)
}
