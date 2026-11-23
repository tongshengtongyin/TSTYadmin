CREATE TABLE IF NOT EXISTS `xy_registration_code` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `code` varchar(8) NOT NULL COMMENT '许可码（8位大写字母+数字）',
  `status` varchar(10) NOT NULL DEFAULT 'unused' COMMENT '状态: unused/used/revoked/expired',
  `expire_time` bigint NOT NULL DEFAULT 0 COMMENT '过期时间戳（秒）',
  `used_by_child_id` bigint unsigned NOT NULL DEFAULT 0 COMMENT '使用人幼儿ID',
  `used_at` bigint NOT NULL DEFAULT 0 COMMENT '使用时间戳（秒）',
  `create_by` bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人管理员ID',
  `create_time` int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间戳',
  `update_time` int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间戳',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_code` (`code`),
  KEY `idx_status` (`status`),
  KEY `idx_expire_time` (`expire_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='幼儿注册许可码表';
