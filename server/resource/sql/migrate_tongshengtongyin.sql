-- ============================================================
-- 童声同音 - 数据库迁移脚本
-- 从 tongsheng 迁移到 tongshengtongyin
-- 补充缺失的表和字段
-- ============================================================

-- 1. 新建设备登录表
CREATE TABLE IF NOT EXISTS `xy_device_login` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `user_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '用户ID',
  `device_id` varchar(128) NOT NULL DEFAULT '' COMMENT '设备唯一标识',
  `device_type` varchar(20) NOT NULL DEFAULT '' COMMENT '设备类型:android/ios',
  `device_name` varchar(128) NOT NULL DEFAULT '' COMMENT '设备名称',
  `app_version` varchar(32) NOT NULL DEFAULT '' COMMENT 'APP版本号',
  `refresh_token` varchar(256) NOT NULL DEFAULT '' COMMENT '刷新令牌',
  `token_expire` int unsigned NOT NULL DEFAULT 0 COMMENT '令牌过期时间',
  `last_login_ip` varchar(45) NOT NULL DEFAULT '' COMMENT '最后登录IP',
  `last_login_at` int unsigned NOT NULL DEFAULT 0 COMMENT '最后登录时间',
  `create_time` int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
  `update_time` int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_device_id` (`device_id`),
  KEY `idx_refresh_token` (`refresh_token`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='设备登录记录表';

-- 2. 新建每日学习时长表
CREATE TABLE IF NOT EXISTS `xy_daily_learning_time` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `child_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '幼儿ID',
  `learn_seconds` int NOT NULL DEFAULT 0 COMMENT '学习秒数',
  `ai_chat_seconds` int NOT NULL DEFAULT 0 COMMENT 'AI对话秒数',
  `total_seconds` int NOT NULL DEFAULT 0 COMMENT '总秒数',
  `record_date` date NOT NULL COMMENT '记录日期',
  `create_time` int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
  `update_time` int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_child_date` (`child_id`, `record_date`),
  KEY `idx_record_date` (`record_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='每日学习时长表';

-- 3. 学习进度表添加缺失字段
ALTER TABLE `xy_learning_progress`
  ADD COLUMN IF NOT EXISTS `accuracy_score` int NOT NULL DEFAULT 0 COMMENT '准确度得分' AFTER `score`,
  ADD COLUMN IF NOT EXISTS `fluency_score` int NOT NULL DEFAULT 0 COMMENT '流畅度得分' AFTER `accuracy_score`,
  ADD COLUMN IF NOT EXISTS `tone_score` int NOT NULL DEFAULT 0 COMMENT '声调得分' AFTER `fluency_score`,
  ADD COLUMN IF NOT EXISTS `phone_score` int NOT NULL DEFAULT 0 COMMENT '音素得分' AFTER `tone_score`,
  ADD COLUMN IF NOT EXISTS `integrity_score` int NOT NULL DEFAULT 0 COMMENT '完整度得分' AFTER `phone_score`,
  ADD COLUMN IF NOT EXISTS `stars` int NOT NULL DEFAULT 0 COMMENT '星星数(1-3)' AFTER `integrity_score`,
  ADD COLUMN IF NOT EXISTS `is_passed` tinyint NOT NULL DEFAULT 0 COMMENT '是否通过通关线:0否,1是' AFTER `stars`,
  ADD COLUMN IF NOT EXISTS `is_rejected` tinyint NOT NULL DEFAULT 0 COMMENT '是否被拒绝:0否,1是' AFTER `completed`,
  ADD COLUMN IF NOT EXISTS `except_info` int NOT NULL DEFAULT 0 COMMENT '异常信息码' AFTER `is_rejected`;

-- 4. 幼儿关卡状态表添加缺失字段
ALTER TABLE `xy_child_level_status`
  ADD COLUMN IF NOT EXISTS `best_stars` int NOT NULL DEFAULT 0 COMMENT '最高星星数' AFTER `best_score`;

-- 5. 幼儿学习统计表添加缺失字段
ALTER TABLE `xy_child_learning_stats`
  ADD COLUMN IF NOT EXISTS `total_levels_completed` int NOT NULL DEFAULT 0 COMMENT '总关卡完成数' AFTER `total_lessons`,
  ADD COLUMN IF NOT EXISTS `total_units_completed` int NOT NULL DEFAULT 0 COMMENT '总单元完成数' AFTER `total_levels_completed`,
  ADD COLUMN IF NOT EXISTS `longest_streak_days` int NOT NULL DEFAULT 0 COMMENT '最长连续学习天数' AFTER `consecutive_days`;

-- 6. 确认部门闭包表索引
ALTER TABLE `xy_admin_dept_closure`
  ADD INDEX IF NOT EXISTS `idx_ancestor` (`ancestor`),
  ADD INDEX IF NOT EXISTS `idx_descendant` (`descendant`),
  ADD INDEX IF NOT EXISTS `idx_ancestor_descendant` (`ancestor`, `descendant`);

-- 7. 确认部门表索引
ALTER TABLE `xy_admin_dept`
  ADD INDEX IF NOT EXISTS `idx_parent_id` (`parent_id`),
  ADD INDEX IF NOT EXISTS `idx_dept_type` (`dept_type`),
  ADD INDEX IF NOT EXISTS `idx_region_code` (`region_code`);

-- 8. 确认角色表数据范围索引
ALTER TABLE `xy_admin_role`
  ADD INDEX IF NOT EXISTS `idx_data_scope` (`data_scope`),
  ADD INDEX IF NOT EXISTS `idx_pid` (`pid`);

-- 9. 家长表添加审核状态字段
ALTER TABLE `xy_parent`
  ADD COLUMN IF NOT EXISTS `audit_status` tinyint NOT NULL DEFAULT 0 COMMENT '审核状态:0待审核,1已通过,2已拒绝' AFTER `relationship`;

-- 10. 新建体验场景配置表
CREATE TABLE IF NOT EXISTS `xy_experience_scene` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `scene_name` varchar(128) NOT NULL DEFAULT '' COMMENT '场景名称',
  `scene_type` varchar(32) NOT NULL DEFAULT '' COMMENT '场景类型',
  `config` text COMMENT '场景配置(JSON)',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态:0禁用,1启用',
  `sort` int NOT NULL DEFAULT 0 COMMENT '排序',
  `remark` varchar(256) NOT NULL DEFAULT '' COMMENT '备注',
  `create_by` bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人',
  `create_time` int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
  `update_time` int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`),
  KEY `idx_scene_type` (`scene_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='体验场景配置表';
