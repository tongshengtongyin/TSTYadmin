-- Migration: 1.5.1
-- Description: 新增 APP下载配置分组（app_download），包含 iOS/Android 下载链接、版本号、系统要求、下载开关

UPDATE xy_sys_config
SET value = JSON_ARRAY_APPEND(value, '$', JSON_OBJECT('group','app_download','groupName','APP下载配置','icon','ri:download-cloud-2-line','description','配置APP下载链接和版本信息','sort',70)),
    update_time = UNIX_TIMESTAMP()
WHERE `key` = 'config_group'
  AND JSON_VALID(value)
  AND NOT JSON_CONTAINS(value, '{"group":"app_download"}');

INSERT IGNORE INTO `xy_sys_config` (`group`, `group_name`, `name`, `key`, `value`, `type`, `options`, `rules`, `sort`, `remark`, `allow_del`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES
('app_download', 'APP下载配置', 'iOS下载链接', 'app_ios_download_url', 'https://apps.apple.com/app/id-placeholder', 'text', NULL, NULL, 10, 'App Store下载链接，替换为实际应用链接', 0, 0, 0, 0, 0),
('app_download', 'APP下载配置', 'Android下载链接', 'app_android_download_url', 'https://gitcode.com/tongshengtongyin/TSTY/releases/download/v2.0.6/app-release.apk', 'text', NULL, NULL, 20, 'APK直接下载链接', 0, 0, 0, 0, 0),
('app_download', 'APP下载配置', 'APP版本号', 'app_version', '2.0.6', 'text', NULL, NULL, 30, '当前发布的APP版本号', 1, 0, 0, 0, 0),
('app_download', 'APP下载配置', 'iOS最低版本要求', 'app_ios_min_version', 'iOS 12+', 'text', NULL, NULL, 40, 'iOS系统最低版本要求', 1, 0, 0, 0, 0),
('app_download', 'APP下载配置', 'Android最低版本要求', 'app_android_min_version', 'Android 5+', 'text', NULL, NULL, 50, 'Android系统最低版本要求', 1, 0, 0, 0, 0),
('app_download', 'APP下载配置', '下载功能开关', 'app_download_enabled', '1', 'switch', NULL, NULL, 60, '关闭后前台下载按钮将变为不可点击状态', 0, 0, 0, 0, 0);
