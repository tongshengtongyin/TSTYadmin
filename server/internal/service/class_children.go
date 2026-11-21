package service

import (
	"context"

	api "xygo/api/admin"
)

type (
	IClassChildren interface {
		List(ctx context.Context, classId uint64, status int, username, fullName string, page, pageSize int) (*api.ClassChildrenListRes, error)
		Add(ctx context.Context, classId, childId uint64) (*api.ClassChildrenAddRes, error)
		Create(ctx context.Context, req *api.ClassChildrenCreateReq) (*api.ClassChildrenCreateRes, error)
		Remove(ctx context.Context, classId, childId uint64) (*api.ClassChildrenRemoveRes, error)
		ChangeStatus(ctx context.Context, classId, childId uint64, status int) (*api.ClassChildrenChangeStatusRes, error)
		ImportTemplate(ctx context.Context, classId uint64) (*api.ClassChildrenImportTemplateRes, error)
		ImportCheck(ctx context.Context, classId uint64, fileBytes []byte) (*api.ClassChildrenImportCheckRes, error)
		ImportCommit(ctx context.Context, classId uint64, importToken string) (*api.ClassChildrenImportCommitRes, error)
		Export(ctx context.Context, classId uint64, childIds []uint64) (*api.ClassChildrenExportRes, error)
	}
)

var (
	localClassChildren IClassChildren
)

func ClassChildren() IClassChildren {
	if localClassChildren == nil {
		panic("implement not found for interface IClassChildren, forgot register?")
	}
	return localClassChildren
}

func RegisterClassChildren(i IClassChildren) {
	localClassChildren = i
}
