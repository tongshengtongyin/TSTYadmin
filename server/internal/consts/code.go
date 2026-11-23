// +----------------------------------------------------------------------
// | XYGo Admin [ Vue3 + GoFrame 企业级中后台管理系统 ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 大连星韵网络科技有限公司 All rights reserved.
// +----------------------------------------------------------------------
// | Licensed ( https://opensource.org/licenses/MIT )
// +----------------------------------------------------------------------
// | Author: 喜羊羊 <751300685@qq.com>
// +----------------------------------------------------------------------

package consts

import "github.com/gogf/gf/v2/errors/gcode"

// Code 约定：
// - 0            : 成功（gcode.CodeOK）
// - <0           : GoFrame 内置错误码（gcode 内部使用）
// - 50xx/60xx    : 常见通用错误（未登录、无权限、未找到等，复用 gcode 内置）
// - >= 10000     : 我们自定义的业务错误码
//
// 说明：
// - 优先使用这些别名，而不要在业务里直接写数字常量，便于统一维护和注释。

var (
	// CodeOK 成功
	CodeOK = gcode.CodeOK // 0

	// CodeFailed 通用失败（默认错误）
	CodeFailed = gcode.CodeNil // -1

	// CodeNotAuthorized 未登录或登录失效
	CodeNotAuthorized = gcode.CodeNotAuthorized

	// CodeNoPermission 无访问权限（登录了但没有该接口/资源权限）
	CodeNoPermission = gcode.CodeSecurityReason

	// CodeNotFound 路由/资源不存在
	CodeNotFound = gcode.CodeNotFound
)

// 自定义业务错误码示例（>=10000）
// 根据项目需要逐步补充，使用时通过 gerror.NewCode(consts.CodeXXX, "错误提示") 返回给前端。
var (
	// CodeInvalidParam 参数错误
	CodeInvalidParam = gcode.New(10001, "参数错误", nil)

	// CodeDuplicateData 数据重复（唯一键冲突等）
	CodeDuplicateData = gcode.New(10002, "数据已存在", nil)

	// CodeDataNotFound 业务数据不存在
	CodeDataNotFound = gcode.New(10003, "数据不存在", nil)

	// CodeBusinessError 业务逻辑错误（如密码错误、用户已存在等）
	CodeBusinessError = gcode.New(10004, "业务错误", nil)

	// CodeKickedOut 被踢下线（SSO单点登录：其他设备登录 / 管理员强制下线）
	CodeKickedOut = gcode.New(10010, "账号已在其他设备登录", nil)

	// CodeClassFull 班级已满员
	CodeClassFull = gcode.New(10005, "班级已满员", nil)

	// CodeImportTokenInvalid 导入令牌无效或已过期
	CodeImportTokenInvalid = gcode.New(10006, "导入令牌无效或已过期", nil)

	// CodeChildNoDuplicate 同一学校内幼儿编号已存在
	CodeChildNoDuplicate = gcode.New(10007, "同一学校内幼儿编号已存在", nil)

	// CodeNotSuperAdmin 仅超级管理员可使用此功能
	CodeNotSuperAdmin = gcode.New(10008, "仅超级管理员可使用此功能", nil)

	// CodeNotBoundSchool 未绑定该园所
	CodeNotBoundSchool = gcode.New(10009, "未绑定该园所", nil)

	// CodeNotClassTeacher 非该班级授课教师
	CodeNotClassTeacher = gcode.New(10011, "非该班级授课教师", nil)

	// CodeServerError 服务器内部错误
	CodeServerError = gcode.New(50000, "服务器错误", nil)

	// CodeTooManyRequests 请求过于频繁（限流）
	CodeTooManyRequests = gcode.New(42900, "请求过于频繁", nil)
)

// APP端专用错误码（与Java后端对齐）
var (
	CodeDeviceBoundOther    = gcode.New(1004, "此设备已绑定其他账号，请先退出登录", nil)
	CodeLoginLocked         = gcode.New(1013, "密码错误次数过多", nil)
	CodeUserNotExist        = gcode.New(1011, "用户名不存在", nil)
	CodeAccountDisabled     = gcode.New(1005, "账号已被禁用", nil)
	CodeLoginFailed         = gcode.New(1006, "用户名或密码错误", nil)
	CodeNoPermissionApp     = gcode.New(1008, "无权限", nil)
	CodeTokenExpired        = gcode.New(1009, "Token已过期", nil)
	CodeTokenInvalid        = gcode.New(1010, "Token无效", nil)
	CodePasswordError       = gcode.New(1012, "密码错误", nil)
	CodeRefreshTokenInvalid = gcode.New(1021, "刷新令牌无效", nil)
	CodeRefreshTokenExpired = gcode.New(1022, "refreshToken已过期", nil)
	CodeDeviceMismatch      = gcode.New(1023, "设备不匹配", nil)
	CodeIpBlocked           = gcode.New(1030, "访问已被限制", nil)
	CodeLicenseNotFound     = gcode.New(1040, "许可码不存在", nil)
	CodeLicenseUsed         = gcode.New(1041, "许可码已被使用", nil)
	CodeLicenseRevoked      = gcode.New(1042, "许可码已作废", nil)
	CodeLicenseExpired      = gcode.New(1043, "许可码已过期", nil)
	CodeUserAlreadyExist    = gcode.New(1044, "用户名已存在", nil)
	CodeParentPasswordError = gcode.New(2001, "密码不正确", nil)
	CodeParentNotBound      = gcode.New(2002, "未绑定家长账号", nil)
	CodeParentDisabled      = gcode.New(2003, "账号异常", nil)
	CodeChildNotLogin       = gcode.New(2004, "请先登录幼儿账号", nil)
	CodeParamMissing        = gcode.New(2501, "参数缺失", nil)
	CodeParamFormatError    = gcode.New(2502, "参数格式错误", nil)
	CodeParamOutOfRange     = gcode.New(2503, "参数超出范围", nil)
	CodeOldPasswordError    = gcode.New(3001, "原密码不正确", nil)
	CodePasswordFormatError = gcode.New(3002, "密码长度应为6-20位", nil)
	CodePasswordNotMatch    = gcode.New(3003, "两次输入的密码不一致", nil)
	CodeBusinessLogicError  = gcode.New(3004, "业务逻辑错误", nil)
	CodeLevelLocked         = gcode.New(3005, "关卡未解锁", nil)
	CodeNicknameLimit       = gcode.New(3006, "本月昵称修改次数已达上限", nil)
	CodeFileFormatNotSupport = gcode.New(3007, "文件格式不支持", nil)
	CodeFileTooLarge        = gcode.New(3008, "文件大小超出限制", nil)
	CodeSceneNotUnlocked    = gcode.New(3301, "请先完成更多关卡解锁此场景", nil)
	CodeVoiceNotClear       = gcode.New(3303, "没听清楚，请再说一遍", nil)
	CodeVoiceGenFailed      = gcode.New(3305, "语音生成失败，请重试", nil)
	CodeNicknameLength      = gcode.New(3402, "昵称长度应为2-10个字符", nil)
	CodeNoClassInfo         = gcode.New(3403, "暂无班级信息", nil)
	CodeRankingUpdating     = gcode.New(3404, "排名数据更新中", nil)
	CodeParentNotVerified   = gcode.New(3501, "请先验证家长身份", nil)
	CodeNoViewChild         = gcode.New(3502, "无权查看该幼儿信息", nil)
	CodeInvalidDateRange    = gcode.New(3503, "请选择有效的日期范围", nil)
	CodeLevelNotFound       = gcode.New(4003, "关卡不存在", nil)
	CodeUnitNotFound        = gcode.New(4004, "单元不存在", nil)
	CodeUserNotFound        = gcode.New(4002, "用户不存在", nil)
	CodeInternalError       = gcode.New(5000, "服务器内部错误", nil)
	CodeDatabaseError       = gcode.New(5001, "数据库错误", nil)
	CodeExternalServiceError = gcode.New(6001, "外部服务异常", nil)
	CodeXunfeiError         = gcode.New(6002, "讯飞服务异常", nil)
	CodeOssError            = gcode.New(6003, "OSS服务异常", nil)
	CodeSparkError          = gcode.New(6004, "星火服务异常", nil)
	CodeSessionError        = gcode.New(6005, "会话服务异常", nil)
	CodeTtsError            = gcode.New(6006, "TTS服务异常", nil)
)
