package appauth

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	api "xygo/api/app"
	"xygo/internal/consts"
	"xygo/internal/dao"
	"xygo/internal/library/contexts"
	"xygo/internal/model/entity"
	"xygo/internal/service"
	"xygo/utility"
	"xygo/utility/cache"
)

const (
	tokenBlacklistPrefix = "xygo:app:token:blacklist:"
	accessTokenExpire    = int64(7200)
	refreshTokenExpire   = int64(604800)
)

type AppClaims struct {
	UserId   string `json:"uid"`
	UserType string `json:"utype"`
	DeviceId string `json:"did,omitempty"`
	ClassId  string `json:"cid,omitempty"`
	jwt.RegisteredClaims
}

type sAppAuth struct{}

func init() {
	service.RegisterAppAuth(New())
}

func New() *sAppAuth {
	return &sAppAuth{}
}

func getJwtSecret(ctx context.Context) string {
	val, _ := g.DB().Ctx(ctx).Model("xy_sys_config").Where("config_key", "app_jwt_secret").Value("config_value")
	if val.IsEmpty() {
		return ""
	}
	return val.String()
}

func (s *sAppAuth) generateAccessToken(ctx context.Context, userId, userType, classId string) (string, error) {
	secret := getJwtSecret(ctx)
	now := time.Now()
	claims := &AppClaims{
		UserId:   userId,
		UserType: userType,
		ClassId:  classId,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(accessTokenExpire) * time.Second)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(secret))
}

func (s *sAppAuth) generateRefreshToken(ctx context.Context, userId, userType, deviceId string) (string, error) {
	secret := getJwtSecret(ctx)
	now := time.Now()
	claims := &AppClaims{
		UserId:   userId,
		UserType: userType,
		DeviceId: deviceId,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(refreshTokenExpire) * time.Second)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(secret))
}

func (s *sAppAuth) parseToken(ctx context.Context, token string) (*AppClaims, error) {
	secret := getJwtSecret(ctx)
	parsed, err := jwt.ParseWithClaims(token, &AppClaims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil || !parsed.Valid {
		return nil, fmt.Errorf("token无效或已过期")
	}
	claims, ok := parsed.Claims.(*AppClaims)
	if !ok {
		return nil, fmt.Errorf("token格式错误")
	}
	return claims, nil
}

func (s *sAppAuth) addToBlacklist(ctx context.Context, token string, ttlSeconds int64) {
	fcm := cache.GetFallbackInstance()
	fcm.Set(ctx, tokenBlacklistPrefix+token, "1", ttlSeconds)
}

func (s *sAppAuth) isBlacklisted(ctx context.Context, token string) bool {
	fcm := cache.GetFallbackInstance()
	return fcm.HasKey(ctx, tokenBlacklistPrefix+token)
}

func (s *sAppAuth) ChildLoginByPassword(ctx context.Context, username, password, deviceId, deviceType string) (*api.ChildLoginPasswordRes, error) {
	locked, reason := checkLoginLock(ctx, username)
	if locked {
		return nil, gerror.NewCode(consts.CodeLoginLocked, reason)
	}

	var child *entity.Child
	err := dao.Child.Ctx(ctx).Where("username", username).Scan(&child)
	if err != nil {
		return nil, err
	}
	if child == nil {
		return nil, gerror.NewCode(consts.CodeUserNotExist, "用户名不存在")
	}
	if child.Status != 1 {
		return nil, gerror.NewCode(consts.CodeAccountDisabled, "账号已被禁用")
	}

	if !checkPassword(password, child.PasswordHash) {
		recordLoginFailure(ctx, username)
		return nil, gerror.NewCode(consts.CodeLoginFailed, "用户名或密码错误")
	}

	clearLoginFailure(ctx, username)

	isFirstLogin := true
	var existingDevices []entity.DeviceLogin
	_ = dao.DeviceLogin.Ctx(ctx).Where("user_id", child.Id).Where("user_type", "child").Scan(&existingDevices)
	if len(existingDevices) > 0 {
		isFirstLogin = false
	}

	hasParentBound := false
	parentCount, _ := dao.Parent.Ctx(ctx).Where("child_id", child.Id).Where("status", 1).Count()
	if parentCount > 0 {
		hasParentBound = true
	}

	accessToken, err := s.generateAccessToken(ctx, gconv.String(child.Id), "child", "")
	if err != nil {
		return nil, gerror.NewCode(consts.CodeServerError, "生成Token失败")
	}
	refreshToken, err := s.generateRefreshToken(ctx, gconv.String(child.Id), "child", deviceId)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeServerError, "生成Token失败")
	}

	s.saveDeviceLogin(ctx, gconv.String(child.Id), "child", deviceId, refreshToken)

	res := &api.ChildLoginPasswordRes{
		ChildId:        child.Id,
		Username:       child.Username,
		Nickname:       child.Nickname,
		FullName:       child.FullName,
		Gender:         child.Gender,
		AccessToken:    accessToken,
		RefreshToken:   refreshToken,
		TokenExpiresIn: accessTokenExpire,
		IsFirstLogin:   isFirstLogin,
		HasParentBound: hasParentBound,
	}

	if child.BirthDate != nil {
		res.BirthDate = child.BirthDate.Format("Y-m-d")
		res.AgeYears = calculateAge(child.BirthDate)
	}

	if child.ClassDeptId > 0 {
		var classInfo *entity.ClassInfo
		_ = dao.ClassInfo.Ctx(ctx).Where("dept_id", child.ClassDeptId).Where("status", 1).Scan(&classInfo)
		if classInfo != nil {
			res.ClassId = classInfo.Id
			res.ClassName = getDeptName(ctx, child.ClassDeptId)
			if classInfo.GradeDeptId > 0 {
				res.Grade = getDeptName(ctx, classInfo.GradeDeptId)
			}
			res.SchoolId = child.SchoolDeptId
			if child.SchoolDeptId > 0 {
				res.SchoolName = getDeptName(ctx, child.SchoolDeptId)
			}
			if classInfo.TeacherId > 0 {
				res.TeacherId = classInfo.TeacherId
				var teacher *entity.Teacher
				_ = dao.Teacher.Ctx(ctx).Where("id", classInfo.TeacherId).Scan(&teacher)
				if teacher != nil {
					res.TeacherName = teacher.FullName
				}
			}
		}
	}

	var stats *entity.ChildLearningStats
	_ = dao.ChildLearningStats.Ctx(ctx).Where("child_id", child.Id).Scan(&stats)
	if stats != nil {
		res.Stats = &api.ChildStats{
			TotalStars:           stats.TotalStars,
			CompletedLevels:      stats.TotalLevelsCompleted,
			TotalLearningMinutes: stats.TotalMinutes,
			ConsecutiveDays:      stats.ConsecutiveDays,
			AvgScore:             stats.AvgScore,
		}
	} else {
		res.Stats = &api.ChildStats{}
	}

	return res, nil
}

func (s *sAppAuth) ParentLogin(ctx context.Context, password string) (*api.ParentLoginRes, error) {
	childId := GetAppChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeChildNotLogin, "请先登录幼儿账号")
	}

	var parent *entity.Parent
	err := dao.Parent.Ctx(ctx).Where("child_id", childId).Scan(&parent)
	if err != nil {
		return nil, err
	}
	if parent == nil {
		return nil, gerror.NewCode(consts.CodeParentNotBound, "未绑定家长账号")
	}
	if parent.Status != 1 {
		return nil, gerror.NewCode(consts.CodeParentDisabled, "账号异常")
	}

	if !checkPassword(password, parent.PasswordHash) {
		return nil, gerror.NewCode(consts.CodeParentPasswordError, "密码不正确")
	}

	forceChangePassword := parent.LastLoginTime == 0

	now := time.Now().Unix()
	dao.Parent.Ctx(ctx).Data(g.Map{"last_login_time": now}).Where("id", parent.Id).Update()

	return &api.ParentLoginRes{
		ParentId:            parent.Id,
		ParentName:          parent.FullName,
		Relationship:        parent.Relationship,
		ForceChangePassword: forceChangePassword,
	}, nil
}

func (s *sAppAuth) RefreshToken(ctx context.Context, refreshToken, deviceId string) (*api.RefreshTokenRes, error) {
	claims, err := s.parseToken(ctx, refreshToken)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeRefreshTokenInvalid, "刷新令牌无效")
	}

	if claims.DeviceId != "" && deviceId != "" && claims.DeviceId != deviceId {
		return nil, gerror.NewCode(consts.CodeDeviceMismatch, "设备不匹配")
	}

	s.addToBlacklist(ctx, refreshToken, refreshTokenExpire)

	newAccessToken, err := s.generateAccessToken(ctx, claims.UserId, claims.UserType, claims.ClassId)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeServerError, "生成Token失败")
	}
	newRefreshToken, err := s.generateRefreshToken(ctx, claims.UserId, claims.UserType, deviceId)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeServerError, "生成Token失败")
	}

	s.saveDeviceLogin(ctx, claims.UserId, claims.UserType, deviceId, newRefreshToken)

	return &api.RefreshTokenRes{
		AccessToken:    newAccessToken,
		RefreshToken:   newRefreshToken,
		TokenExpiresIn: accessTokenExpire,
	}, nil
}

func (s *sAppAuth) Logout(ctx context.Context, deviceId string) (*api.LogoutRes, error) {
	tokenStr := contexts.GetData(ctx, "appToken")
	if tokenStr != nil {
		token := gconv.String(tokenStr)
		if token != "" {
			s.addToBlacklist(ctx, token, accessTokenExpire)
		}
	}

	userId := GetAppUserId(ctx)
	userType := GetAppUserType(ctx)
	if userId > 0 {
		dao.DeviceLogin.Ctx(ctx).
			Data(g.Map{"status": "revoked"}).
			Where("user_id", userId).
			Where("user_type", userType).
			Where("device_id", deviceId).
			Update()
	}

	return nil, nil
}

func (s *sAppAuth) VerifyToken(ctx context.Context) (*api.VerifyTokenRes, error) {
	tokenStr := contexts.GetData(ctx, "appToken")
	if tokenStr == nil {
		return &api.VerifyTokenRes{Valid: false}, nil
	}
	token := gconv.String(tokenStr)
	if token == "" {
		return &api.VerifyTokenRes{Valid: false}, nil
	}

	claims, err := s.parseToken(ctx, token)
	if err != nil {
		return &api.VerifyTokenRes{Valid: false}, nil
	}

	if s.isBlacklisted(ctx, token) {
		return &api.VerifyTokenRes{Valid: false}, nil
	}

	var remainingSeconds int64
	var expiresAt int64
	if claims.ExpiresAt != nil {
		remainingSeconds = int64(time.Until(claims.ExpiresAt.Time).Seconds())
		if remainingSeconds < 0 {
			remainingSeconds = 0
		}
		expiresAt = claims.ExpiresAt.Time.Unix()
	}

	return &api.VerifyTokenRes{
		Valid:            true,
		UserId:           claims.UserId,
		UserType:         claims.UserType,
		ExpiresAt:        expiresAt,
		RemainingSeconds: remainingSeconds,
	}, nil
}

func (s *sAppAuth) ChangePassword(ctx context.Context, oldPassword, newPassword, confirmPassword string) (*api.ChangePasswordRes, error) {
	if newPassword != confirmPassword {
		return nil, gerror.NewCode(consts.CodePasswordNotMatch, "两次输入的密码不一致")
	}
	if len(newPassword) < 6 || len(newPassword) > 20 {
		return nil, gerror.NewCode(consts.CodePasswordFormatError, "密码长度应为6-20位")
	}

	userType := GetAppUserType(ctx)
	userId := GetAppUserId(ctx)

	if userType == "child" {
		var child *entity.Child
		dao.Child.Ctx(ctx).Where("id", userId).Scan(&child)
		if child == nil {
			return nil, gerror.NewCode(consts.CodeUserNotFound, "用户不存在")
		}
		if !checkPassword(oldPassword, child.PasswordHash) {
			return nil, gerror.NewCode(consts.CodeOldPasswordError, "原密码不正确")
		}
		newHash, _ := hashPassword(newPassword)
		dao.Child.Ctx(ctx).Data(g.Map{"password_hash": newHash}).Where("id", userId).Update()
	} else {
		var parent *entity.Parent
		dao.Parent.Ctx(ctx).Where("id", userId).Scan(&parent)
		if parent == nil {
			return nil, gerror.NewCode(consts.CodeUserNotFound, "用户不存在")
		}
		if !checkPassword(oldPassword, parent.PasswordHash) {
			return nil, gerror.NewCode(consts.CodeOldPasswordError, "原密码不正确")
		}
		newHash, _ := hashPassword(newPassword)
		dao.Parent.Ctx(ctx).Data(g.Map{"password_hash": newHash}).Where("id", userId).Update()
	}

	return &api.ChangePasswordRes{ChangedAt: utility.NowUnix()}, nil
}

func (s *sAppAuth) ParentChangePassword(ctx context.Context, oldPassword, newPassword, confirmPassword string) (*api.ParentChangePasswordRes, error) {
	childId := GetAppChildId(ctx)
	if childId == 0 {
		return nil, gerror.NewCode(consts.CodeChildNotLogin, "请先登录幼儿账号")
	}
	if newPassword != confirmPassword {
		return nil, gerror.NewCode(consts.CodePasswordNotMatch, "两次输入的密码不一致")
	}
	if len(newPassword) < 6 || len(newPassword) > 20 {
		return nil, gerror.NewCode(consts.CodePasswordFormatError, "密码长度应为6-20位")
	}

	var parent *entity.Parent
	dao.Parent.Ctx(ctx).Where("child_id", childId).Scan(&parent)
	if parent == nil {
		return nil, gerror.NewCode(consts.CodeParentNotBound, "未绑定家长账号")
	}
	if !checkPassword(oldPassword, parent.PasswordHash) {
		return nil, gerror.NewCode(consts.CodeOldPasswordError, "原密码不正确")
	}
	newHash, _ := hashPassword(newPassword)
	dao.Parent.Ctx(ctx).Data(g.Map{"password_hash": newHash}).Where("id", parent.Id).Update()

	return &api.ParentChangePasswordRes{ChangedAt: utility.NowUnix()}, nil
}

func (s *sAppAuth) GetAccountStatus(ctx context.Context, deviceId string) (*api.AccountStatusRes, error) {
	userId := GetAppUserId(ctx)
	userType := GetAppUserType(ctx)

	status := "active"
	isLocked := false

	var devices []entity.DeviceLogin
	dao.DeviceLogin.Ctx(ctx).
		Where("user_id", userId).
		Where("user_type", userType).
		Where("status", "active").
		Scan(&devices)

	var loginDevices []api.LoginDeviceInfo
	var lastLoginAt int64
	for _, d := range devices {
		if int64(d.LastLoginAt) > lastLoginAt {
			lastLoginAt = int64(d.LastLoginAt)
		}
		loginDevices = append(loginDevices, api.LoginDeviceInfo{
			DeviceId:    d.DeviceId,
			DeviceType:  d.DeviceType,
			DeviceModel: d.DeviceName,
			LastLoginAt: int64(d.LastLoginAt),
			IsCurrent:   d.DeviceId == deviceId,
		})
	}

	return &api.AccountStatusRes{
		AccountId:    userId,
		AccountType:  userType,
		Status:       status,
		IsLocked:     isLocked,
		LastLoginAt:  lastLoginAt,
		LoginDevices: loginDevices,
	}, nil
}

func (s *sAppAuth) saveDeviceLogin(ctx context.Context, userId, userType, deviceId, refreshToken string) {
	if deviceId == "" {
		return
	}
	now := time.Now().Unix()
	dao.DeviceLogin.Ctx(ctx).Data(g.Map{
		"user_id":       userId,
		"user_type":     userType,
		"device_id":     deviceId,
		"refresh_token": refreshToken,
		"token_expire":  now + refreshTokenExpire,
		"last_login_at": now,
		"status":        "active",
	}).Insert()
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPassword(password, hash string) bool {
	if hash == "" {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func calculateAge(birthDate *gtime.Time) int {
	if birthDate == nil {
		return 0
	}
	now := time.Now()
	birth := birthDate.Time
	age := now.Year() - birth.Year()
	if now.Month() < birth.Month() || (now.Month() == birth.Month() && now.Day() < birth.Day()) {
		age--
	}
	if age < 0 {
		age = 0
	}
	return age
}

func getDeptName(ctx context.Context, deptId uint64) string {
	if deptId == 0 {
		return ""
	}
	val, _ := g.DB().Ctx(ctx).Model("admin_dept").Where("id", deptId).Value("name")
	return val.String()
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

func GetAppToken(ctx context.Context) string {
	v := contexts.GetData(ctx, "appToken")
	if v == nil {
		return ""
	}
	return gconv.String(v)
}

func ParseAppToken(ctx context.Context, token string) (*AppClaims, error) {
	s := &sAppAuth{}
	return s.parseToken(ctx, token)
}

func IsTokenBlacklisted(ctx context.Context, token string) bool {
	s := &sAppAuth{}
	return s.isBlacklisted(ctx, token)
}

func (s *sAppAuth) Register(ctx context.Context, licenseCode, username, password, confirmPassword, fullName, nickname string, gender int, birthDate string) (*api.RegisterRes, error) {
	if password != confirmPassword {
		return nil, gerror.NewCode(consts.CodePasswordNotMatch, "两次输入的密码不一致")
	}
	if len(password) < 6 || len(password) > 20 {
		return nil, gerror.NewCode(consts.CodePasswordFormatError, "密码长度应为6-20位")
	}

	var regCode *entity.RegistrationCode
	err := dao.RegistrationCode.Ctx(ctx).Where("code", licenseCode).LockUpdate().Scan(&regCode)
	if err != nil {
		return nil, err
	}
	if regCode == nil {
		return nil, gerror.NewCode(consts.CodeLicenseNotFound, "许可码不存在")
	}

	now := time.Now().Unix()
	if regCode.Status == "used" {
		return nil, gerror.NewCode(consts.CodeLicenseUsed, "许可码已被使用")
	}
	if regCode.Status == "revoked" {
		return nil, gerror.NewCode(consts.CodeLicenseRevoked, "许可码已作废")
	}
	if regCode.Status == "expired" || (regCode.ExpireTime > 0 && regCode.ExpireTime < now) {
		return nil, gerror.NewCode(consts.CodeLicenseExpired, "许可码已过期")
	}

	childCount, err := dao.Child.Ctx(ctx).Where("username", username).Count()
	if err != nil {
		return nil, err
	}
	if childCount > 0 {
		return nil, gerror.NewCode(consts.CodeUserAlreadyExist, "用户名已存在")
	}

	birthDateTime, err := gtime.StrToTime(birthDate)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeParamFormatError, "出生日期格式错误")
	}

	newHash, err := hashPassword(password)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeServerError, "密码加密失败")
	}

	var newChildId int64
	err = g.DB().Ctx(ctx).Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model("xy_child").Ctx(ctx).Data(g.Map{
			"username":       username,
			"password_hash":  newHash,
			"full_name":      fullName,
			"nickname":       nickname,
			"gender":         gender,
			"birth_date":     birthDateTime,
			"status":         1,
			"class_dept_id":  0,
			"school_dept_id": 0,
			"create_by":      0,
			"create_time":    now,
			"update_time":    now,
		}).Insert()
		if err != nil {
			return err
		}
		newChildId, err = result.LastInsertId()
		if err != nil {
			return err
		}

		_, err = tx.Model("xy_registration_code").Ctx(ctx).Data(g.Map{
			"status":           "used",
			"used_by_child_id": newChildId,
			"used_at":          now,
			"update_time":      now,
		}).Where("id", regCode.Id).Update()
		return err
	})
	if err != nil {
		return nil, err
	}

	return &api.RegisterRes{
		Success: true,
		ChildId: uint64(newChildId),
		Message: "注册成功",
	}, nil
}
