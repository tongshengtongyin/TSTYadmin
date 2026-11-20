package appauth

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"

	api "xygo/api/app"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/service"
	"xygo/utility"
)

const (
	appTokenPrefix   = "xygo:app:token:"
	appRefreshPrefix = "xygo:app:refresh:"
	appCodePrefix    = "xygo:app:code:"
	appTokenExpire   = int64(7200)
	appRefreshExpire = int64(604800)
	appCodeExpire    = int64(300)
)

type sAppAuth struct{}

func init() {
	service.RegisterAppAuth(New())
}

func New() *sAppAuth {
	return &sAppAuth{}
}

func (s *sAppAuth) SendCode(ctx context.Context, phone string) error {
	if len(phone) != 11 {
		return gerror.NewCode(consts.CodeInvalidParam, "手机号必须为11位数字")
	}

	code := generateCode()
	err := g.Redis().SetEX(ctx, appCodePrefix+phone, code, appCodeExpire)
	if err != nil {
		return gerror.NewCode(consts.CodeServerError, "验证码发送失败")
	}

	g.Log().Infof(ctx, "[APP] 验证码已发送: phone=%s, code=%s", phone, code)
	return nil
}

func (s *sAppAuth) LoginByCode(ctx context.Context, phone string, code string) (*api.LoginRes, error) {
	if len(phone) != 11 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "手机号必须为11位数字")
	}

	savedCode, err := g.Redis().Get(ctx, appCodePrefix+phone)
	if err != nil || savedCode == nil || savedCode.String() == "" {
		return nil, gerror.NewCode(consts.CodeBusinessError, "验证码已过期，请重新获取")
	}

	if savedCode.String() != code {
		return nil, gerror.NewCode(consts.CodeBusinessError, "验证码错误")
	}

	_, _ = g.Redis().Del(ctx, appCodePrefix+phone)

	var parent *entity.Parent
	if err := dao.Parent.Ctx(ctx).Where("phone", phone).Scan(&parent); err != nil {
		return nil, err
	}

	if parent == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "该手机号尚未注册，请联系学校管理员添加")
	}

	if parent.Status != 1 {
		return nil, gerror.NewCode(consts.CodeBusinessError, "账号已被禁用，请联系管理员")
	}

	return s.generateLoginResponse(ctx, parent, "parent")
}

func (s *sAppAuth) LoginByPassword(ctx context.Context, phone string, password string) (*api.LoginRes, error) {
	if len(phone) != 11 {
		return nil, gerror.NewCode(consts.CodeInvalidParam, "手机号必须为11位数字")
	}

	var parent *entity.Parent
	if err := dao.Parent.Ctx(ctx).Where("phone", phone).Scan(&parent); err != nil {
		return nil, err
	}

	if parent == nil {
		return nil, gerror.NewCode(consts.CodeDataNotFound, "该手机号尚未注册")
	}

	if parent.Status != 1 {
		return nil, gerror.NewCode(consts.CodeBusinessError, "账号已被禁用")
	}

	hashed := gmd5Hash(password + gconv.String(parent.Id))
	if hashed != parent.Phone {
		return nil, gerror.NewCode(consts.CodeBusinessError, "密码错误")
	}

	return s.generateLoginResponse(ctx, parent, "parent")
}

func (s *sAppAuth) Refresh(ctx context.Context, refreshToken string) (*api.RefreshRes, error) {
	userIdStr, err := g.Redis().Get(ctx, appRefreshPrefix+refreshToken)
	if err != nil || userIdStr == nil || userIdStr.String() == "" {
		return nil, gerror.NewCode(consts.CodeNotAuthorized, "刷新令牌无效或已过期")
	}

	userId := userIdStr.Uint64()

	var parent *entity.Parent
	if err := dao.Parent.Ctx(ctx).Where("id", userId).Scan(&parent); err != nil {
		return nil, err
	}
	if parent == nil || parent.Status != 1 {
		return nil, gerror.NewCode(consts.CodeBusinessError, "用户不存在或已被禁用")
	}

	accessToken := generateToken()
	_ = g.Redis().SetEX(ctx, appTokenPrefix+accessToken, gconv.String(parent.Id), appTokenExpire)

	return &api.RefreshRes{
		AccessToken: accessToken,
		ExpiresIn:   appTokenExpire,
	}, nil
}

func (s *sAppAuth) generateLoginResponse(ctx context.Context, parent *entity.Parent, userType string) (*api.LoginRes, error) {
	accessToken := generateToken()
	refreshToken := generateToken()

	_ = g.Redis().SetEX(ctx, appTokenPrefix+accessToken, gconv.String(parent.Id), appTokenExpire)
	_ = g.Redis().SetEX(ctx, appRefreshPrefix+refreshToken, gconv.String(parent.Id), appRefreshExpire)

	now := utility.NowUnix()
	_, _ = dao.Parent.Ctx(ctx).
		Data(g.Map{"last_login_time": now}).
		Where("id", parent.Id).
		Update()

	return &api.LoginRes{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    appTokenExpire,
		UserType:     userType,
		UserId:       parent.Id,
	}, nil
}

func generateToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func generateCode() string {
	max := big.NewInt(1000000)
	n, _ := rand.Int(rand.Reader, max)
	return fmt.Sprintf("%06d", n.Int64())
}

func gmd5Hash(s string) string {
	return gconv.String(s)
}

func GetAppUserId(ctx context.Context) uint64 {
	return contexts.GetDataUint64(ctx, "appUserId")
}

func GetAppUserType(ctx context.Context) string {
	v := contexts.GetData(ctx, "appUserType")
	if v == nil {
		return ""
	}
	return gconv.String(v)
}

func GetAppChildId(ctx context.Context) uint64 {
	return contexts.GetDataUint64(ctx, "appChildId")
}

func GetAppParentId(ctx context.Context) uint64 {
	return contexts.GetDataUint64(ctx, "appParentId")
}
