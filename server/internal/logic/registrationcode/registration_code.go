package registrationcode

import (
	"context"
	"math/rand"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/service"
)

const (
	codeCharset      = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	codeLength       = 8
	defaultExpireDays = 30
)

type sRegistrationCode struct{}

func init() {
	service.RegisterRegistrationCode(New())
}

func New() *sRegistrationCode {
	return &sRegistrationCode{}
}

func (s *sRegistrationCode) generateCode() string {
	b := make([]byte, codeLength)
	for i := range b {
		b[i] = codeCharset[rand.Intn(len(codeCharset))]
	}
	return string(b)
}

func (s *sRegistrationCode) generateUniqueCode(ctx context.Context) (string, error) {
	for attempts := 0; attempts < 10; attempts++ {
		code := s.generateCode()
		count, err := dao.RegistrationCode.Ctx(ctx).Where("code", code).Count()
		if err != nil {
			return "", err
		}
		if count == 0 {
			return code, nil
		}
	}
	return "", gerror.NewCode(consts.CodeServerError, "许可码生成失败，请重试")
}

func (s *sRegistrationCode) Generate(ctx context.Context, expireDays int) (*service.RegistrationCodeItem, error) {
	if expireDays <= 0 {
		expireDays = defaultExpireDays
	}

	code, err := s.generateUniqueCode(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().Unix()
	expireTime := now + int64(expireDays)*86400
	adminId := contexts.GetUserId(ctx)

	result, err := dao.RegistrationCode.Ctx(ctx).Data(g.Map{
		"code":        code,
		"status":      "unused",
		"expire_time": expireTime,
		"create_by":   adminId,
		"create_time": now,
		"update_time": now,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()

	return &service.RegistrationCodeItem{
		Id:         uint64(id),
		Code:       code,
		Status:     "unused",
		ExpireTime: expireTime,
		CreateBy:   adminId,
		CreateTime: uint(now),
	}, nil
}

func (s *sRegistrationCode) BatchGenerate(ctx context.Context, count, expireDays int) ([]*service.RegistrationCodeItem, error) {
	if expireDays <= 0 {
		expireDays = defaultExpireDays
	}
	if count <= 0 || count > 100 {
		return nil, gerror.NewCode(consts.CodeParamOutOfRange, "生成数量应在1-100之间")
	}

	now := time.Now().Unix()
	expireTime := now + int64(expireDays)*86400
	adminId := contexts.GetUserId(ctx)

	items := make([]*service.RegistrationCodeItem, 0, count)
	rows := make([]g.Map, 0, count)

	for i := 0; i < count; i++ {
		code, err := s.generateUniqueCode(ctx)
		if err != nil {
			return nil, err
		}
		rows = append(rows, g.Map{
			"code":        code,
			"status":      "unused",
			"expire_time": expireTime,
			"create_by":   adminId,
			"create_time": now,
			"update_time": now,
		})
		items = append(items, &service.RegistrationCodeItem{
			Code:       code,
			Status:     "unused",
			ExpireTime: expireTime,
			CreateBy:   adminId,
			CreateTime: uint(now),
		})
	}

	_, err := dao.RegistrationCode.Ctx(ctx).Data(rows).Insert()
	if err != nil {
		return nil, err
	}

	return items, nil
}

func (s *sRegistrationCode) List(ctx context.Context, status string, page, pageSize int) (*service.RegistrationCodeListRes, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	model := dao.RegistrationCode.Ctx(ctx)
	if status != "" && status != "all" {
		model = model.Where("status", status)
	}

	total, err := model.Count()
	if err != nil {
		return nil, err
	}

	var codes []*entity.RegistrationCode
	err = model.Page(page, pageSize).Order("id DESC").Scan(&codes)
	if err != nil {
		return nil, err
	}

	now := time.Now().Unix()
	list := make([]*service.RegistrationCodeItem, 0, len(codes))
	for _, c := range codes {
		item := &service.RegistrationCodeItem{
			Id:            c.Id,
			Code:          c.Code,
			Status:        c.Status,
			ExpireTime:    c.ExpireTime,
			UsedByChildId: c.UsedByChildId,
			UsedAt:        c.UsedAt,
			CreateBy:      c.CreateBy,
			CreateTime:    c.CreateTime,
		}
		if c.Status == "unused" && c.ExpireTime > 0 && c.ExpireTime < now {
			item.Status = "expired"
		}
		list = append(list, item)
	}

	return &service.RegistrationCodeListRes{
		List:     list,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

func (s *sRegistrationCode) Revoke(ctx context.Context, codeId uint64) error {
	var regCode *entity.RegistrationCode
	err := dao.RegistrationCode.Ctx(ctx).Where("id", codeId).Scan(&regCode)
	if err != nil {
		return err
	}
	if regCode == nil {
		return gerror.NewCode(consts.CodeLicenseNotFound, "许可码不存在")
	}
	if regCode.Status == "used" {
		return gerror.NewCode(consts.CodeLicenseUsed, "已使用的许可码不可作废")
	}

	now := time.Now().Unix()
	_, err = dao.RegistrationCode.Ctx(ctx).Data(g.Map{
		"status":      "revoked",
		"update_time": now,
	}).Where("id", codeId).Update()
	return err
}
