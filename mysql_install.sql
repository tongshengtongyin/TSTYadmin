-- 童声同音教育管理平台 - 数据库初始化脚本
-- MySQL 8.0.12

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
SET AUTOCOMMIT = 0;
START TRANSACTION;
SET time_zone = "+00:00";

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

-- ============================================================
-- 系统表 DDL
-- ============================================================

CREATE TABLE `xy_admin_chat_message` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '消息ID',
  `session_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '会话ID',
  `sender_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '发送者ID',
  `type` tinyint(4) NOT NULL DEFAULT '1' COMMENT '消息类型:1=文字,2=图片,3=系统消息',
  `content` text NOT NULL COMMENT '消息内容(图片时存URL)',
  `created_at` int(11) NOT NULL DEFAULT '0' COMMENT '发送时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='聊天消息表';

CREATE TABLE `xy_admin_chat_session` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '会话ID',
  `type` tinyint(4) NOT NULL DEFAULT '1' COMMENT '类型:1=单聊,2=群聊',
  `name` varchar(100) NOT NULL DEFAULT '' COMMENT '群名称(单聊为空)',
  `avatar` varchar(255) NOT NULL DEFAULT '' COMMENT '群头像',
  `creator_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '创建者ID',
  `last_message` varchar(500) NOT NULL DEFAULT '' COMMENT '最后消息预览',
  `last_message_time` int(11) NOT NULL DEFAULT '0' COMMENT '最后消息时间戳',
  `member_count` int(11) NOT NULL DEFAULT '0' COMMENT '成员数',
  `created_at` int(11) NOT NULL DEFAULT '0' COMMENT '创建时间',
  `updated_at` int(11) NOT NULL DEFAULT '0' COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='聊天会话表';

CREATE TABLE `xy_admin_chat_session_member` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '主键',
  `session_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '会话ID',
  `user_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '用户ID',
  `role` tinyint(4) NOT NULL DEFAULT '1' COMMENT '角色:1=成员,2=管理员,3=群主',
  `unread_count` int(11) NOT NULL DEFAULT '0' COMMENT '未读消息数',
  `last_read_msg_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '最后已读消息ID',
  `is_muted` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否免打扰:0=否,1=是',
  `is_deleted` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否删除会话:0=否,1=是',
  `joined_at` int(11) NOT NULL DEFAULT '0' COMMENT '加入时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='聊天会话成员表';

CREATE TABLE `xy_admin_dept` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '部门ID',
  `parent_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '上级部门ID',
  `dept_type` int(11) NOT NULL DEFAULT 0 COMMENT '部门类型:1=顶级,2=省级,3=市级,4=区级,5=社区,6=学校,7=年级,8=班级',
  `name` varchar(50) NOT NULL COMMENT '部门名称',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0禁用,1启用',
  `remark` varchar(500) DEFAULT NULL COMMENT '备注',
  `create_by` bigint(20) UNSIGNED DEFAULT '0' COMMENT '创建人',
  `create_time` int(10) UNSIGNED DEFAULT NULL COMMENT '创建时间',
  `update_time` int(10) UNSIGNED DEFAULT NULL COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='部门管理';

CREATE TABLE `xy_admin_dept_closure` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT 'ID',
  `ancestor` bigint(20) UNSIGNED NOT NULL COMMENT '祖先部门ID',
  `descendant` bigint(20) UNSIGNED NOT NULL COMMENT '后代部门ID',
  `level` int(11) NOT NULL DEFAULT '0' COMMENT '层级深度'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='部门闭包表';

CREATE TABLE `xy_admin_field_perm` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '主键',
  `role_id` bigint(20) UNSIGNED NOT NULL COMMENT '角色ID',
  `module` varchar(50) NOT NULL DEFAULT '' COMMENT '模块名称',
  `resource` varchar(100) NOT NULL COMMENT '资源标识',
  `field_name` varchar(100) NOT NULL COMMENT '字段名称',
  `field_label` varchar(100) DEFAULT NULL COMMENT '字段显示名称',
  `perm_type` tinyint(4) NOT NULL DEFAULT '2' COMMENT '权限类型:0=不可见,1=只读,2=可编辑',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0=禁用,1=启用',
  `remark` varchar(255) DEFAULT NULL COMMENT '备注',
  `create_time` int(10) UNSIGNED NOT NULL COMMENT '创建时间',
  `update_time` int(10) UNSIGNED NOT NULL COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='字段权限配置表';

CREATE TABLE `xy_admin_login_log` (
  `id` int(10) UNSIGNED NOT NULL COMMENT '日志ID',
  `user_id` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '管理员ID',
  `username` varchar(64) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '登录账号',
  `ip` varchar(64) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '登录IP',
  `location` varchar(255) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '登录地点',
  `user_agent` varchar(500) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT 'User-Agent',
  `browser` varchar(128) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '浏览器',
  `os` varchar(128) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '操作系统',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态:0=失败 1=成功',
  `message` varchar(255) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '提示消息',
  `created_at` bigint(20) UNSIGNED DEFAULT NULL COMMENT '创建时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='管理员登录日志';

CREATE TABLE `xy_admin_menu` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '菜单ID',
  `parent_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '上级菜单ID',
  `type` tinyint(4) NOT NULL DEFAULT '1' COMMENT '类型:1=目录,2=菜单,3=按钮',
  `title` varchar(50) NOT NULL COMMENT '标题',
  `name` varchar(50) NOT NULL DEFAULT '' COMMENT '前端路由name',
  `path` varchar(100) NOT NULL DEFAULT '' COMMENT '路由路径',
  `component` varchar(100) NOT NULL DEFAULT '' COMMENT '前端组件路径',
  `resource` varchar(50) DEFAULT '' COMMENT '关联的数据资源',
  `icon` varchar(50) NOT NULL DEFAULT '' COMMENT '图标',
  `hidden` tinyint(4) NOT NULL DEFAULT '0' COMMENT '是否隐藏:0=否,1=是',
  `keep_alive` tinyint(4) NOT NULL DEFAULT '0' COMMENT '是否缓存:0=否,1=是',
  `redirect` varchar(100) NOT NULL DEFAULT '' COMMENT '重定向地址',
  `frame_src` varchar(255) NOT NULL DEFAULT '' COMMENT '内嵌iframe地址',
  `perms` text COMMENT '权限点列表(JSON数组)',
  `is_frame` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否内嵌:0=否,1=是',
  `affix` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否固定标签:0=否,1=是',
  `show_badge` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否显示徽章:0=否,1=是',
  `badge_text` varchar(50) NOT NULL DEFAULT '' COMMENT '徽章文本',
  `active_path` varchar(255) NOT NULL DEFAULT '' COMMENT '激活高亮路径',
  `hide_tab` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否隐藏标签:0=否,1=是',
  `is_full_page` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否全屏页面:0=否,1=是',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0=禁用,1=启用',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_by` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '创建人ID',
  `updated_by` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '更新人ID',
  `create_time` int(11) NOT NULL COMMENT '创建时间',
  `update_time` int(11) NOT NULL COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台菜单/权限表';

CREATE TABLE `xy_admin_notice` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '主键',
  `title` varchar(200) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '标题',
  `type` tinyint(1) NOT NULL DEFAULT '1' COMMENT '类型:1=通知,2=公告,3=私信',
  `content` text COLLATE utf8mb4_general_ci COMMENT '内容(HTML)',
  `tag` varchar(50) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '标签',
  `sender_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '发送人ID',
  `receiver_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '接收人ID',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态:1=正常,2=关闭',
  `sort` int(10) NOT NULL DEFAULT '0' COMMENT '排序',
  `remark` varchar(255) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '备注',
  `read_count` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '已读人数',
  `created_at` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '创建时间',
  `updated_at` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='通知消息表';

CREATE TABLE `xy_admin_notice_read` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '主键',
  `notice_id` bigint(20) UNSIGNED NOT NULL COMMENT '通知ID',
  `user_id` bigint(20) UNSIGNED NOT NULL COMMENT '用户ID',
  `read_at` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '阅读时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='通知已读记录表';

CREATE TABLE `xy_admin_operation_log` (
  `id` int(10) UNSIGNED NOT NULL COMMENT '日志ID',
  `user_id` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '操作人ID',
  `username` varchar(64) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '操作人账号',
  `module` varchar(64) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '模块名称',
  `title` varchar(255) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '操作标题',
  `method` varchar(10) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT 'HTTP方法',
  `url` varchar(500) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '请求URL',
  `ip` varchar(64) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '操作IP',
  `location` varchar(255) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '操作地点',
  `user_agent` varchar(500) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT 'User-Agent',
  `request_body` text COLLATE utf8mb4_general_ci COMMENT '请求参数(JSON)',
  `response_body` text COLLATE utf8mb4_general_ci COMMENT '响应结果(JSON)',
  `error_message` varchar(1000) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '错误信息',
  `status` tinyint(1) NOT NULL DEFAULT '1' COMMENT '状态:0=失败 1=成功',
  `elapsed` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '耗时(毫秒)',
  `created_at` bigint(20) UNSIGNED DEFAULT NULL COMMENT '创建时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='管理员操作日志';

CREATE TABLE `xy_admin_post` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '岗位ID',
  `code` varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '岗位编码',
  `name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '岗位名称',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0=禁用,1=启用',
  `remark` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT '' COMMENT '备注',
  `created_by` bigint(20) UNSIGNED DEFAULT '0' COMMENT '创建人ID',
  `updated_by` bigint(20) UNSIGNED DEFAULT '0' COMMENT '更新人ID',
  `create_time` int(10) UNSIGNED DEFAULT '0' COMMENT '创建时间',
  `update_time` int(10) UNSIGNED DEFAULT '0' COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='岗位表';

CREATE TABLE `xy_admin_role` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '角色ID',
  `name` varchar(50) NOT NULL COMMENT '角色名称',
  `key` varchar(50) NOT NULL COMMENT '角色标识',
  `data_scope` tinyint(4) NOT NULL DEFAULT '0' COMMENT '数据范围:0=全部,1=本部门,2=本部门及子,3=仅本人,4=自定义',
  `custom_depts` text COMMENT '自定义数据范围部门ID列表',
  `pid` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '上级角色ID',
  `level` bigint(20) NOT NULL DEFAULT '1' COMMENT '关系树等级',
  `tree` varchar(255) NOT NULL DEFAULT '0' COMMENT '关系树路径',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0=禁用,1=启用',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_by` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '创建人ID',
  `updated_by` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '更新人ID',
  `create_time` int(10) UNSIGNED NOT NULL COMMENT '创建时间',
  `update_time` int(10) UNSIGNED NOT NULL COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台角色表';

CREATE TABLE `xy_admin_role_menu` (
  `role_id` bigint(20) UNSIGNED NOT NULL COMMENT '角色ID',
  `menu_id` bigint(20) UNSIGNED NOT NULL COMMENT '菜单ID'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='角色-菜单关联表';

CREATE TABLE `xy_admin_user` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '管理员ID',
  `username` varchar(50) NOT NULL COMMENT '登录账号',
  `nickname` varchar(50) NOT NULL DEFAULT '' COMMENT '昵称',
  `real_name` varchar(50) DEFAULT NULL COMMENT '真实姓名',
  `password` varchar(255) NOT NULL COMMENT '密码哈希',
  `gender` tinyint(1) NOT NULL DEFAULT '0' COMMENT '性别0保密 1男 2女',
  `salt` varchar(50) NOT NULL DEFAULT '' COMMENT '密码盐',
  `mobile` varchar(20) NOT NULL DEFAULT '' COMMENT '手机号',
  `address` varchar(255) DEFAULT NULL COMMENT '地址',
  `remark` varchar(500) DEFAULT NULL COMMENT '个人简介',
  `email` varchar(100) NOT NULL DEFAULT '' COMMENT '邮箱',
  `avatar` varchar(255) NOT NULL DEFAULT '' COMMENT '头像',
  `dept_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '部门ID',
  `pid` bigint(20) UNSIGNED DEFAULT '0' COMMENT '上级用户ID',
  `is_super` tinyint(4) NOT NULL DEFAULT '0' COMMENT '是否超管:0=否,1=是',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0=禁用,1=启用',
  `last_login_at` bigint(20) UNSIGNED DEFAULT NULL COMMENT 'last login time',
  `last_login_ip` varchar(50) NOT NULL DEFAULT '' COMMENT '最后登录IP',
  `created_by` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '创建人ID',
  `updated_by` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '更新人ID',
  `create_time` int(10) UNSIGNED DEFAULT NULL COMMENT '创建时间',
  `update_time` int(10) UNSIGNED DEFAULT NULL COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台管理员表';

CREATE TABLE `xy_admin_user_post` (
  `user_id` bigint(20) UNSIGNED NOT NULL COMMENT '用户ID',
  `post_id` bigint(20) UNSIGNED NOT NULL COMMENT '岗位ID'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户岗位关联表';

CREATE TABLE `xy_admin_user_role` (
  `user_id` bigint(20) UNSIGNED NOT NULL COMMENT '管理员ID',
  `role_id` bigint(20) UNSIGNED NOT NULL COMMENT '角色ID'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='管理员-角色关联表';

CREATE TABLE `xy_captcha` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `key` varchar(64) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '验证码key(MD5)',
  `code` varchar(64) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '验证码code(MD5)',
  `captcha` text COLLATE utf8mb4_general_ci COMMENT '验证码数据(JSON)',
  `create_time` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '创建时间',
  `expire_time` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '过期时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='点选验证码';

CREATE TABLE `xy_sys_attachment` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT 'ID',
  `topic` varchar(20) NOT NULL DEFAULT '' COMMENT '分组/主题标识',
  `user_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '上传用户ID',
  `url` varchar(255) NOT NULL DEFAULT '' COMMENT '物理路径',
  `width` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '宽度',
  `height` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '高度',
  `name` varchar(120) NOT NULL DEFAULT '' COMMENT '原始名称',
  `size` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '大小(字节)',
  `mimetype` varchar(100) NOT NULL DEFAULT '' COMMENT 'MIME类型',
  `quote` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '引用次数',
  `storage` varchar(50) NOT NULL DEFAULT 'local' COMMENT '存储方式',
  `sha1` varchar(40) NOT NULL DEFAULT '' COMMENT 'sha1摘要',
  `create_time` int(10) UNSIGNED NOT NULL COMMENT '创建时间',
  `update_time` int(10) UNSIGNED NOT NULL COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='附件表';

CREATE TABLE `xy_sys_config` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '主键',
  `group` varchar(64) NOT NULL DEFAULT '' COMMENT '分组标识',
  `group_name` varchar(64) NOT NULL DEFAULT '' COMMENT '分组名称',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '配置项显示名',
  `key` varchar(128) NOT NULL DEFAULT '' COMMENT '配置键(唯一)',
  `value` text COMMENT '配置值',
  `type` varchar(32) NOT NULL DEFAULT 'text' COMMENT '控件类型',
  `options` json DEFAULT NULL COMMENT '组件参数/选项 JSON',
  `rules` json DEFAULT NULL COMMENT '校验规则 JSON',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `allow_del` tinyint(1) NOT NULL DEFAULT '0' COMMENT '允许删除:0=否,1=是',
  `created_by` bigint(20) UNSIGNED DEFAULT NULL COMMENT '创建人',
  `updated_by` bigint(20) UNSIGNED DEFAULT NULL COMMENT '更新人',
  `create_time` int(10) UNSIGNED NOT NULL COMMENT '创建时间',
  `update_time` int(10) UNSIGNED NOT NULL COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='系统配置';

CREATE TABLE `xy_sys_cron` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '任务ID',
  `group_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '分组ID',
  `title` varchar(200) NOT NULL DEFAULT '' COMMENT '任务标题',
  `name` varchar(100) NOT NULL DEFAULT '' COMMENT '任务标识',
  `params` varchar(1000) NOT NULL DEFAULT '' COMMENT '任务参数',
  `pattern` varchar(100) NOT NULL DEFAULT '' COMMENT 'Cron表达式',
  `policy` tinyint(4) NOT NULL DEFAULT '1' COMMENT '策略:1并行,2单例,3单次,4固定次数',
  `count` int(11) NOT NULL DEFAULT '0' COMMENT '固定次数',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
  `remark` varchar(500) NOT NULL DEFAULT '' COMMENT '备注',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0禁用,1启用',
  `created_at` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '创建时间',
  `updated_at` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='定时任务表';

CREATE TABLE `xy_sys_cron_group` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '分组ID',
  `name` varchar(100) NOT NULL DEFAULT '' COMMENT '分组名称',
  `sort` int(11) NOT NULL DEFAULT '0' COMMENT '排序',
  `remark` varchar(500) NOT NULL DEFAULT '' COMMENT '备注',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:0禁用,1启用',
  `created_at` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '创建时间',
  `updated_at` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='定时任务分组表';

CREATE TABLE `xy_sys_cron_log` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '日志ID',
  `cron_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '任务ID',
  `name` varchar(100) NOT NULL DEFAULT '' COMMENT '任务标识',
  `title` varchar(200) NOT NULL DEFAULT '' COMMENT '任务标题',
  `params` varchar(1000) NOT NULL DEFAULT '' COMMENT '执行参数',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态:1成功,2失败',
  `output` text COMMENT '执行输出',
  `err_msg` text COMMENT '错误信息',
  `take_ms` int(11) NOT NULL DEFAULT '0' COMMENT '耗时(毫秒)',
  `created_at` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '执行时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='定时任务执行日志表';

CREATE TABLE `xy_sys_queue_config` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT 'ID',
  `topic` varchar(64) NOT NULL DEFAULT '' COMMENT 'Topic标识',
  `title` varchar(128) NOT NULL DEFAULT '' COMMENT '显示名称',
  `workers` int(11) NOT NULL DEFAULT 1 COMMENT '并行Worker数',
  `max_retry` int(11) NOT NULL DEFAULT 3 COMMENT '最大重试次数',
  `retry_delay_sec` int(11) NOT NULL DEFAULT 0 COMMENT '重试间隔(秒)',
  `status` tinyint(4) NOT NULL DEFAULT 1 COMMENT '状态:0禁用,1启用',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `sort` int(11) NOT NULL DEFAULT 0 COMMENT '排序',
  `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
  `updated_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='消息队列Topic配置';

CREATE TABLE `xy_sys_gen_codes` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '主键',
  `gen_type` tinyint(3) UNSIGNED NOT NULL DEFAULT '10' COMMENT '生成类型:10=普通列表,11=树表',
  `db_name` varchar(50) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '数据库名',
  `table_name` varchar(100) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '数据表名',
  `table_comment` varchar(200) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '表注释',
  `var_name` varchar(100) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '实体名',
  `options` json DEFAULT NULL COMMENT '生成选项(JSON)',
  `status` tinyint(3) UNSIGNED NOT NULL DEFAULT '2' COMMENT '状态:1=已生成,2=未生成',
  `created_at` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '创建时间戳',
  `updated_at` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '更新时间戳'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='代码生成配置主表';

CREATE TABLE `xy_sys_gen_codes_column` (
  `id` bigint(20) UNSIGNED NOT NULL COMMENT '主键',
  `gen_id` bigint(20) UNSIGNED NOT NULL DEFAULT '0' COMMENT '关联gen_codes.id',
  `name` varchar(100) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '数据库字段名',
  `go_name` varchar(100) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT 'Go字段名',
  `ts_name` varchar(100) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT 'TS字段名',
  `db_type` varchar(50) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '数据库类型',
  `go_type` varchar(50) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT 'Go类型',
  `ts_type` varchar(50) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT 'TS类型',
  `comment` varchar(200) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '字段注释',
  `is_pk` tinyint(3) UNSIGNED NOT NULL DEFAULT '0' COMMENT '是否主键',
  `is_required` tinyint(3) UNSIGNED NOT NULL DEFAULT '0' COMMENT '是否必填',
  `is_list` tinyint(3) UNSIGNED NOT NULL DEFAULT '1' COMMENT '表格列显示',
  `is_edit` tinyint(3) UNSIGNED NOT NULL DEFAULT '1' COMMENT '表单编辑显示',
  `is_query` tinyint(3) UNSIGNED NOT NULL DEFAULT '0' COMMENT '搜索条件',
  `query_type` varchar(20) COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'eq' COMMENT '查询方式',
  `design_type` varchar(30) COLLATE utf8mb4_general_ci NOT NULL COMMENT '设计类型',
  `extra` text COLLATE utf8mb4_general_ci COMMENT '扩展配置JSON',
  `form_type` varchar(30) COLLATE utf8mb4_general_ci NOT NULL DEFAULT 'input' COMMENT '表单组件类型',
  `dict_type` varchar(50) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '关联字典',
  `sort` int(10) UNSIGNED NOT NULL DEFAULT '0' COMMENT '排序'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='代码生成字段配置表';

-- ============================================================
-- 系统表数据
-- ============================================================

INSERT INTO `xy_admin_dept` (`id`, `parent_id`, `dept_type`, `name`, `sort`, `status`, `remark`, `create_by`, `create_time`, `update_time`) VALUES
(1, 0, 1, '童声同音', 1, 1, '顶级机构', 0, 1768570149, 1768570149),
(2, 1, 2, '四川省', 1, 1, '省级', 0, 1768570149, 1768570149),
(3, 2, 3, '凉山州', 1, 1, '市级', 0, 1768570149, 1768570149),
(4, 3, 4, '喜德县', 1, 1, '区级', 0, 1768570149, 1768570149);

INSERT INTO `xy_admin_dept_closure` (`id`, `ancestor`, `descendant`, `level`) VALUES
(1, 1, 1, 0),
(2, 1, 2, 1),
(3, 2, 2, 0),
(4, 1, 3, 2),
(5, 2, 3, 1),
(6, 3, 3, 0),
(7, 1, 4, 3),
(8, 2, 4, 2),
(9, 3, 4, 1),
(10, 4, 4, 0);

INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`) VALUES
(1, 0, 1, '教育概览', 'Dashboard', '/dashboard', '/index/index', '', 'ri:pie-chart-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 10, 1, '仪表盘根', 0, 0, 1768549363, 1768549363),
(2, 1, 2, 'menus.education.dashboard', 'Console', 'console', '/education/dashboard', '', 'ri:home-smile-2-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 11, 1, '仪表盘-工作台', 0, 0, 1768549363, 1768549363),
(60, 0, 1, '系统管理', 'System', '/system', '/index/index', '', 'ri:settings-3-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 70, 1, '系统设置和配置', 0, 0, 1768549363, 1768549363),
(61, 140, 2, '后台用户', 'User', 'user', '/system/user', 'admin_user', 'ri:user-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 3, 1, '后台用户管理', 0, 0, 1768549363, 1768549363),
(62, 140, 2, '角色管理', 'Role', 'role', '/system/role', 'admin_role', 'ri:user-settings-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 4, 1, '角色权限管理', 0, 0, 1768549363, 1768549363),
(63, 60, 2, '用户中心', 'UserCenter', 'user-center', '/system/user-center', '', 'ri:user-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 1, 1, '系统-用户中心', 0, 0, 1768549363, 1768549363),
(64, 140, 2, '菜单管理', 'Menus', 'menu', '/system/menu', 'admin_menu', 'ri:menu-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 5, 1, '菜单权限管理', 0, 0, 1768549363, 1768549363),
(65, 60, 2, '系统设置', 'SystemConfig', 'config', '/system/config', 'sys_config', 'ri:settings-3-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 2, 1, '', 0, 0, 1768549363, 1768549363),
(66, 60, 1, '多级菜单', 'Nested', 'nested', '', '', 'ri:menu-unfold-3-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 10, 1, '系统-嵌套', 0, 0, 1768549363, 1768549363),
(67, 66, 2, '菜单1', 'NestedMenu1', 'menu1', '/system/nested/menu1', '', 'ri:align-justify', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 77, 1, '嵌套-1', 0, 0, 1768549363, 1768549363),
(68, 66, 1, '菜单2', 'NestedMenu2', 'menu2', '', '', 'ri:align-justify', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 78, 1, '嵌套-2', 0, 0, 1768549363, 1768549363),
(69, 68, 2, '菜单2-1', 'NestedMenu2-1', 'menu2-1', '/system/nested/menu2', '', 'ri:align-justify', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 79, 1, '嵌套-2-1', 0, 0, 1768549363, 1768549363),
(70, 66, 1, '菜单3', 'NestedMenu3', 'menu3', '', '', 'ri:align-justify', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 80, 1, '嵌套-3', 0, 0, 1768549363, 1768549363),
(71, 70, 2, '菜单3-1', 'NestedMenu3-1', 'menu3-1', '/system/nested/menu3', '', '', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 81, 1, '嵌套-3-1', 0, 0, 1768549363, 1768549363),
(72, 70, 1, '菜单3-2', 'NestedMenu3-2', 'menu3-2', '', '', '', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 82, 1, '嵌套-3-2', 0, 0, 1768549363, 1768549363),
(73, 72, 2, '菜单3-2-1', 'NestedMenu3-2-1', 'menu3-2-1', '/system/nested/menu3/menu3-2', '', '', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 83, 1, '嵌套-3-2-1', 0, 0, 1768549363, 1768549363),
(110, 0, 1, '运维管理', 'Safeguard', '/safeguard', '/index/index', '', 'ri:shield-check-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 120, 1, '运维根', 0, 0, 1768549363, 1768549363),
(111, 110, 2, '服务器监控', 'SafeguardServer', 'server', '/safeguard/server', '', 'ri:hard-drive-3-line', 0, 1, '', '', '[\"GET /admin/monitor/server\"]', 0, 0, 0, '', '', 0, 0, 121, 1, '运维-服务器', 0, 0, 1768549363, 1770644180),
(121, 0, 2, '更新日志', 'ChangeLog', '/change/log', '/change/log', '', 'ri:gamepad-line', 0, 0, '', '', '', 0, 0, 1, 'v3.0.1', '1', 0, 0, 999, 1, '', 0, 0, 1768549363, 1768549363),
(122, 60, 2, '附件管理', 'system/attachment', 'system/attachment', '/system/attachment/index', 'sys_attachment', 'ep:folder-opened', 0, 1, '', '', NULL, 0, 0, 0, '', '', 0, 0, 3, 1, '附件中心与文件管理', 0, 0, 1768549363, 1768549363),
(123, 122, 3, '查看', 'view', '', '', '', '', 0, 0, '', '', '["GET /admin/attachment/list"]', 0, 0, 0, '', '', 0, 0, 1, 1, '', 0, 0, 1768549363, 1768549363),
(124, 122, 3, '编辑', 'edit', '', '', '', '', 0, 0, '', '', '["POST /admin/attachment/edit"]', 0, 0, 0, '', '', 0, 0, 2, 1, '', 0, 0, 1768549363, 1768549363),
(125, 122, 3, '删除', 'delete', '', '', '', '', 0, 0, '', '', '["POST /admin/attachment/delete"]', 0, 0, 0, '', '', 0, 0, 3, 1, '', 0, 0, 1768549363, 1768549363),
(140, 0, 1, '权限管理', 'Auth', '/auth', '/index/index', '', 'ri:admin-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 65, 1, '权限管理模块', 0, 0, 1768549363, 1768549363),
(141, 140, 2, '部门管理', 'Dept', 'dept', '/system/dept', 'admin_dept', 'ri:organization-chart', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 1, 1, '组织架构和部门管理', 0, 0, 1768549363, 1768549363),
(142, 140, 2, '岗位管理', 'Post', 'post', '/system/post', 'admin_post', 'ri:briefcase-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 2, 1, '岗位管理', 0, 0, 1768549363, 1768549363),
(157, 110, 2, '登录日志', 'LoginLog', 'login-log', '/safeguard/login-log', 'admin_login_log', 'ri:login-box-line', 0, 1, '', '', '[\"POST /admin/log/login/list\"]', 0, 0, 0, '', '', 0, 0, 122, 1, '管理员登录日志', 0, 0, 1770615724, 1770615724),
(158, 157, 3, '删除日志', 'batchDel', '', '', 'admin_login_log', '', 0, 0, '', '', '[\"POST /admin/log/login/delete\"]', 0, 0, 0, '', '', 0, 0, 1, 1, '删除登录日志', 0, 0, 1770615724, 1770615724),
(159, 157, 3, '清空日志', 'clear', '', '', 'admin_login_log', '', 0, 0, '', '', '[\"POST /admin/log/login/clear\"]', 0, 0, 0, '', '', 0, 0, 2, 1, '清空登录日志', 0, 0, 1770615724, 1770615724),
(160, 110, 2, '操作日志', 'OperationLog', 'operation-log', '/safeguard/operation-log', 'admin_operation_log', 'ri:file-text-line', 0, 1, '', '', '[\"POST /admin/log/operation/list\"]', 0, 0, 0, '', '', 0, 0, 123, 1, '管理员操作日志', 0, 0, 1770615724, 1770615724),
(161, 160, 3, '查看详情', 'detail', '', '', 'admin_operation_log', '', 0, 0, '', '', '[\"GET /admin/log/operation/detail\"]', 0, 0, 0, '', '', 0, 0, 1, 1, '查看操作日志详情', 0, 0, 1770615724, 1770615724),
(162, 160, 3, '删除日志', 'delete', '', '', 'admin_operation_log', '', 0, 0, '', '', '[\"POST /admin/log/operation/delete\"]', 0, 0, 0, '', '', 0, 0, 2, 1, '删除操作日志', 0, 0, 1770615724, 1770615724),
(163, 160, 3, '清空日志', 'clear', '', '', 'admin_operation_log', '', 0, 0, '', '', '[\"POST /admin/log/operation/clear\"]', 0, 0, 0, '', '', 0, 0, 3, 1, '清空操作日志', 0, 0, 1770615724, 1770615724),
(164, 110, 2, '性能分析', 'SafeguardPerformance', 'performance', '/safeguard/performance', 'admin_operation_log', 'ri:line-chart-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 124, 1, '', 0, 0, 1770644179, 1770644179),
(165, 0, 1, '开发工具', 'Develop', '/develop', '/index/index', '', 'ri:code-box-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 125, 1, '开发工具目录', 0, 0, 1770648637, 1770648637),
(166, 165, 2, '代码生成器', 'GenCodes', 'gen-codes', '/develop/gen-codes/index', 'sys_gen_codes', 'ri:magic-line', 0, 1, '', '', '[\"GET /admin/genCodes/selects\",\"GET /admin/genCodes/tableSelect\",\"GET /admin/genCodes/columnList\",\"GET /admin/genCodes/list\",\"GET /admin/genCodes/view\",\"POST /admin/genCodes/edit\",\"POST /admin/genCodes/delete\",\"POST /admin/genCodes/preview\",\"POST /admin/genCodes/build\",\"POST /admin/genCodes/createTable\"]', 0, 0, 0, '', '', 0, 0, 1, 1, '代码生成器', 0, 0, 1770648637, 1770648637),
(202, 110, 2, '函数分析', 'PprofAnalysis', 'pprof', '/safeguard/pprof/index', '', 'ri:code-s-slash-line', 0, 1, '', '', '[\"GET /admin/monitor/pprof-top\"]', 0, 0, 0, '', '', 0, 0, 125, 1, '函数级CPU/内存热点分析(pprof)', 0, 0, 1770702712, 1770702712),
(220, 60, 2, '通知管理', 'Notice', 'notice', '/system/notice/index', 'admin_notice', 'ri:notification-3-line', 0, 1, '', '', '[\"POST /admin/notice/list\"]', 0, 0, 0, '', '', 0, 0, 4, 1, '通知消息管理', 0, 0, 1770700000, 1770700000),
(221, 220, 3, '查看', 'view', '', '', 'admin_notice', '', 0, 0, '', '', '[\"POST /admin/notice/list\"]', 0, 0, 0, '', '', 0, 0, 1, 1, '查看通知列表', 0, 0, 1770700000, 1770700000),
(222, 220, 3, '发布/编辑', 'edit', '', '', 'admin_notice', '', 0, 0, '', '', '[\"POST /admin/notice/edit\"]', 0, 0, 0, '', '', 0, 0, 2, 1, '发布或编辑通知', 0, 0, 1770700000, 1770700000),
(223, 220, 3, '删除', 'delete', '', '', 'admin_notice', '', 0, 0, '', '', '[\"POST /admin/notice/delete\"]', 0, 0, 0, '', '', 0, 0, 3, 1, '删除通知', 0, 0, 1770700000, 1770700000),
(240, 60, 2, '定时任务', 'CronManage', 'cron', '/system/cron/index', 'sys_cron', 'ri:timer-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 80, 1, '定时任务管理', 0, 0, 1770717535, 1770717535),
(241, 240, 3, '查看', 'view', '', '', '', '', 0, 0, '', '', '["GET /admin/cron/list"]', 0, 0, 0, '', '', 0, 0, 0, 1, '', 0, 0, 1770717535, 1770717535),
(242, 240, 3, '新增/编辑', 'edit', '', '', '', '', 0, 0, '', '', '["POST /admin/cron/save"]', 0, 0, 0, '', '', 0, 0, 0, 1, '', 0, 0, 1770717535, 1770717535),
(243, 240, 3, '删除', 'delete', '', '', '', '', 0, 0, '', '', '["POST /admin/cron/delete"]', 0, 0, 0, '', '', 0, 0, 0, 1, '', 0, 0, 1770717535, 1770717535),
(244, 240, 3, '在线执行', 'exec', '', '', '', '', 0, 0, '', '', '["POST /admin/cron/onlineExec"]', 0, 0, 0, '', '', 0, 0, 0, 1, '', 0, 0, 1770717535, 1770717535),
(250, 60, 2, '消息队列', 'QueueManage', 'queue', '/system/queue/index', '', 'ri:stack-line', 0, 1, '', '', '["GET /admin/queue/stats","GET /admin/queue/topics"]', 0, 0, 0, '', '', 0, 0, 85, 1, '消息队列管理', 0, 0, 1770719034, 1770719034),
(812, 250, 3, '查看', 'view', '', '', '', '', 0, 0, '', '', '["GET /admin/queue/stats","GET /admin/queue/topics"]', 0, 0, 0, '', '', 0, 0, 0, 1, '', 0, 0, 1770719034, 1770719034),
(813, 250, 3, '编辑配置', 'edit', '', '', '', '', 0, 0, '', '', '["POST /admin/queue/configSave"]', 0, 0, 0, '', '', 0, 0, 0, 1, '', 0, 0, 1770719034, 1770719034),
(750, 61, 3, '新增用户', 'add', '', '', 'admin_user', '', 0, 0, '', '', '["POST /admin/user/save"]', 0, 0, 0, '', '', 0, 0, 1, 1, '', 0, 0, 1746835200, 1746835200),
(751, 61, 3, '编辑用户', 'edit', '', '', 'admin_user', '', 0, 0, '', '', '["POST /admin/user/save","GET /admin/user/detail"]', 0, 0, 0, '', '', 0, 0, 2, 1, '', 0, 0, 1746835200, 1746835200),
(752, 61, 3, '删除用户', 'delete', '', '', 'admin_user', '', 0, 0, '', '', '["POST /admin/user/delete"]', 0, 0, 0, '', '', 0, 0, 3, 1, '', 0, 0, 1746835200, 1746835200),
(753, 61, 3, '强制下线', 'kick', '', '', 'admin_user', '', 0, 0, '', '', '["POST /admin/user/kick"]', 0, 0, 0, '', '', 0, 0, 4, 1, '', 0, 0, 1746835200, 1746835200),
(755, 62, 3, '新增角色', 'add', '', '', 'admin_role', '', 0, 0, '', '', '["POST /admin/role/save"]', 0, 0, 0, '', '', 0, 0, 1, 1, '', 0, 0, 1746835200, 1746835200),
(756, 62, 3, '编辑角色', 'edit', '', '', 'admin_role', '', 0, 0, '', '', '["POST /admin/role/save","GET /admin/role/detail"]', 0, 0, 0, '', '', 0, 0, 2, 1, '', 0, 0, 1746835200, 1746835200),
(757, 62, 3, '删除角色', 'delete', '', '', 'admin_role', '', 0, 0, '', '', '["POST /admin/role/delete"]', 0, 0, 0, '', '', 0, 0, 3, 1, '', 0, 0, 1746835200, 1746835200),
(758, 62, 3, '菜单权限', 'permission', '', '', 'admin_role', '', 0, 0, '', '', '["POST /admin/role/bindMenus","GET /admin/role/menuIds"]', 0, 0, 0, '', '', 0, 0, 4, 1, '', 0, 0, 1746835200, 1746835200),
(759, 62, 3, '数据权限', 'dataScope', '', '', 'admin_role', '', 0, 0, '', '', '["POST /admin/role/dataScopeEdit"]', 0, 0, 0, '', '', 0, 0, 5, 1, '', 0, 0, 1746835200, 1746835200),
(760, 62, 3, '字段权限', 'fieldPerm', '', '', 'admin_role', '', 0, 0, '', '', '["GET /admin/fieldPerm/list","POST /admin/fieldPerm/batchSave"]', 0, 0, 0, '', '', 0, 0, 6, 1, '', 0, 0, 1746835200, 1746835200),
(765, 141, 3, '添加部门', 'add', '', '', 'admin_dept', '', 0, 0, '', '', '["POST /admin/dept/save"]', 0, 0, 0, '', '', 0, 0, 1, 1, '', 0, 0, 1746835200, 1746835200),
(766, 141, 3, '编辑部门', 'edit', '', '', 'admin_dept', '', 0, 0, '', '', '["POST /admin/dept/save","GET /admin/dept/detail"]', 0, 0, 0, '', '', 0, 0, 2, 1, '', 0, 0, 1746835200, 1746835200),
(767, 141, 3, '删除部门', 'delete', '', '', 'admin_dept', '', 0, 0, '', '', '["POST /admin/dept/delete"]', 0, 0, 0, '', '', 0, 0, 3, 1, '', 0, 0, 1746835200, 1746835200),
(770, 142, 3, '新增岗位', 'add', '', '', 'admin_post', '', 0, 0, '', '', '["POST /admin/post/save"]', 0, 0, 0, '', '', 0, 0, 1, 1, '', 0, 0, 1746835200, 1746835200),
(771, 142, 3, '编辑岗位', 'edit', '', '', 'admin_post', '', 0, 0, '', '', '["POST /admin/post/save","GET /admin/post/detail"]', 0, 0, 0, '', '', 0, 0, 2, 1, '', 0, 0, 1746835200, 1746835200),
(772, 142, 3, '删除岗位', 'delete', '', '', 'admin_post', '', 0, 0, '', '', '["POST /admin/post/delete"]', 0, 0, 0, '', '', 0, 0, 3, 1, '', 0, 0, 1746835200, 1746835200),
(775, 122, 3, '上传文件', 'add', '', '', 'sys_attachment', '', 0, 0, '', '', '["POST /admin/upload/file"]', 0, 0, 0, '', '', 0, 0, 0, 1, '', 0, 0, 1746835200, 1746835200),
(776, 122, 3, '批量删除', 'batchDel', '', '', 'sys_attachment', '', 0, 0, '', '', '["POST /admin/attachment/delete"]', 0, 0, 0, '', '', 0, 0, 4, 1, '', 0, 0, 1746835200, 1746835200),
(795, 160, 3, '批量删除', 'batchDel', '', '', 'admin_operation_log', '', 0, 0, '', '', '["POST /admin/log/operation/delete"]', 0, 0, 0, '', '', 0, 0, 0, 1, '', 0, 0, 1746835200, 1746835200);

-- 教育管理菜单
INSERT INTO `xy_admin_menu` VALUES (830, 0, 1, '教育管理', 'Education', '/education', '/index/index', '', 'ri:graduation-cap-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 60, 1, '教育管理根目录', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (831, 830, 2, '教育概览', 'EducationDashboard', 'dashboard', '/education/dashboard', '', 'ri:dashboard-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 1, 1, '教育数据概览', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (832, 830, 2, '学校管理', 'School', 'school', '/education/school', 'school_info', 'ri:school-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 2, 1, '学校信息管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (833, 830, 2, '班级管理', 'Class', 'class', '/education/class', 'class_info', 'ri:class-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 3, 1, '班级信息管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (834, 830, 2, '教师管理', 'Teacher', 'teacher', '/education/teacher', 'teacher', 'ri:user-star-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 4, 1, '教师信息管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (835, 830, 2, '幼儿管理', 'Child', 'child', '/education/child', 'child', 'ri:baby-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 5, 1, '幼儿信息管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (836, 830, 2, '家长管理', 'Parent', 'parent', '/education/parent', 'parent', 'ri:parent-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 6, 1, '家长信息管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (837, 830, 2, '学习单元', 'LearningUnit', 'learning-unit', '/education/learning-unit', 'learning_unit', 'ri:book-open-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 7, 1, '学习单元管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (838, 830, 2, '学习关卡', 'LearningLevel', 'learning-level', '/education/learning-level', 'learning_level', 'ri:game-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 8, 1, '学习关卡管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (839, 830, 2, '学习课程', 'LearningLesson', 'learning-lesson', '/education/learning-lesson', 'learning_lesson', 'ri:file-list-3-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 9, 1, '学习课程管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (840, 830, 2, '学习路径', 'LearningPath', 'learning-path', '/education/learning-path', '', 'ri:route-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 10, 1, '学习路径管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (841, 830, 2, '学习报表', 'Report', 'report', '/education/report', '', 'ri:file-chart-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 11, 1, '学习报表分析', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (842, 830, 2, '作业管理', 'Homework', 'homework', '/education/homework', 'homework', 'ri:assignment-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 12, 1, '作业管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (843, 830, 2, '数据大屏', 'DataScreen', 'data-screen', '/education/data-screen', '', 'ri:dashboard-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 13, 1, '数据大屏可视化', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (844, 830, 2, '报表导出', 'ReportExport', 'report-export', '/education/report-export', '', 'ri:download-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 14, 1, '报表导出工具', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (845, 830, 2, '体验场景', 'ExperienceScene', 'experience', '/education/experience', 'experience_scene', 'ri:star-line', 0, 1, '', '', '', 0, 0, 0, '', '', 0, 0, 15, 1, '体验场景管理', 0, 0, 1768549363, 1768549363);

-- 短信模块菜单
INSERT INTO `xy_admin_menu` VALUES (260, 60, 2, '短信模板', 'SmsTemplate', 'sms-template', '/system/sms-template', 'sms_template', 'ri:message-3-line', 0, 1, '', '', '["GET /admin/smsTemplate/list"]', 0, 0, 0, '', '', 0, 0, 50, 1, '短信模板管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (261, 260, 3, '查看', 'view', '', '', '', '', 0, 0, '', '', '["GET /admin/smsTemplate/list"]', 0, 0, 0, '', '', 0, 0, 1, 1, '', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (262, 260, 3, '新增/编辑', 'edit', '', '', '', '', 0, 0, '', '', '["POST /admin/smsTemplate/save"]', 0, 0, 0, '', '', 0, 0, 2, 1, '', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (263, 260, 3, '删除', 'delete', '', '', '', '', 0, 0, '', '', '["POST /admin/smsTemplate/delete"]', 0, 0, 0, '', '', 0, 0, 3, 1, '', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (264, 60, 2, '短信变量', 'SmsVariable', 'sms-variable', '/system/sms-variable', 'sms_variable', 'ri:code-line', 0, 1, '', '', '["GET /admin/smsVariable/list"]', 0, 0, 0, '', '', 0, 0, 51, 1, '短信变量管理', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (265, 264, 3, '查看', 'view', '', '', '', '', 0, 0, '', '', '["GET /admin/smsVariable/list"]', 0, 0, 0, '', '', 0, 0, 1, 1, '', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (266, 264, 3, '新增/编辑', 'edit', '', '', '', '', 0, 0, '', '', '["POST /admin/smsVariable/save"]', 0, 0, 0, '', '', 0, 0, 2, 1, '', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (267, 264, 3, '删除', 'delete', '', '', '', '', 0, 0, '', '', '["POST /admin/smsVariable/delete"]', 0, 0, 0, '', '', 0, 0, 3, 1, '', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (268, 60, 2, '短信日志', 'SmsLog', 'sms-log', '/system/sms-log', 'sms_log', 'ri:file-list-3-line', 0, 1, '', '', '["GET /admin/smsLog/list"]', 0, 0, 0, '', '', 0, 0, 52, 1, '短信发送日志', 0, 0, 1768549363, 1768549363);
INSERT INTO `xy_admin_menu` VALUES (269, 268, 3, '查看', 'view', '', '', '', '', 0, 0, '', '', '["GET /admin/smsLog/list"]', 0, 0, 0, '', '', 0, 0, 1, 1, '', 0, 0, 1768549363, 1768549363);

INSERT INTO `xy_admin_post` (`id`, `code`, `name`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`) VALUES
(1, 'PRINCIPAL', '校长', 1, 1, '学校负责人', 0, 0, 1768556833, 1768556833),
(2, 'TEACHER', '教师', 2, 1, '教学人员', 0, 0, 1768556833, 1768556833),
(3, 'ADMIN', '管理员', 3, 1, '系统管理', 0, 0, 1768556833, 1768556833);

INSERT INTO `xy_admin_role` (`id`, `name`, `key`, `data_scope`, `custom_depts`, `pid`, `level`, `tree`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`) VALUES
(1, '超级管理员', 'super_admin', 0, '[]', 0, 1, '0', 0, 1, '系统内置超级管理员', 1, 0, 1768560139, 1768560139),
(2, '院级管理员', 'dept_admin', 2, '[]', 1, 2, '0,1', 0, 1, '院级及以上管理员', 1, 0, 1768560139, 1768560139),
(3, '学校管理员', 'school_admin', 1, '[]', 1, 2, '0,1', 0, 1, '学校级管理员', 1, 0, 1768560139, 1768560139);

INSERT INTO `xy_admin_role_menu` (`role_id`, `menu_id`) VALUES
(2, 1), (2, 2), (2, 60), (2, 61), (2, 62), (2, 63), (2, 64), (2, 65), (2, 66), (2, 67), (2, 68), (2, 69), (2, 70), (2, 71), (2, 72), (2, 73),
(2, 110), (2, 111), (2, 121), (2, 122), (2, 123), (2, 124), (2, 125),
(2, 140), (2, 141), (2, 142), (2, 157), (2, 158), (2, 159), (2, 160), (2, 161), (2, 162), (2, 163), (2, 164),
(2, 165), (2, 166), (2, 202), (2, 220), (2, 221), (2, 222), (2, 223),
(2, 240), (2, 241), (2, 242), (2, 243), (2, 244), (2, 250), (2, 812), (2, 813),
(2, 260), (2, 261), (2, 262), (2, 263), (2, 264), (2, 265), (2, 266), (2, 267), (2, 268), (2, 269),
(2, 830), (2, 831), (2, 832), (2, 833), (2, 834), (2, 835), (2, 836), (2, 837), (2, 838), (2, 839), (2, 840), (2, 841), (2, 842), (2, 843), (2, 844), (2, 845),
(2, 750), (2, 751), (2, 752), (2, 753), (2, 755), (2, 756), (2, 757), (2, 758), (2, 759), (2, 760),
(2, 765), (2, 766), (2, 767), (2, 770), (2, 771), (2, 772), (2, 775), (2, 776),
(2, 795);

INSERT INTO `xy_admin_user` (`id`, `username`, `nickname`, `real_name`, `password`, `gender`, `salt`, `mobile`, `address`, `remark`, `email`, `avatar`, `dept_id`, `pid`, `is_super`, `status`, `last_login_at`, `last_login_ip`, `created_by`, `updated_by`, `create_time`, `update_time`) VALUES
(1, 'admin', '超级管理员', '系统管理员', 'e10adc3949ba59abbe56e057f20f883e', 1, '', '', '', '', '', '', 0, 0, 1, 1, NULL, '', 0, 0, 1768575212, 1768575212);

INSERT INTO `xy_admin_user_role` (`user_id`, `role_id`) VALUES (1, 1);

INSERT INTO `xy_sys_config` (`id`, `group`, `group_name`, `name`, `key`, `value`, `type`, `options`, `rules`, `sort`, `remark`, `allow_del`, `created_by`, `updated_by`, `create_time`, `update_time`) VALUES
(1, 'basics', '基础设置', '站点名称', 'site_name', '童声同音', 'text', NULL, '{"max": 50, "required": true}', 10, '后台标题/LOGO文字', 0, 0, 0, 0, 1770737799),
(2, 'basics', '基础设置', '站点副标题', 'site_subtitle', '童声同音教育管理平台', 'text', NULL, '{"max": 100}', 11, '登录页/浏览器标题副文案', 0, 0, 0, 0, 1770737799),
(3, 'basics', '基础设置', 'ICP备案号', 'site_icp', '粤ICP备000000号', 'text', NULL, '{"max": 50}', 20, '展示在页脚的备案号', 0, 0, 0, 0, 1770737799),
(4, 'basics', '基础设置', '站点时区', 'site_timezone', 'Asia/Shanghai', 'select', '{"options": [{"label": "上海(Asia/Shanghai)", "value": "Asia/Shanghai"}, {"label": "UTC", "value": "UTC"}]}', '{"required": true}', 30, '影响时间显示/日志默认时区', 0, 0, 0, 0, 1770737799),
(5, 'basics', '基础设置', '是否关闭站点', 'site_closed', '0', 'switch', NULL, '{"required": true}', 40, '1=关闭，0=正常访问', 0, 0, 0, 0, 1770737799),
(6, 'mail', '邮件配置', 'SMTP 主机', 'smtp_host', 'smtp.example.com', 'text', NULL, '{"required": true}', 10, '邮件服务器地址', 0, 0, 0, 0, 0),
(7, 'mail', '邮件配置', 'SMTP 端口', 'smtp_port', '465', 'number', NULL, '{"required": true}', 20, '常见为 25/465/587', 0, 0, 0, 0, 0),
(8, 'mail', '邮件配置', 'SSL 加密', 'smtp_secure', '1', 'switch', NULL, '{"required": true}', 30, '1=启用 SSL，0=关闭', 0, 0, 0, 0, 0),
(9, 'mail', '邮件配置', '发件人邮箱', 'smtp_user', 'noreply@example.com', 'text', NULL, '{"required": true}', 40, '用作登录用户名/From 地址', 0, 0, 0, 0, 0),
(10, 'mail', '邮件配置', '发件邮箱密码', 'smtp_pass', '', 'text', NULL, '{"required": true}', 50, 'SMTP 授权码或密码', 0, 0, 0, 0, 0),
(11, 'oss', '对象存储', '存储驱动', 'oss_driver', 'local', 'select', '{"options": [{"label": "本地", "value": "local"}, {"label": "阿里云OSS", "value": "oss"}, {"label": "七牛云", "value": "qiniu"}, {"label": "腾讯云cos", "value": "cos"}]}', '{"required": true}', 10, '附件实际保存到哪里', 0, 0, 0, 0, 0),
(13, 'security', '安全设置', '禁止访问 IP 列表', 'forbidden_ips', '["127.0.0.1"]', 'textarea', NULL, NULL, 10, '每行一个 IP，支持 CIDR', 0, 0, 0, 0, 0),
(14, 'security', '安全设置', '登录失败锁定次数', 'login_fail_max', '5', 'number', NULL, '{"required": true}', 20, '超过此次数可触发验证码/锁定策略', 0, 0, 0, 0, 0),
(15, 'security', '安全设置', '登录验证码开关', 'login_captcha', '1', 'switch', NULL, '{"required": true}', 30, '1=开启验证码，0=关闭', 0, 0, 0, 0, 0),
(16, 'basics', '基础设置', '站点说明', 'site_description', '这里是站点的简介文案，支持多行文本，用于 SEO 描述等。', 'textarea', NULL, '{"max": 300}', 50, '站点的详细介绍，前台可用作描述', 0, 0, 0, 0, 1770737799),
(17, 'basics', '基础设置', '主题主色调', 'theme_color', '#409EFF', 'color', '{"showAlpha": false}', NULL, 60, '前端主题主色', 0, 0, 0, 0, 1770737799),
(18, 'basics', '基础设置', '站点 LOGO', 'site_logo', '', 'image', '{"tip": "建议 200x200 PNG", "limit": 1, "accept": "image/*"}', NULL, 70, '后台左上角 LOGO 图片', 0, 0, 0, 0, 1770737799),
(19, 'security', '安全设置', '密码强度要求', 'password_level', 'medium', 'radio', '{"options": [{"label": "宽松", "value": "low"}, {"label": "中等", "value": "medium"}, {"label": "严格", "value": "high"}]}', '{"required": true}', 40, '影响密码最小长度、复杂度校验等', 0, 0, 0, 0, 0),
(20, 'security', '安全设置', '登录防护策略', 'login_protect', '["ip_limit"]', 'checkbox', '{"options": [{"label": "限制 IP 白名单", "value": "ip_limit"}, {"label": "启用登录验证码", "value": "captcha"}, {"label": "限制同账号多地登录", "value": "multi_login_limit"}]}', NULL, 50, '多选组合策略', 0, 0, 0, 0, 0),
(23, 'basics', '基础设置', '示例三维数组', 'sample_array_3d', '[{"name":"张三","role":"admin","tags":["vue","react"],"avatar":"https://example.com/avatars/zhangsan.jpg"},{"name":"李四","role":"user","tags":["react"],"avatar":"https://example.com/avatars/lisi.jpg"}]', 'array', '{"fields": [{"key": "name", "type": "text", "label": "姓名", "placeholder": "请输入姓名"}, {"key": "role", "type": "select", "label": "角色", "options": [{"label": "管理员", "value": "admin"}, {"label": "用户", "value": "user"}, {"label": "访客", "value": "guest"}], "placeholder": "请选择角色"}, {"key": "tags", "type": "selects", "label": "标签", "options": [{"label": "Vue", "value": "vue"}, {"label": "React", "value": "react"}, {"label": "Angular", "value": "angular"}], "placeholder": "请选择标签"}, {"key": "avatar", "type": "image", "label": "头像", "maxSize": 5}]}', NULL, 99, '用于测试多维数组渲染', 0, 0, 0, 0, 1770737799),
(24, 'security', '安全设置', '登录验证码模式', 'login_captcha_mode', 'qrcode', 'select', '{"options": [{"label": "短信", "value": "sms"}, {"label": "邮箱", "value": "email"}, {"label": "二维码", "value": "qrcode"}]}', NULL, 120, '单选下拉示例', 0, 0, 0, 0, 0),
(25, 'security', '安全设置', '登录防护策略（多选）', 'login_protect_multi', '["ip_limit","captcha","multi_login_limit"]', 'selects', '{"options": [{"label": "限制 IP 白名单", "value": "ip_limit"}, {"label": "启用验证码", "value": "captcha"}, {"label": "限制同账号多地登录", "value": "multi_login_limit"}], "multiple": true}', NULL, 130, '多选下拉示例', 0, 0, 0, 0, 0),
(26, 'basics', '基础设置', '站点富文本', 'site_richtext', '<p>测试服务这回可以了吧真的好厉害</p>', 'editor', '{"mode": "default", "height": "360px", "placeholder": "请输入站点介绍...", "toolbarKeys": ["headerSelect", "bold", "underline", "italic", "through", "color", "bgColor", "link", "bulletedList", "numberedList", "todo", "justifyLeft", "justifyCenter", "justifyRight", "insertTable", "uploadImage", "codeBlock", "undo", "redo"], "uploadConfig": {"maxFileSize": 3145728, "maxNumberOfFiles": 5}}', NULL, 100, '富文本示例', 0, NULL, NULL, 0, 1770737799),
(27, 'basics', '基础设置', '站点富文本', 'site_textedio', '<p>啊啊啊啊</p>', 'editor', '{"mode": "default", "height": "360px", "placeholder": "请输入站点介绍...", "toolbarKeys": ["headerSelect", "bold", "underline", "italic", "through", "color", "bgColor", "link", "bulletedList", "numberedList", "todo", "justifyLeft", "justifyCenter", "justifyRight", "insertTable", "uploadImage", "codeBlock", "undo", "redo"], "uploadConfig": {"maxFileSize": 3145728, "maxNumberOfFiles": 5}}', NULL, 100, '富文本示例', 0, NULL, NULL, 0, 1770737799),
(28, 'dictionary', '字典配置', '配置分组字典', 'config_group', '[{"group":"basics","groupName":"基础设置","icon":"ri:settings-3-line","description":"系统常规信息配置","sort":0},{"group":"oss","groupName":"对象存储","icon":"ri:cloud-line","description":"对象存储配置","sort":10},{"group":"mail","groupName":"邮件配置","icon":"ri:mail-line","description":"邮箱账号信息配置","sort":20},{"group":"security","groupName":"安全设置","icon":"ri:shield-line","description":"安全相关配置","sort":30},{"group":"sms","groupName":"短信配置","icon":"ri:smartphone-line","description":"配置短信接口","sort":40},{"group":"we_mapp","groupName":"小程序配置","icon":"ri:wechat-fill","description":"微信小程序配置","sort":50},{"group":"we_oa","groupName":"公众号配置","icon":"ri:wechat-line","description":"微信公众号配置","sort":60},{"group":"app_download","groupName":"APP下载配置","icon":"ri:download-cloud-2-line","description":"配置APP下载链接和版本信息","sort":70}]', 'array', '{"fields": [{"key": "group", "type": "text", "label": "分组标识", "placeholder": "如 basics/mail/oss"}, {"key": "groupName", "type": "text", "label": "分组名称", "placeholder": "显示名称"}, {"key": "icon", "type": "text", "label": "图标", "placeholder": "如 ri:settings-3-line"}, {"key": "description", "type": "text", "label": "描述", "placeholder": "分组描述信息"}, {"key": "sort", "min": 0, "type": "number", "label": "排序", "placeholder": "越大越靠后"}]}', NULL, 10, '配置分组字典', 0, NULL, NULL, 0, 1770736665),
(34, 'oss', '对象存储', '阿里云 endpoint', 'oss_aliyun_endpoint', '', 'text', NULL, NULL, 110, '如 oss-cn-hangzhou.aliyuncs.com', 0, NULL, NULL, 0, 0),
(35, 'oss', '对象存储', '阿里云 AccessKeyId', 'oss_aliyun_access_key_id', '', 'text', NULL, NULL, 111, '', 0, NULL, NULL, 0, 0),
(36, 'oss', '对象存储', '阿里云 AccessKeySecret', 'oss_aliyun_access_key_secret', '', 'text', NULL, NULL, 112, '', 0, NULL, NULL, 0, 0),
(37, 'oss', '对象存储', '阿里云 bucket', 'oss_aliyun_bucket', '', 'text', NULL, NULL, 113, '', 0, NULL, NULL, 0, 0),
(38, 'oss', '对象存储', '阿里云 domain', 'oss_aliyun_domain', '', 'text', NULL, NULL, 114, '建议配置为自定义域名/CDN', 0, NULL, NULL, 0, 0),
(39, 'oss', '对象存储', '阿里云 root', 'oss_aliyun_root', '', 'text', NULL, NULL, 115, '可选，例如 uploads', 0, NULL, NULL, 0, 0),
(40, 'oss', '对象存储', '七牛 AccessKey', 'oss_qiniu_access_key', '', 'text', NULL, NULL, 120, '', 0, NULL, NULL, 0, 0),
(41, 'oss', '对象存储', '七牛 SecretKey', 'oss_qiniu_secret_key', '', 'text', NULL, NULL, 121, '', 0, NULL, NULL, 0, 0),
(42, 'oss', '对象存储', '七牛 bucket', 'oss_qiniu_bucket', '', 'text', NULL, NULL, 122, '', 0, NULL, NULL, 0, 0),
(43, 'oss', '对象存储', '七牛 domain', 'oss_qiniu_domain', '', 'text', NULL, NULL, 123, '绑定域名', 0, NULL, NULL, 0, 0),
(44, 'oss', '对象存储', '七牛 root', 'oss_qiniu_root', '', 'text', NULL, NULL, 124, '可选，留空存根目录', 0, NULL, NULL, 0, 0),
(45, 'oss', '对象存储', '七牛 zone', 'oss_qiniu_zone', '', 'text', NULL, NULL, 125, '可选，留空自动；如 z0/z1', 0, NULL, NULL, 0, 0),
(46, 'oss', '对象存储', '七牛 uplink', 'oss_qiniu_uplink', '', 'text', NULL, NULL, 126, '可空', 0, NULL, NULL, 0, 0),
(47, 'oss', '对象存储', 'COS SecretId', 'oss_cos_secret_id', '', 'text', NULL, NULL, 130, '', 0, NULL, NULL, 0, 0),
(48, 'oss', '对象存储', 'COS SecretKey', 'oss_cos_secret_key', '', 'text', NULL, NULL, 131, '', 0, NULL, NULL, 0, 0),
(49, 'oss', '对象存储', 'COS Region', 'oss_cos_region', '', 'text', NULL, NULL, 132, '如 ap-shanghai', 0, NULL, NULL, 0, 0),
(50, 'oss', '对象存储', 'COS bucket', 'oss_cos_bucket', '', 'text', NULL, NULL, 133, '含 AppId，如 xxx-125xxxx', 0, NULL, NULL, 0, 0),
(51, 'oss', '对象存储', 'COS domain', 'oss_cos_domain', '', 'text', NULL, NULL, 134, '可选自定义域名', 0, NULL, NULL, 0, 0),
(52, 'oss', '对象存储', 'COS root', 'oss_cos_root', '', 'text', NULL, NULL, 135, '可选，留空存根目录', 0, NULL, NULL, 0, 0),
(53, 'oss', '对象存储', 'COS schema', 'oss_cos_schema', '', 'text', NULL, NULL, 136, 'http 或 https，默认 https', 0, NULL, NULL, 0, 0),
(54, 'oss', '对象存储', '单文件最大大小', 'upload_max_size', '10mb', 'text', NULL, NULL, 10, '支持 b、kb、mb、gb，例如 10mb', 0, NULL, NULL, 0, 0),
(55, 'oss', '对象存储', '允许的文件后缀', 'upload_allowed_suffixes', 'jpg,png,bmp,jpeg,gif,webp,zip,rar,wav,mp4,mp3,docx', 'text', NULL, NULL, 11, '逗号分隔，小写字母', 0, NULL, NULL, 0, 0),
(56, 'oss', '对象存储', '允许的MIME类型', 'upload_allowed_mime_types', '', 'text', NULL, NULL, 12, '留空表示不限制', 0, NULL, NULL, 0, 0),
(57, 'basics', '基础设置', '前台会员中心', 'open_member_center', '1', 'switch', '{"activeText": "", "activeValue": "1", "inactiveText": "", "inactiveValue": "0"}', NULL, 100, '如关闭则无法登录注册前台会员中心', 0, NULL, NULL, 1770736767, 1770737799),
(58, 'we_mapp', '小程序配置', '微信小程序appid', 'wmapp_appid', '', 'text', '{"pattern": "", "maxLength": 50, "minLength": 0, "placeholder": "请输入"}', NULL, 100, '微信小程序appid', 0, NULL, NULL, 1773624392, 1773624392),
(59, 'we_mapp', '小程序配置', '微信小程序appsecret', 'wmapp_secret', '', 'text', '{"pattern": "", "maxLength": 50, "minLength": 0, "placeholder": "请输入"}', NULL, 100, '', 0, NULL, NULL, 1773624417, 1773624417),
(60, 'we_oa', '公众号配置', '公众号AppID', 'weoa_appid', '', 'text', '{"pattern": "", "maxLength": 50, "minLength": 0, "placeholder": "请输入公众号AppID"}', NULL, 100, '微信公众号AppID', 0, NULL, NULL, 1773624417, 1773624417),
(61, 'we_oa', '公众号配置', '公众号AppSecret', 'weoa_secret', '', 'text', '{"pattern": "", "maxLength": 50, "minLength": 0, "placeholder": "请输入公众号AppSecret"}', NULL, 110, '微信公众号AppSecret', 0, NULL, NULL, 1773624417, 1773624417),
(62, 'we_oa', '公众号配置', '公众号Token', 'weoa_token', '', 'text', '{"pattern": "", "maxLength": 100, "minLength": 0, "placeholder": "请输入公众号服务器Token"}', NULL, 120, '公众号服务器配置Token', 0, NULL, NULL, 1773624417, 1773624417),
(63, 'sms', '短信配置', '发送超时（秒）', 'sms_timeout', '5', 'number', NULL, '{"required": true}', 10, '短信发送超时时间', 0, 0, 0, 0, 0),
(64, 'sms', '短信配置', '发送策略', 'sms_strategy', 'weight', 'select', '{"options": [{"label": "按权重", "value": "weight"}, {"label": "随机", "value": "random"}]}', '{"required": true}', 20, '多驱动时的选择策略', 0, 0, 0, 0, 0),
(65, 'sms', '短信配置', '启用的服务商', 'sms_enabled_drivers', '', 'selects', '{"options": [{"label": "阿里云", "value": "aliyun"}, {"label": "腾讯云", "value": "tencent"}]}', NULL, 30, '可多选，逗号分隔', 0, 0, 0, 0, 0),
(66, 'sms', '短信配置', '阿里云 AccessKey ID', 'sms_aliyun_access_key_id', '', 'text', NULL, NULL, 100, '', 0, 0, 0, 0, 0),
(67, 'sms', '短信配置', '阿里云 AccessKey Secret', 'sms_aliyun_access_key_secret', '', 'password', NULL, NULL, 110, '', 0, 0, 0, 0, 0),
(68, 'sms', '短信配置', '阿里云短信签名', 'sms_aliyun_sign_name', '', 'text', NULL, NULL, 120, '在阿里云控制台申请的签名', 0, 0, 0, 0, 0),
(69, 'sms', '短信配置', '腾讯云 SecretId', 'sms_tencent_secret_id', '', 'text', NULL, NULL, 200, '', 0, 0, 0, 0, 0),
(70, 'sms', '短信配置', '腾讯云 SecretKey', 'sms_tencent_secret_key', '', 'password', NULL, NULL, 210, '', 0, 0, 0, 0, 0),
(71, 'sms', '短信配置', '腾讯云 AppId', 'sms_tencent_app_id', '', 'text', NULL, NULL, 220, '腾讯云短信应用 SDK AppID', 0, 0, 0, 0, 0),
(72, 'sms', '短信配置', '腾讯云短信签名', 'sms_tencent_sign_name', '', 'text', NULL, NULL, 230, '在腾讯云控制台申请的签名', 0, 0, 0, 0, 0),
(73, 'app_download', 'APP下载配置', 'iOS下载链接', 'app_ios_download_url', 'https://apps.apple.com/app/id-placeholder', 'text', NULL, NULL, 10, 'App Store下载链接，替换为实际应用链接', 0, 0, 0, 0, 0),
(74, 'app_download', 'APP下载配置', 'Android下载链接', 'app_android_download_url', 'https://gitcode.com/tongshengtongyin/TSTY/releases/download/v2.0.6/app-release.apk', 'text', NULL, NULL, 20, 'APK直接下载链接', 0, 0, 0, 0, 0),
(75, 'app_download', 'APP下载配置', 'APP版本号', 'app_version', '2.0.6', 'text', NULL, NULL, 30, '当前发布的APP版本号', 1, 0, 0, 0, 0),
(76, 'app_download', 'APP下载配置', 'iOS最低版本要求', 'app_ios_min_version', 'iOS 12+', 'text', NULL, NULL, 40, 'iOS系统最低版本要求', 1, 0, 0, 0, 0),
(77, 'app_download', 'APP下载配置', 'Android最低版本要求', 'app_android_min_version', 'Android 5+', 'text', NULL, NULL, 50, 'Android系统最低版本要求', 1, 0, 0, 0, 0),
(78, 'app_download', 'APP下载配置', '下载功能开关', 'app_download_enabled', '1', 'switch', NULL, NULL, 60, '关闭后前台下载按钮将变为不可点击状态', 0, 0, 0, 0, 0);

INSERT INTO `xy_sys_cron` (`id`, `group_id`, `title`, `name`, `params`, `pattern`, `policy`, `count`, `sort`, `remark`, `status`, `created_at`, `updated_at`) VALUES
(1, 2, '测试定时任务', 'test', 'hello word', '*/5 * * * * *', 1, 1, 0, '一个测试范例定时任务', 0, 1770718404, 1770718450),
(2, 1, '监测队列状态', 'queue_alert', '5,1', '0 */5 * * * *', 1, 1, 0, '检测队列积压情况', 0, 1770720827, 1770725448);

INSERT INTO `xy_sys_cron_group` (`id`, `name`, `sort`, `remark`, `status`, `created_at`, `updated_at`) VALUES
(1, '系统任务', 0, '系统内置定时任务', 1, 1770716554, 1770716554),
(2, '业务任务', 10, '业务自定义定时任务', 1, 1770716554, 1770716554);

INSERT INTO `xy_sys_queue_config` (`id`, `topic`, `title`, `workers`, `max_retry`, `retry_delay_sec`, `status`, `remark`, `sort`, `created_at`, `updated_at`) VALUES
(1, 'login_log', '登录日志', 1, 3, 0, 1, '内置消费者', 1, 1770719034, 1770719034),
(2, 'notice_push', '通知推送', 1, 3, 0, 1, '内置消费者', 2, 1770719034, 1770719034),
(3, 'operation_log', '操作日志', 1, 3, 0, 1, '内置消费者', 3, 1770719034, 1770719034),
(4, 'demo_task', '演示任务', 1, 3, 0, 1, '示例消费者', 4, 1770719034, 1770719034);

-- ============================================================
-- 业务表 DDL（26张）
-- ============================================================

-- 会员相关表（wm 微信小程序模块依赖）
CREATE TABLE `xy_member` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '会员ID',
  `username` varchar(32) NOT NULL DEFAULT '' COMMENT '用户名',
  `password` varchar(128) NOT NULL DEFAULT '' COMMENT '密码（MD5+salt加密）',
  `salt` varchar(10) NOT NULL DEFAULT '' COMMENT '密码盐',
  `mobile` varchar(20) DEFAULT NULL COMMENT '手机号',
  `email` varchar(64) NOT NULL DEFAULT '' COMMENT '邮箱',
  `nickname` varchar(64) NOT NULL DEFAULT '' COMMENT '昵称',
  `avatar` varchar(255) NOT NULL DEFAULT '' COMMENT '头像',
  `gender` tinyint NOT NULL DEFAULT 0 COMMENT '性别：0=未知 1=男 2=女',
  `birthday` date DEFAULT NULL COMMENT '生日',
  `money` decimal(10,2) NOT NULL DEFAULT 0.00 COMMENT '余额',
  `score` int NOT NULL DEFAULT 0 COMMENT '积分',
  `level` tinyint unsigned NOT NULL DEFAULT 1 COMMENT '会员等级',
  `group_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '会员分组ID',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0=禁用 1=正常',
  `last_login_ip` varchar(50) NOT NULL DEFAULT '' COMMENT '最后登录IP',
  `last_login_at` bigint unsigned DEFAULT NULL COMMENT '最后登录时间',
  `login_count` int unsigned NOT NULL DEFAULT 0 COMMENT '登录次数',
  `created_at` bigint unsigned DEFAULT NULL COMMENT '创建时间',
  `updated_at` bigint unsigned DEFAULT NULL COMMENT '更新时间',
  `deleted_at` bigint unsigned NOT NULL DEFAULT 0 COMMENT '软删除标记',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`),
  UNIQUE KEY `uk_mobile` (`mobile`),
  KEY `idx_status` (`status`),
  KEY `idx_group_id` (`group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会员表';

CREATE TABLE `xy_member_oauth` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `member_id` bigint unsigned NOT NULL COMMENT '关联会员ID',
  `platform` varchar(32) NOT NULL COMMENT '平台标识',
  `openid` varchar(128) NOT NULL COMMENT '平台openid',
  `unionid` varchar(128) NOT NULL DEFAULT '' COMMENT 'unionid',
  `session_key` varchar(128) NOT NULL DEFAULT '' COMMENT 'session_key',
  `nickname` varchar(100) NOT NULL DEFAULT '' COMMENT '平台昵称',
  `avatar` varchar(500) NOT NULL DEFAULT '' COMMENT '平台头像',
  `extra` text COMMENT '扩展JSON',
  `created_at` bigint unsigned DEFAULT NULL COMMENT '创建时间',
  `updated_at` bigint unsigned DEFAULT NULL COMMENT '更新时间',
  `deleted_at` bigint unsigned NOT NULL DEFAULT 0 COMMENT '软删除标记',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_member_oauth_platform_openid` (`platform`,`openid`),
  KEY `idx_member_oauth_member` (`member_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会员第三方OAuth认证表';

CREATE TABLE `xy_member_login_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `member_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '会员ID',
  `username` varchar(32) NOT NULL DEFAULT '' COMMENT '用户名',
  `ip` varchar(50) NOT NULL DEFAULT '' COMMENT '登录IP',
  `user_agent` varchar(512) NOT NULL DEFAULT '' COMMENT 'User-Agent',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0=失败 1=成功',
  `message` varchar(255) NOT NULL DEFAULT '' COMMENT '提示信息',
  `created_at` bigint unsigned DEFAULT NULL COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_member_id` (`member_id`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会员登录日志表';

CREATE TABLE `xy_member_menu` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '菜单ID',
  `pid` bigint unsigned NOT NULL DEFAULT 0 COMMENT '父级ID',
  `title` varchar(32) NOT NULL DEFAULT '' COMMENT '菜单名称',
  `name` varchar(64) NOT NULL DEFAULT '' COMMENT '路由名称',
  `path` varchar(128) NOT NULL DEFAULT '' COMMENT '路由路径',
  `component` varchar(255) NOT NULL DEFAULT '' COMMENT 'Vue组件路径（相对于views/frontend/）',
  `icon` varchar(64) NOT NULL DEFAULT '' COMMENT '图标',
  `menu_type` varchar(20) NOT NULL DEFAULT 'tab' COMMENT '菜单打开方式：tab=标签页, link=外链, iframe=内嵌',
  `url` varchar(500) NOT NULL DEFAULT '' COMMENT '外链/iframe地址',
  `no_login_valid` tinyint NOT NULL DEFAULT 0 COMMENT '未登录是否有效：0=否 1=是（公开路由）',
  `extend` varchar(20) NOT NULL DEFAULT 'none' COMMENT '扩展属性：none=无, add_rules_only=仅添加为路由, add_menu_only=仅添加为菜单',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `type` varchar(20) NOT NULL DEFAULT 'menu' COMMENT '类型：route=普通路由, menu_dir=会员中心菜单目录, menu=会员中心菜单项, nav=顶栏菜单项, nav_user_menu=顶栏会员菜单下拉, button=页面按钮',
  `nav_show_children` tinyint NOT NULL DEFAULT 0 COMMENT '顶栏展示子菜单：0否 1是（仅nav）',
  `permission` varchar(64) NOT NULL DEFAULT '' COMMENT '权限标识',
  `sort` int NOT NULL DEFAULT 0 COMMENT '排序',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0=禁用 1=正常',
  `created_at` bigint unsigned DEFAULT NULL COMMENT '创建时间',
  `updated_at` bigint unsigned DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_pid` (`pid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会员菜单表';

INSERT INTO `xy_member_menu` (`id`, `pid`, `title`, `name`, `path`, `component`, `icon`, `menu_type`, `url`, `no_login_valid`, `extend`, `remark`, `type`, `nav_show_children`, `permission`, `sort`, `status`, `created_at`, `updated_at`) VALUES
(4, 0, '我的账户', 'account', '/user', '', 'ri:user-line', 'tab', '', 0, 'none', '', 'menu_dir', 0, '', 100, 1, NULL, NULL),
(5, 4, '账户概览', 'overview', '/user/overview', 'member/center', 'ri:home-4-line', 'tab', '', 0, 'none', '', 'menu', 0, '', 101, 1, NULL, NULL),
(6, 4, '每日签到', 'checkin', '/user/checkin', 'member/center', 'ri:calendar-check-line', 'tab', '', 0, 'none', '', 'menu', 0, '', 102, 1, NULL, NULL),
(7, 4, '个人资料', 'profile', '/user/profile', 'member/center', 'ri:user-line', 'tab', '', 0, 'none', '', 'menu', 0, '', 103, 1, NULL, NULL),
(8, 4, '修改密码', 'password', '/user/password', 'member/center', 'ri:shield-keyhole-line', 'tab', '', 0, 'none', '', 'menu', 0, '', 104, 1, NULL, NULL),
(9, 4, '积分记录', 'points', '/user/points', 'member/center', 'ri:copper-coin-line', 'tab', '', 0, 'none', '', 'menu', 0, '', 105, 1, NULL, NULL),
(10, 4, '余额记录', 'balance', '/user/balance', 'member/center', 'ri:wallet-3-line', 'tab', '', 0, 'none', '', 'menu', 0, '', 106, 1, NULL, NULL),
(11, 4, '系统通知', 'notification', '/user/notification', 'member/center', 'ri:notification-3-line', 'tab', '', 0, 'none', '', 'menu', 0, '', 107, 1, NULL, NULL),
(100, 0, 'APP下载', 'app', '/app', 'app/index', 'ri:download-2-line', 'tab', '', 1, 'none', '', 'nav', 0, '', 20, 1, NULL, NULL),
(101, 0, '点读笔', 'pen', '/pen', 'pen/index', 'ri:pen-nib-line', 'tab', '', 1, 'none', '', 'nav', 0, '', 30, 1, NULL, NULL),
(102, 0, 'NFC教材', 'nfc', '/nfc', 'nfc/index', 'ri:nfc-line', 'tab', '', 1, 'none', '', 'nav', 0, '', 40, 1, NULL, NULL),
(103, 0, '团队介绍', 'team', '/team', 'team/index', 'ri:team-line', 'tab', '', 1, 'none', '', 'nav', 0, '', 50, 1, NULL, NULL),
(104, 0, '加入我们', 'join', '/join', 'join/index', 'ri:hand-heart-line', 'tab', '', 1, 'none', '', 'nav', 0, '', 60, 1, NULL, NULL);

CREATE TABLE `xy_member_group` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '分组ID',
  `name` varchar(32) NOT NULL DEFAULT '' COMMENT '分组名称',
  `rules` text COMMENT '权限规则（菜单ID列表，逗号分隔）',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：0=禁用 1=正常',
  `sort` int NOT NULL DEFAULT 0 COMMENT '排序',
  `remark` varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  `created_at` bigint unsigned DEFAULT NULL COMMENT '创建时间',
  `updated_at` bigint unsigned DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会员分组表';

INSERT INTO `xy_member_group` (`id`, `name`, `rules`, `status`, `sort`, `remark`, `created_at`, `updated_at`) VALUES
(1, '普通会员', '*', 1, 0, '默认分组', 1770908749, 1770908749),
(2, 'VIP会员', '1,2,3,4,5', 1, 10, 'VIP用户', 1770908749, 1770908749);

CREATE TABLE `xy_member_checkin` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `member_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '会员ID',
  `checkin_date` bigint unsigned DEFAULT NULL COMMENT '签到日期',
  `score` int NOT NULL DEFAULT 0 COMMENT '本次获得积分',
  `continuous_days` int NOT NULL DEFAULT 1 COMMENT '连续签到天数',
  `created_at` bigint unsigned DEFAULT NULL COMMENT '签到时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_member_date` (`member_id`, `checkin_date`),
  KEY `idx_member_id` (`member_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会员签到记录';

CREATE TABLE `xy_member_score_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `member_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '会员ID',
  `score` int NOT NULL DEFAULT 0 COMMENT '变动积分（正数=增加，负数=减少）',
  `before` int NOT NULL DEFAULT 0 COMMENT '变动前积分',
  `after` int NOT NULL DEFAULT 0 COMMENT '变动后积分',
  `memo` varchar(255) NOT NULL DEFAULT '' COMMENT '变动说明',
  `created_at` bigint unsigned DEFAULT NULL COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_member_id` (`member_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会员积分变动日志';

CREATE TABLE `xy_member_money_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `member_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '会员ID',
  `money` int NOT NULL DEFAULT 0 COMMENT '变动金额（分，正数=增加，负数=减少）',
  `before` int NOT NULL DEFAULT 0 COMMENT '变动前余额（分）',
  `after` int NOT NULL DEFAULT 0 COMMENT '变动后余额（分）',
  `memo` varchar(255) NOT NULL DEFAULT '' COMMENT '变动说明',
  `created_at` bigint unsigned DEFAULT NULL COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_member_id` (`member_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会员余额变动日志';

CREATE TABLE `xy_member_notice` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(255) NOT NULL DEFAULT '' COMMENT '通知标题',
  `content` text COMMENT '通知内容',
  `type` varchar(20) NOT NULL DEFAULT 'system' COMMENT '通知类型:system=系统通知,announce=公告,feature=功能更新,maintain=维护通知',
  `target` varchar(20) NOT NULL DEFAULT 'all' COMMENT '目标:all=全部会员,group=指定分组',
  `target_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '目标分组ID（target=group时有效）',
  `sender` varchar(50) NOT NULL DEFAULT '系统' COMMENT '发送者',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态:0=草稿,1=已发布',
  `created_at` bigint unsigned DEFAULT NULL COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_status_created` (`status`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会员通知';

INSERT INTO `xy_member_notice` (`id`, `title`, `content`, `type`, `target`, `target_id`, `sender`, `status`, `created_at`) VALUES
(1, '欢迎使用 XYGo Admin', '感谢您注册成为我们的会员！您可以在会员中心管理个人信息、查看积分和余额变动记录。每天记得签到领取积分哦！', 'system', 'all', 0, '系统', 1, 1770908749),
(2, '每日签到功能上线', '全新的每日签到功能现已上线！每日签到可获得随机积分奖励，连续签到天数越多，奖励越丰厚。快来试试吧！', 'feature', 'all', 0, '系统', 1, 1770908749);

CREATE TABLE `xy_member_notice_read` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `notice_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '通知ID',
  `member_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '会员ID',
  `read_at` bigint unsigned DEFAULT NULL COMMENT '阅读时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_notice_member` (`notice_id`, `member_id`),
  KEY `idx_member_id` (`member_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='会员通知已读记录';

CREATE TABLE `xy_school_info` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `dept_id` bigint unsigned NOT NULL,
  `school_code` varchar(50) NOT NULL DEFAULT '',
  `school_type` varchar(20) NOT NULL DEFAULT 'kindergarten',
  `address` varchar(255) NOT NULL DEFAULT '',
  `status` tinyint NOT NULL DEFAULT 1,
  `create_by` bigint unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_dept_id` (`dept_id`),
  KEY `idx_school_code` (`school_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_teacher` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL DEFAULT 0,
  `school_dept_id` bigint unsigned NOT NULL,
  `teacher_no` varchar(50) NOT NULL DEFAULT '',
  `full_name` varchar(50) NOT NULL DEFAULT '',
  `phone` varchar(20) NOT NULL DEFAULT '',
  `email` varchar(100) NOT NULL DEFAULT '',
  `avatar_url` varchar(500) NOT NULL DEFAULT '',
  `status` tinyint NOT NULL DEFAULT 1,
  `last_login_time` int unsigned NOT NULL DEFAULT 0,
  `create_by` bigint unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_school_dept_id` (`school_dept_id`),
  KEY `idx_teacher_no` (`teacher_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_class_info` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `dept_id` bigint unsigned NOT NULL,
  `school_dept_id` bigint unsigned NOT NULL,
  `grade_dept_id` bigint unsigned NOT NULL,
  `teacher_id` bigint unsigned NOT NULL DEFAULT 0,
  `max_students` int NOT NULL DEFAULT 30,
  `current_students` int NOT NULL DEFAULT 0,
  `description` varchar(255) NOT NULL DEFAULT '',
  `status` tinyint NOT NULL DEFAULT 1,
  `create_by` bigint unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_dept_id` (`dept_id`),
  KEY `idx_school_dept_id` (`school_dept_id`),
  KEY `idx_teacher_id` (`teacher_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_child` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL DEFAULT 0,
  `class_dept_id` bigint unsigned NOT NULL,
  `school_dept_id` bigint unsigned NOT NULL,
  `child_no` varchar(50) NOT NULL DEFAULT '',
  `full_name` varchar(50) NOT NULL DEFAULT '',
  `nickname` varchar(50) NOT NULL DEFAULT '',
  `gender` tinyint NOT NULL DEFAULT 0,
  `birth_date` date DEFAULT NULL,
  `id_card` varchar(18) NOT NULL DEFAULT '',
  `avatar_url` varchar(500) NOT NULL DEFAULT '',
  `status` tinyint NOT NULL DEFAULT 1,
  `create_by` bigint unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_class_dept_id` (`class_dept_id`),
  KEY `idx_school_dept_id` (`school_dept_id`),
  KEY `idx_child_no` (`child_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_parent` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL DEFAULT 0,
  `child_id` bigint unsigned NOT NULL,
  `full_name` varchar(50) NOT NULL DEFAULT '',
  `phone` varchar(20) NOT NULL DEFAULT '',
  `relationship` varchar(20) NOT NULL DEFAULT '',
  `audit_status` tinyint NOT NULL DEFAULT 0,
  `status` tinyint NOT NULL DEFAULT 1,
  `last_login_time` int unsigned NOT NULL DEFAULT 0,
  `create_by` bigint unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_child_id` (`child_id`),
  KEY `idx_phone` (`phone`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_learning_unit` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `unit_name` varchar(100) NOT NULL DEFAULT '',
  `unit_type` varchar(20) NOT NULL DEFAULT 'normal',
  `description` varchar(500) NOT NULL DEFAULT '',
  `difficulty_level` tinyint NOT NULL DEFAULT 1,
  `sequence_number` int NOT NULL DEFAULT 0,
  `icon_url` varchar(500) NOT NULL DEFAULT '',
  `banner_url` varchar(500) NOT NULL DEFAULT '',
  `status` tinyint NOT NULL DEFAULT 1,
  `create_by` bigint unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_sequence` (`sequence_number`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_learning_level` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `unit_id` bigint unsigned NOT NULL,
  `level_name` varchar(100) NOT NULL DEFAULT '',
  `description` varchar(500) NOT NULL DEFAULT '',
  `sequence_number` int NOT NULL DEFAULT 0,
  `min_score_to_pass` int NOT NULL DEFAULT 60,
  `time_limit_seconds` int NOT NULL DEFAULT 0,
  `unlock_condition` varchar(255) NOT NULL DEFAULT '',
  `status` tinyint NOT NULL DEFAULT 1,
  `create_by` bigint unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_unit_id` (`unit_id`),
  KEY `idx_sequence` (`sequence_number`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_learning_lesson` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `level_id` bigint unsigned NOT NULL,
  `content_type` varchar(20) NOT NULL DEFAULT 'pinyin',
  `content_value` varchar(100) NOT NULL DEFAULT '',
  `pinyin` varchar(100) NOT NULL DEFAULT '',
  `tone` tinyint NOT NULL DEFAULT 0,
  `audio_url` varchar(500) NOT NULL DEFAULT '',
  `image_url` varchar(500) NOT NULL DEFAULT '',
  `video_url` varchar(500) NOT NULL DEFAULT '',
  `example_word` varchar(100) NOT NULL DEFAULT '',
  `example_sentence` varchar(255) NOT NULL DEFAULT '',
  `tips` varchar(255) NOT NULL DEFAULT '',
  `status` tinyint NOT NULL DEFAULT 1,
  `create_by` bigint unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_level_id` (`level_id`),
  KEY `idx_content_type` (`content_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_learning_progress` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `child_id` bigint unsigned NOT NULL,
  `lesson_id` bigint unsigned NOT NULL,
  `level_id` bigint unsigned NOT NULL,
  `unit_id` bigint unsigned NOT NULL,
  `score` int NOT NULL DEFAULT 0,
  `accuracy_score` int NOT NULL DEFAULT 0,
  `fluency_score` int NOT NULL DEFAULT 0,
  `tone_score` int NOT NULL DEFAULT 0,
  `phone_score` int NOT NULL DEFAULT 0,
  `integrity_score` int NOT NULL DEFAULT 0,
  `stars` int NOT NULL DEFAULT 0,
  `is_passed` tinyint NOT NULL DEFAULT 0,
  `duration_seconds` int NOT NULL DEFAULT 0,
  `completed` tinyint NOT NULL DEFAULT 0,
  `is_rejected` tinyint NOT NULL DEFAULT 0,
  `except_info` int NOT NULL DEFAULT 0,
  `completed_time` int unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_child_id` (`child_id`),
  KEY `idx_lesson_id` (`lesson_id`),
  KEY `idx_level_id` (`level_id`),
  KEY `idx_completed` (`completed`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_child_level_status` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `child_id` bigint unsigned NOT NULL,
  `level_id` bigint unsigned NOT NULL,
  `status` varchar(20) NOT NULL DEFAULT 'locked',
  `best_score` int NOT NULL DEFAULT 0,
  `best_stars` int NOT NULL DEFAULT 0,
  `attempt_count` int NOT NULL DEFAULT 0,
  `first_completed_time` int unsigned NOT NULL DEFAULT 0,
  `last_played_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_child_level` (`child_id`, `level_id`),
  KEY `idx_child_id` (`child_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_daily_learning_summary` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `child_id` bigint unsigned NOT NULL,
  `class_dept_id` bigint unsigned NOT NULL,
  `school_dept_id` bigint unsigned NOT NULL,
  `summary_date` date NOT NULL,
  `lesson_count` int NOT NULL DEFAULT 0,
  `total_minutes` int NOT NULL DEFAULT 0,
  `avg_score` decimal(5,2) NOT NULL DEFAULT 0.00,
  `total_stars` int NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_child_date` (`child_id`, `summary_date`),
  KEY `idx_class_date` (`class_dept_id`, `summary_date`),
  KEY `idx_school_date` (`school_dept_id`, `summary_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_child_learning_stats` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `child_id` bigint unsigned NOT NULL,
  `total_lessons` int NOT NULL DEFAULT 0,
  `total_levels_completed` int NOT NULL DEFAULT 0,
  `total_units_completed` int NOT NULL DEFAULT 0,
  `total_stars` int NOT NULL DEFAULT 0,
  `avg_score` decimal(5,2) NOT NULL DEFAULT 0.00,
  `total_minutes` int NOT NULL DEFAULT 0,
  `consecutive_days` int NOT NULL DEFAULT 0,
  `longest_streak_days` int NOT NULL DEFAULT 0,
  `last_learning_date` date DEFAULT NULL,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_child_id` (`child_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_daily_learning_time` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `child_id` bigint unsigned NOT NULL DEFAULT 0,
  `learn_seconds` int NOT NULL DEFAULT 0,
  `ai_chat_seconds` int NOT NULL DEFAULT 0,
  `total_seconds` int NOT NULL DEFAULT 0,
  `record_date` date NOT NULL,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_child_date` (`child_id`, `record_date`),
  KEY `idx_record_date` (`record_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_admin_school` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `admin_user_id` bigint unsigned NOT NULL,
  `school_dept_id` bigint unsigned NOT NULL,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_admin_school` (`admin_user_id`, `school_dept_id`),
  KEY `idx_admin_user_id` (`admin_user_id`),
  KEY `idx_school_dept_id` (`school_dept_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_device_login` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL DEFAULT 0,
  `user_type` varchar(20) NOT NULL DEFAULT '',
  `device_id` varchar(128) NOT NULL DEFAULT '',
  `device_type` varchar(20) NOT NULL DEFAULT '',
  `device_name` varchar(128) NOT NULL DEFAULT '',
  `app_version` varchar(32) NOT NULL DEFAULT '',
  `refresh_token` varchar(256) NOT NULL DEFAULT '',
  `token_expire` int unsigned NOT NULL DEFAULT 0,
  `last_login_ip` varchar(45) NOT NULL DEFAULT '',
  `last_login_at` int unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_device_id` (`device_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE `xy_experience_scene` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `scene_name` varchar(128) NOT NULL DEFAULT '',
  `scene_type` varchar(32) NOT NULL DEFAULT '',
  `config` text,
  `status` tinyint NOT NULL DEFAULT 1,
  `sort` int NOT NULL DEFAULT 0,
  `remark` varchar(256) NOT NULL DEFAULT '',
  `create_by` bigint unsigned NOT NULL DEFAULT 0,
  `create_time` int unsigned NOT NULL DEFAULT 0,
  `update_time` int unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`),
  KEY `idx_scene_type` (`scene_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ============================================================
-- 系统表索引
-- ============================================================

ALTER TABLE `xy_admin_chat_message`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_session_id` (`session_id`),
  ADD KEY `idx_sender_id` (`sender_id`),
  ADD KEY `idx_created_at` (`created_at`);

ALTER TABLE `xy_admin_chat_session`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_creator_id` (`creator_id`),
  ADD KEY `idx_last_message_time` (`last_message_time`);

ALTER TABLE `xy_admin_chat_session_member`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_session_user` (`session_id`,`user_id`),
  ADD KEY `idx_user_id` (`user_id`),
  ADD KEY `idx_session_id` (`session_id`);

ALTER TABLE `xy_admin_dept`
  ADD PRIMARY KEY (`id`);

ALTER TABLE `xy_admin_dept_closure`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_ancestor` (`ancestor`),
  ADD KEY `idx_descendant` (`descendant`);

ALTER TABLE `xy_admin_field_perm`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_role_resource_field` (`role_id`,`resource`,`field_name`),
  ADD KEY `idx_role_id` (`role_id`),
  ADD KEY `idx_resource` (`resource`),
  ADD KEY `idx_status` (`status`);

ALTER TABLE `xy_admin_login_log`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_user_id` (`user_id`),
  ADD KEY `idx_username` (`username`),
  ADD KEY `idx_status` (`status`),
  ADD KEY `idx_created_at` (`created_at`);

ALTER TABLE `xy_admin_menu`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_parent_id` (`parent_id`),
  ADD KEY `idx_type` (`type`);

ALTER TABLE `xy_admin_notice`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_type` (`type`),
  ADD KEY `idx_status` (`status`),
  ADD KEY `idx_receiver` (`receiver_id`),
  ADD KEY `idx_created` (`created_at`);

ALTER TABLE `xy_admin_notice_read`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_notice_user` (`notice_id`,`user_id`),
  ADD KEY `idx_user` (`user_id`);

ALTER TABLE `xy_admin_operation_log`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_user_id` (`user_id`),
  ADD KEY `idx_module` (`module`),
  ADD KEY `idx_status` (`status`),
  ADD KEY `idx_created_at` (`created_at`);

ALTER TABLE `xy_admin_post`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_code` (`code`),
  ADD KEY `idx_status` (`status`),
  ADD KEY `idx_created_by` (`created_by`);

ALTER TABLE `xy_admin_role`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_role_key` (`key`);

ALTER TABLE `xy_admin_role_menu`
  ADD PRIMARY KEY (`role_id`,`menu_id`),
  ADD KEY `idx_menu_id` (`menu_id`);

ALTER TABLE `xy_admin_user`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_username` (`username`),
  ADD KEY `idx_dept_id` (`dept_id`),
  ADD KEY `idx_pid` (`pid`);

ALTER TABLE `xy_admin_user_post`
  ADD PRIMARY KEY (`user_id`,`post_id`),
  ADD KEY `idx_user_id` (`user_id`),
  ADD KEY `idx_post_id` (`post_id`);

ALTER TABLE `xy_admin_user_role`
  ADD PRIMARY KEY (`user_id`,`role_id`),
  ADD KEY `idx_role_id` (`role_id`);

ALTER TABLE `xy_captcha`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_key` (`key`);

ALTER TABLE `xy_sys_attachment`
  ADD PRIMARY KEY (`id`);

ALTER TABLE `xy_sys_config`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_config_key` (`key`),
  ADD KEY `idx_group_sort` (`group`,`sort`);

ALTER TABLE `xy_sys_cron`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_name` (`name`),
  ADD KEY `idx_group_id` (`group_id`),
  ADD KEY `idx_status` (`status`);

ALTER TABLE `xy_sys_cron_group`
  ADD PRIMARY KEY (`id`);

ALTER TABLE `xy_sys_cron_log`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_cron_id` (`cron_id`),
  ADD KEY `idx_created_at` (`created_at`);

ALTER TABLE `xy_sys_queue_config`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_topic` (`topic`);

ALTER TABLE `xy_sys_gen_codes`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uk_table` (`db_name`,`table_name`);

ALTER TABLE `xy_sys_gen_codes_column`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_gen_id` (`gen_id`);

-- ============================================================
-- AUTO_INCREMENT 设置
-- ============================================================

ALTER TABLE `xy_admin_chat_message`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '消息ID';

ALTER TABLE `xy_admin_chat_session`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '会话ID';

ALTER TABLE `xy_admin_chat_session_member`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键';

ALTER TABLE `xy_admin_dept`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '部门ID', AUTO_INCREMENT=5;

ALTER TABLE `xy_admin_dept_closure`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID', AUTO_INCREMENT=11;

ALTER TABLE `xy_admin_field_perm`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键';

ALTER TABLE `xy_admin_login_log`
  MODIFY `id` int(10) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '日志ID';

ALTER TABLE `xy_admin_menu`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '菜单ID', AUTO_INCREMENT=846;

ALTER TABLE `xy_admin_notice`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键';

ALTER TABLE `xy_admin_notice_read`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键';

ALTER TABLE `xy_admin_operation_log`
  MODIFY `id` int(10) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '日志ID';

ALTER TABLE `xy_admin_post`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '岗位ID', AUTO_INCREMENT=4;

ALTER TABLE `xy_admin_role`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '角色ID', AUTO_INCREMENT=4;

ALTER TABLE `xy_admin_user`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '管理员ID', AUTO_INCREMENT=2;

ALTER TABLE `xy_captcha`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT;

ALTER TABLE `xy_sys_attachment`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID';

ALTER TABLE `xy_sys_config`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键', AUTO_INCREMENT=79;

ALTER TABLE `xy_sys_cron`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '任务ID', AUTO_INCREMENT=3;

ALTER TABLE `xy_sys_cron_group`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '分组ID', AUTO_INCREMENT=3;

ALTER TABLE `xy_sys_cron_log`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '日志ID';

ALTER TABLE `xy_sys_queue_config`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID', AUTO_INCREMENT=5;

ALTER TABLE `xy_sys_gen_codes`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键';

ALTER TABLE `xy_sys_gen_codes_column`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键';

-- ============================================================
-- 短信模块
-- ============================================================

CREATE TABLE IF NOT EXISTS `xy_sms_template` (
    `id`                   bigint unsigned NOT NULL AUTO_INCREMENT,
    `title`                varchar(128) NOT NULL DEFAULT '' COMMENT '模板标题',
    `code`                 varchar(64)  NOT NULL DEFAULT '' COMMENT '模板唯一标识',
    `content`              text          NOT NULL COMMENT '短信文案（含变量占位 ${var}）',
    `provider_template_id` varchar(64)  NOT NULL DEFAULT '' COMMENT '服务商模板ID',
    `variables`            json          DEFAULT NULL COMMENT '模板变量列表 JSON',
    `related_variable_id`  bigint unsigned NOT NULL DEFAULT 0 COMMENT '关联文案变量ID',
    `status`               tinyint       NOT NULL DEFAULT 1 COMMENT '状态：1=启用 0=禁用',
    `sort`                 int           NOT NULL DEFAULT 0 COMMENT '排序',
    `remark`               varchar(255)  NOT NULL DEFAULT '' COMMENT '备注',
    `created_by`           bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `updated_by`           bigint unsigned NOT NULL DEFAULT 0 COMMENT '更新人ID',
    `create_time`          bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建时间（Unix秒）',
    `update_time`          bigint unsigned NOT NULL DEFAULT 0 COMMENT '更新时间（Unix秒）',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_sms_template_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='短信模板';

CREATE TABLE IF NOT EXISTS `xy_sms_variable` (
    `id`            bigint unsigned NOT NULL AUTO_INCREMENT,
    `title`         varchar(128) NOT NULL DEFAULT '' COMMENT '变量标题',
    `name`          varchar(64)  NOT NULL DEFAULT '' COMMENT '变量名',
    `source_type`   tinyint      NOT NULL DEFAULT 1 COMMENT '来源类型：1=字段提取 2=SQL查询 3=内置Helper',
    `sql_query`     text         NOT NULL COMMENT 'SQL查询语句',
    `method_name`   varchar(128) NOT NULL DEFAULT '' COMMENT 'Helper方法路径',
    `shared_count`  int          NOT NULL DEFAULT 0 COMMENT '共通数据数',
    `status`        tinyint      NOT NULL DEFAULT 1 COMMENT '状态：1=启用 0=禁用',
    `created_by`    bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `updated_by`    bigint unsigned NOT NULL DEFAULT 0 COMMENT '更新人ID',
    `create_time`   bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建时间（Unix秒）',
    `update_time`   bigint unsigned NOT NULL DEFAULT 0 COMMENT '更新时间（Unix秒）',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_sms_variable_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='短信模板变量';

CREATE TABLE IF NOT EXISTS `xy_sms_log` (
    `id`             bigint unsigned NOT NULL AUTO_INCREMENT,
    `phone`          varchar(20)  NOT NULL DEFAULT '' COMMENT '手机号',
    `template_code`  varchar(64)  NOT NULL DEFAULT '' COMMENT '使用的模板标识',
    `driver`         varchar(32)  NOT NULL DEFAULT '' COMMENT '驱动名',
    `content`        text         NOT NULL COMMENT '实际发送内容',
    `params`         json         DEFAULT NULL COMMENT '发送参数 JSON',
    `status`         tinyint      NOT NULL DEFAULT 0 COMMENT '状态：1=成功 0=失败',
    `request_id`     varchar(128) NOT NULL DEFAULT '' COMMENT '服务商返回请求ID',
    `error_msg`      text         NOT NULL COMMENT '错误信息',
    `create_time`    bigint unsigned NOT NULL DEFAULT 0 COMMENT '发送时间（Unix秒）',
    PRIMARY KEY (`id`),
    KEY `idx_sms_log_phone` (`phone`),
    KEY `idx_sms_log_template_code` (`template_code`),
    KEY `idx_sms_log_create_time` (`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='短信发送日志';

INSERT IGNORE INTO `xy_sms_template` (`title`, `code`, `content`, `provider_template_id`, `variables`, `status`, `sort`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES
('用户注册', 'user_register', '{1}为您的登录验证码，请于{2}分钟内填写，如非本人操作，请忽略本短信。', '2627353', '["code", "expire_minutes"]', 1, 10, '', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('登录验证', 'user_login', '{1}为您的登录验证码，请于{2}分钟内填写，如非本人操作，请忽略本短信。', '2627353', '["code", "expire_minutes"]', 1, 20, '', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('修改密码', 'reset_password', '【${site_name}】您正在修改密码，验证码为：${code}，有效期${expire_minutes}分钟。如非本人操作，请立即修改密码。', '', '["code", "expire_minutes", "site_name"]', 1, 30, '', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('订单通知', 'order_notify', '【${site_name}】您的订单已提交成功，请保持手机畅通。', '', '["site_name"]', 1, 40, '', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

INSERT IGNORE INTO `xy_sms_variable` (`title`, `name`, `source_type`, `sql_query`, `method_name`, `shared_count`, `status`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES
('验证码', 'code', 1, '', '', 0, 1, 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('手机号', 'mobile', 1, '', '', 0, 1, 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('平台名称', 'site_name', 1, '', '', 0, 1, 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('过期时间(分钟)', 'expire_minutes', 1, '', '', 0, 1, 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;