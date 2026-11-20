-- 童声同音前台导航菜单更新
-- 1. 删除旧模板导航菜单（文档、案例、社区、更新日志及其子菜单）
-- 2. 插入童声同音导航菜单（APP下载、点读笔、NFC教材、团队介绍、加入我们）
--
-- 注意：MySQL 多语句执行不可靠，需逐条执行

DELETE FROM `xy_member_menu` WHERE id IN (1, 2, 3, 16, 12, 13, 14, 15);

INSERT INTO `xy_member_menu` (`id`, `pid`, `title`, `name`, `path`, `component`, `icon`, `menu_type`, `url`, `no_login_valid`, `extend`, `remark`, `type`, `nav_show_children`, `permission`, `sort`, `status`, `created_at`, `updated_at`) VALUES (100, 0, 'APP下载', 'app', '/app', 'app/index', 'ri:download-2-line', 'tab', '', 1, 'none', '', 'nav', 0, '', 20, 1, NULL, NULL);

INSERT INTO `xy_member_menu` (`id`, `pid`, `title`, `name`, `path`, `component`, `icon`, `menu_type`, `url`, `no_login_valid`, `extend`, `remark`, `type`, `nav_show_children`, `permission`, `sort`, `status`, `created_at`, `updated_at`) VALUES (101, 0, '点读笔', 'pen', '/pen', 'pen/index', 'ri:pen-nib-line', 'tab', '', 1, 'none', '', 'nav', 0, '', 30, 1, NULL, NULL);

INSERT INTO `xy_member_menu` (`id`, `pid`, `title`, `name`, `path`, `component`, `icon`, `menu_type`, `url`, `no_login_valid`, `extend`, `remark`, `type`, `nav_show_children`, `permission`, `sort`, `status`, `created_at`, `updated_at`) VALUES (102, 0, 'NFC教材', 'nfc', '/nfc', 'nfc/index', 'ri:nfc-line', 'tab', '', 1, 'none', '', 'nav', 0, '', 40, 1, NULL, NULL);

INSERT INTO `xy_member_menu` (`id`, `pid`, `title`, `name`, `path`, `component`, `icon`, `menu_type`, `url`, `no_login_valid`, `extend`, `remark`, `type`, `nav_show_children`, `permission`, `sort`, `status`, `created_at`, `updated_at`) VALUES (103, 0, '团队介绍', 'team', '/team', 'team/index', 'ri:team-line', 'tab', '', 1, 'none', '', 'nav', 0, '', 50, 1, NULL, NULL);

INSERT INTO `xy_member_menu` (`id`, `pid`, `title`, `name`, `path`, `component`, `icon`, `menu_type`, `url`, `no_login_valid`, `extend`, `remark`, `type`, `nav_show_children`, `permission`, `sort`, `status`, `created_at`, `updated_at`) VALUES (104, 0, '加入我们', 'join', '/join', 'join/index', 'ri:hand-heart-line', 'tab', '', 1, 'none', '', 'nav', 0, '', 60, 1, NULL, NULL);
