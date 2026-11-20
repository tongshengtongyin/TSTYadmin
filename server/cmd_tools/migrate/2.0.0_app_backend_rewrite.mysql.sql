-- Migration: 2.0.0
-- Description: APP后端重写 - 数据库字段变更 + 配置注册
-- 注意：所有敏感凭证（API Key、Secret等）不在此脚本中，请通过 config.yaml 或管理后台手动配置

-- 1. xy_child 表新增字段（若不存在）
ALTER TABLE `xy_child`
  ADD COLUMN IF NOT EXISTS `username` VARCHAR(50) NULL COMMENT '登录用户名' AFTER `child_no`,
  ADD COLUMN IF NOT EXISTS `password_hash` VARCHAR(255) NULL COMMENT 'BCrypt密码哈希' AFTER `username`,
  ADD COLUMN IF NOT EXISTS `status` VARCHAR(20) NOT NULL DEFAULT 'active' COMMENT '账号状态: active/inactive' AFTER `password_hash`;

-- 为 username 创建唯一索引（若不存在）
ALTER TABLE `xy_child`
  ADD UNIQUE INDEX IF NOT EXISTS `idx_username` (`username`);

-- 2. xy_parent 表确认/新增字段
ALTER TABLE `xy_parent`
  ADD COLUMN IF NOT EXISTS `password_hash` VARCHAR(255) NULL COMMENT 'BCrypt密码哈希' AFTER `phone`;

-- 3. xy_child_level_status 表确认 status 值域
-- 现有值域可能为 locked/in_progress/completed，需扩展为 locked/unlocked/completed/perfect
-- 注意：此操作不修改现有数据，仅确认字段定义

-- 4. xy_sys_config 注册 app_backend 配置分组
UPDATE xy_sys_config
SET value = JSON_ARRAY_APPEND(value, '$', JSON_OBJECT('group','app_backend','groupName','APP后端配置','icon','ri:settings-3-line','description','童声同音APP后端服务配置','sort',80)),
    update_time = UNIX_TIMESTAMP()
WHERE `key` = 'config_group'
  AND JSON_VALID(value)
  AND NOT JSON_CONTAINS(value, '{"group":"app_backend"}');

-- 5. xy_sys_config 插入 app_backend 配置项（值为空，请通过管理后台或 config.yaml 手动填入实际凭证）
INSERT IGNORE INTO `xy_sys_config` (`group`, `group_name`, `name`, `key`, `value`, `type`, `options`, `rules`, `sort`, `remark`, `allow_del`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES
('app_backend', 'APP后端配置', 'JWT密钥', 'app_jwt_secret', '', 'text', NULL, NULL, 10, 'APP端JWT签名密钥，请手动配置', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', '讯飞AppID', 'xunfei_app_id', '', 'text', NULL, NULL, 20, '讯飞开放平台AppID，请手动配置', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', '讯飞ApiKey', 'xunfei_api_key', '', 'text', NULL, NULL, 30, '讯飞开放平台ApiKey，请手动配置', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', '讯飞ApiSecret', 'xunfei_api_secret', '', 'text', NULL, NULL, 40, '讯飞开放平台ApiSecret，请手动配置', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'ISE Host', 'xunfei_ise_host', 'ise-api.xfyun.cn', 'text', NULL, NULL, 50, '讯飞语音评测API主机', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'ISE Path', 'xunfei_ise_path', '/v2/open-ise', 'text', NULL, NULL, 60, '讯飞语音评测API路径', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'TTS Host', 'xunfei_tts_host', 'cbm01.cn-huabei-1.xf-yun.com', 'text', NULL, NULL, 70, '讯飞语音合成API主机', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'TTS Path', 'xunfei_tts_path', '/v1/private/mcd9m97e6', 'text', NULL, NULL, 80, '讯飞语音合成API路径', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'TTS ServiceType', 'xunfei_tts_service_type', 'mcd9m97e6', 'text', NULL, NULL, 85, '讯飞语音合成服务类型标识', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'RTC AppID', 'volc_rtc_app_id', '', 'text', NULL, NULL, 90, '火山引擎RTC AppID，请手动配置', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'RTC AppKey', 'volc_rtc_app_key', '', 'text', NULL, NULL, 100, '火山引擎RTC AppKey，请手动配置', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', '火山AccessKeyID', 'volc_access_key_id', '', 'text', NULL, NULL, 110, '火山引擎AccessKeyID，请手动配置', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', '火山SecretKey', 'volc_secret_key', '', 'text', NULL, NULL, 120, '火山引擎SecretKey，请手动配置', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'RTC API Host', 'volc_rtc_api_host', 'rtc.volcengineapi.com', 'text', NULL, NULL, 130, '火山引擎RTC API主机', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'RTC Start Chat Path', 'volc_rtc_start_chat_path', '/api/v1/rtc/voicechat/start', 'text', NULL, NULL, 135, '火山引擎开始语音对话API路径', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'RTC Stop Chat Path', 'volc_rtc_stop_chat_path', '/api/v1/rtc/voicechat/stop', 'text', NULL, NULL, 136, '火山引擎停止语音对话API路径', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'RTC Token过期秒数', 'volc_rtc_token_expire', '86400', 'number', NULL, NULL, 140, 'RTC进房Token过期时间（秒）', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'ASR AppID', 'volc_asr_app_id', '', 'text', NULL, NULL, 150, '火山引擎ASR AppID，请手动配置', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'ASR Cluster', 'volc_asr_cluster', 'volcengine_streaming_common', 'text', NULL, NULL, 160, '火山引擎ASR集群', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'LLM Endpoint ID', 'volc_llm_endpoint_id', '', 'text', NULL, NULL, 170, '火山引擎LLM Endpoint ID，请手动配置', 0, 0, 0, 0, 0),
('app_backend', 'APP后端配置', 'TTS AppID', 'volc_tts_app_id', '', 'text', NULL, NULL, 180, '火山引擎TTS AppID，请手动配置', 0, 0, 0, 0, 0);
