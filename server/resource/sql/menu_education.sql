-- ============================================================
-- 童声同音管理平台 - 业务菜单配置 SQL
-- 在 xy_admin_menu 表中配置教育管理菜单层级
-- 使用固定 ID，确保可重复执行（先 DELETE 再 INSERT）
-- ============================================================

-- 先清理旧数据（如果存在）
DELETE FROM `xy_admin_menu` WHERE `id` BETWEEN 830 AND 844;

-- 教育管理目录 (id=830, type=1)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (830, 0, 1, '教育管理', 'Education', '/education', '/index/index', '', 'ri:graduation-cap-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 100, 1, '教育管理目录', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 学校管理 (id=831, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (831, 830, 2, '学校管理', 'School', 'school', '/education/school/index', 'education_school', 'ri:school-line', 0, 1, '', '', '["GET /admin/school/list","GET /admin/school/view","POST /admin/school/save","POST /admin/school/delete"]', 0, 0, 0, '', '', 0, 0, 1, 1, '学校管理', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 班级管理 (id=832, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (832, 830, 2, '班级管理', 'Class', 'class', '/education/class/index', 'education_class', 'ri:team-line', 0, 1, '', '', '["GET /admin/class/list","GET /admin/class/view","POST /admin/class/save","POST /admin/class/delete"]', 0, 0, 0, '', '', 0, 0, 2, 1, '班级管理', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 幼儿管理 (id=833, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (833, 830, 2, '幼儿管理', 'Child', 'child', '/education/child/index', 'education_child', 'ri:bear-smile-line', 0, 1, '', '', '["GET /admin/child/list","GET /admin/child/view","POST /admin/child/save","POST /admin/child/delete"]', 0, 0, 0, '', '', 0, 0, 3, 1, '幼儿管理', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 教师管理 (id=834, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (834, 830, 2, '教师管理', 'Teacher', 'teacher', '/education/teacher/index', 'education_teacher', 'ri:user-star-line', 0, 1, '', '', '["GET /admin/teacher/list","GET /admin/teacher/view","POST /admin/teacher/save","POST /admin/teacher/delete"]', 0, 0, 0, '', '', 0, 0, 4, 1, '教师管理', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 家长管理 (id=835, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (835, 830, 2, '家长管理', 'Parent', 'parent', '/education/parent/index', 'education_parent', 'ri:parent-line', 0, 1, '', '', '["GET /admin/parent/list","GET /admin/parent/view","POST /admin/parent/save","POST /admin/parent/delete","POST /admin/parent/audit"]', 0, 0, 0, '', '', 0, 0, 5, 1, '家长管理', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 学习内容目录 (id=836, type=1)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (836, 830, 1, '学习内容', 'LearningContent', 'learning', '/education/learning/index', '', 'ri:book-open-line', 0, 0, '', '', '', 0, 0, 0, '', '', 0, 0, 6, 1, '学习内容管理', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 学习单元 (id=837, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (837, 836, 2, '学习单元', 'LearningUnit', 'unit', '/education/learning/unit/index', 'education_learning_unit', 'ri:folder-line', 0, 1, '', '', '["GET /admin/learningUnit/list","GET /admin/learningUnit/view","POST /admin/learningUnit/save","POST /admin/learningUnit/delete"]', 0, 0, 0, '', '', 0, 0, 1, 1, '学习单元管理', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 学习关卡 (id=838, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (838, 836, 2, '学习关卡', 'LearningLevel', 'level', '/education/learning/level/index', 'education_learning_level', 'ri:flag-line', 0, 1, '', '', '["GET /admin/learningLevel/list","GET /admin/learningLevel/view","POST /admin/learningLevel/save","POST /admin/learningLevel/delete"]', 0, 0, 0, '', '', 0, 0, 2, 1, '学习关卡管理', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 学习课次 (id=839, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (839, 836, 2, '学习课次', 'LearningLesson', 'lesson', '/education/learning/lesson/index', 'education_learning_lesson', 'ri:play-circle-line', 0, 1, '', '', '["GET /admin/learningLesson/list","GET /admin/learningLesson/view","POST /admin/learningLesson/save","POST /admin/learningLesson/delete"]', 0, 0, 0, '', '', 0, 0, 3, 1, '学习课次管理', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 学习报告 (id=840, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (840, 830, 2, '学习报告', 'LearningReport', 'learning-report', '/education/learning-report/index', 'education_learning_report', 'ri:bar-chart-2-line', 0, 1, '', '', '["GET /admin/learningProgress/list","GET /admin/education/learning-report","GET /admin/education/class-report","GET /admin/education/school-report"]', 0, 0, 0, '', '', 0, 0, 7, 1, '学习报告', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 数据大屏 (id=841, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (841, 830, 2, '数据大屏', 'DataScreen', 'data-screen', '/education/data-screen/index', 'education_data_screen', 'ri:dashboard-line', 0, 1, '', '', '["GET /admin/data-screen/overview","GET /admin/data-screen/region-rank","GET /admin/data-screen/school-rank"]', 0, 0, 0, '', '', 0, 0, 8, 1, '数据大屏（仅区级及以上可见）', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 报表导出 (id=842, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (842, 830, 2, '报表导出', 'ReportExport', 'report-export', '/education/report-export/index', 'education_report_export', 'ri:download-line', 0, 1, '', '', '["GET /admin/education/report-export"]', 0, 0, 0, '', '', 0, 0, 9, 1, '报表导出（仅学校级及以上可见）', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 体验模块 (id=843, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (843, 830, 2, '体验模块', 'ExperienceScene', 'experience', '/education/experience/index', 'education_experience_scene', 'ri:star-line', 0, 1, '', '', '["GET /admin/experienceScene/list","GET /admin/experienceScene/view","POST /admin/experienceScene/save","POST /admin/experienceScene/delete"]', 0, 0, 0, '', '', 0, 0, 10, 1, '体验模块场景配置', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 许可码管理 (id=844, type=2)
INSERT INTO `xy_admin_menu` (`id`, `parent_id`, `type`, `title`, `name`, `path`, `component`, `resource`, `icon`, `hidden`, `keep_alive`, `redirect`, `frame_src`, `perms`, `is_frame`, `affix`, `show_badge`, `badge_text`, `active_path`, `hide_tab`, `is_full_page`, `sort`, `status`, `remark`, `created_by`, `updated_by`, `create_time`, `update_time`)
VALUES (844, 830, 2, '许可码管理', 'RegistrationCode', 'registration-code', '/education/registration-code/index', 'xy_registration_code', 'ri:ticket-line', 0, 1, '', '', '["GET /admin/registration-code/list","POST /admin/registration-code/generate","POST /admin/registration-code/batch-generate","POST /admin/registration-code/revoke"]', 0, 0, 0, '', '', 0, 0, 11, 1, '幼儿注册许可码管理', 0, 0, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());
