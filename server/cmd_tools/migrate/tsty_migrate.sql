-- ============================================================
-- 童声同音 - 学前教育管理系统 数据库迁移脚本
-- 从 RuoYi(Java) 迁移到 XYGo Admin(GoFrame) 框架
-- 层级管理：中央→省→市→区→社区→学校→年级→班级→家长/幼儿
-- ============================================================

-- 1. 扩展部门表，增加层级类型字段
ALTER TABLE xy_admin_dept ADD COLUMN dept_type tinyint NOT NULL DEFAULT 0 COMMENT '层级类型:0普通部门,1国家,2省,3市,4区,5社区,6学校,7年级,8班级' AFTER parent_id;
ALTER TABLE xy_admin_dept ADD COLUMN region_code varchar(12) DEFAULT '' COMMENT '行政区划代码' AFTER dept_type;
ALTER TABLE xy_admin_dept ADD COLUMN contact_person varchar(50) DEFAULT '' COMMENT '联系人' AFTER region_code;
ALTER TABLE xy_admin_dept ADD COLUMN contact_phone varchar(20) DEFAULT '' COMMENT '联系电话' AFTER contact_person;
ALTER TABLE xy_admin_dept ADD COLUMN logo_url varchar(500) DEFAULT '' COMMENT 'Logo地址' AFTER contact_phone;
ALTER TABLE xy_admin_dept ADD COLUMN description text COMMENT '描述' AFTER logo_url;

-- 2. 学校扩展信息表
CREATE TABLE IF NOT EXISTS xy_school_info (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    dept_id bigint unsigned NOT NULL COMMENT '关联部门ID(xy_admin_dept.id)',
    school_code varchar(50) NOT NULL DEFAULT '' COMMENT '学校编码',
    school_type varchar(20) NOT NULL DEFAULT 'kindergarten' COMMENT '学校类型:kindergarten幼儿园,preschool学前班',
    address varchar(255) NOT NULL DEFAULT '' COMMENT '详细地址',
    status tinyint NOT NULL DEFAULT 1 COMMENT '状态:0禁用,1启用',
    create_by bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人',
    create_time int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
    update_time int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_dept_id (dept_id),
    KEY idx_school_code (school_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='学校扩展信息表';

-- 3. 班级扩展信息表
CREATE TABLE IF NOT EXISTS xy_class_info (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    dept_id bigint unsigned NOT NULL COMMENT '关联部门ID(xy_admin_dept.id,班级节点)',
    school_dept_id bigint unsigned NOT NULL COMMENT '所属学校部门ID',
    grade_dept_id bigint unsigned NOT NULL COMMENT '所属年级部门ID',
    teacher_id bigint unsigned NOT NULL DEFAULT 0 COMMENT '班主任教师ID',
    max_students int NOT NULL DEFAULT 30 COMMENT '最大学生数',
    current_students int NOT NULL DEFAULT 0 COMMENT '当前学生数',
    description varchar(255) NOT NULL DEFAULT '' COMMENT '班级描述',
    status tinyint NOT NULL DEFAULT 1 COMMENT '状态:0禁用,1启用',
    create_by bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人',
    create_time int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
    update_time int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_dept_id (dept_id),
    KEY idx_school_dept_id (school_dept_id),
    KEY idx_teacher_id (teacher_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='班级扩展信息表';

-- 4. 教师信息表
CREATE TABLE IF NOT EXISTS xy_teacher (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    user_id bigint unsigned NOT NULL DEFAULT 0 COMMENT '关联系统用户ID(xy_admin_user.id)',
    school_dept_id bigint unsigned NOT NULL COMMENT '所属学校部门ID',
    teacher_no varchar(50) NOT NULL DEFAULT '' COMMENT '教师编号',
    full_name varchar(50) NOT NULL DEFAULT '' COMMENT '姓名',
    phone varchar(20) NOT NULL DEFAULT '' COMMENT '手机号',
    email varchar(100) NOT NULL DEFAULT '' COMMENT '邮箱',
    avatar_url varchar(500) NOT NULL DEFAULT '' COMMENT '头像地址',
    status tinyint NOT NULL DEFAULT 1 COMMENT '状态:0禁用,1启用',
    last_login_time int unsigned NOT NULL DEFAULT 0 COMMENT '最后登录时间',
    create_by bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人',
    create_time int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
    update_time int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_user_id (user_id),
    KEY idx_school_dept_id (school_dept_id),
    KEY idx_teacher_no (teacher_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='教师信息表';

-- 5. 幼儿信息表
CREATE TABLE IF NOT EXISTS xy_child (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    user_id bigint unsigned NOT NULL DEFAULT 0 COMMENT '关联系统用户ID(xy_admin_user.id)',
    class_dept_id bigint unsigned NOT NULL COMMENT '所属班级部门ID',
    school_dept_id bigint unsigned NOT NULL COMMENT '所属学校部门ID',
    child_no varchar(50) NOT NULL DEFAULT '' COMMENT '幼儿编号',
    full_name varchar(50) NOT NULL DEFAULT '' COMMENT '姓名',
    nickname varchar(50) NOT NULL DEFAULT '' COMMENT '昵称',
    gender tinyint NOT NULL DEFAULT 0 COMMENT '性别:0未知,1男,2女',
    birth_date date DEFAULT NULL COMMENT '出生日期',
    id_card varchar(18) NOT NULL DEFAULT '' COMMENT '身份证号',
    avatar_url varchar(500) NOT NULL DEFAULT '' COMMENT '头像地址',
    status tinyint NOT NULL DEFAULT 1 COMMENT '状态:0禁用,1启用',
    create_by bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人',
    create_time int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
    update_time int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_user_id (user_id),
    KEY idx_class_dept_id (class_dept_id),
    KEY idx_school_dept_id (school_dept_id),
    KEY idx_child_no (child_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='幼儿信息表';

-- 6. 家长信息表
CREATE TABLE IF NOT EXISTS xy_parent (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    user_id bigint unsigned NOT NULL DEFAULT 0 COMMENT '关联系统用户ID(xy_admin_user.id)',
    child_id bigint unsigned NOT NULL COMMENT '关联幼儿ID',
    full_name varchar(50) NOT NULL DEFAULT '' COMMENT '姓名',
    phone varchar(20) NOT NULL DEFAULT '' COMMENT '手机号',
    relationship varchar(20) NOT NULL DEFAULT '' COMMENT '与幼儿关系:father,mother,grandfather,grandmother,other',
    status tinyint NOT NULL DEFAULT 1 COMMENT '状态:0禁用,1启用',
    last_login_time int unsigned NOT NULL DEFAULT 0 COMMENT '最后登录时间',
    create_by bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人',
    create_time int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
    update_time int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_user_id (user_id),
    KEY idx_child_id (child_id),
    KEY idx_phone (phone)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='家长信息表';

-- 7. 学习单元表
CREATE TABLE IF NOT EXISTS xy_learning_unit (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    unit_name varchar(100) NOT NULL DEFAULT '' COMMENT '单元名称',
    unit_type varchar(20) NOT NULL DEFAULT 'normal' COMMENT '单元类型:normal普通,review复习,test测试',
    description varchar(500) NOT NULL DEFAULT '' COMMENT '单元描述',
    difficulty_level tinyint NOT NULL DEFAULT 1 COMMENT '难度等级:1简单,2中等,3困难',
    sequence_number int NOT NULL DEFAULT 0 COMMENT '排序序号',
    icon_url varchar(500) NOT NULL DEFAULT '' COMMENT '图标地址',
    banner_url varchar(500) NOT NULL DEFAULT '' COMMENT '横幅地址',
    status tinyint NOT NULL DEFAULT 1 COMMENT '状态:0禁用,1启用',
    create_by bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人',
    create_time int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
    update_time int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_sequence (sequence_number),
    KEY idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='学习单元表';

-- 8. 学习关卡表
CREATE TABLE IF NOT EXISTS xy_learning_level (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    unit_id bigint unsigned NOT NULL COMMENT '所属单元ID',
    level_name varchar(100) NOT NULL DEFAULT '' COMMENT '关卡名称',
    description varchar(500) NOT NULL DEFAULT '' COMMENT '关卡描述',
    sequence_number int NOT NULL DEFAULT 0 COMMENT '排序序号',
    min_score_to_pass int NOT NULL DEFAULT 60 COMMENT '通关最低分数',
    time_limit_seconds int NOT NULL DEFAULT 0 COMMENT '时间限制(秒),0为不限',
    unlock_condition varchar(255) NOT NULL DEFAULT '' COMMENT '解锁条件描述',
    status tinyint NOT NULL DEFAULT 1 COMMENT '状态:0禁用,1启用',
    create_by bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人',
    create_time int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
    update_time int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_unit_id (unit_id),
    KEY idx_sequence (sequence_number)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='学习关卡表';

-- 9. 学习课程表
CREATE TABLE IF NOT EXISTS xy_learning_lesson (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    level_id bigint unsigned NOT NULL COMMENT '所属关卡ID',
    content_type varchar(20) NOT NULL DEFAULT 'pinyin' COMMENT '内容类型:pinyin拼音,character汉字,word词语,sentence句子',
    content_value varchar(100) NOT NULL DEFAULT '' COMMENT '内容值',
    pinyin varchar(100) NOT NULL DEFAULT '' COMMENT '拼音',
    tone tinyint NOT NULL DEFAULT 0 COMMENT '声调:0轻声,1一声,2二声,3三声,4四声',
    audio_url varchar(500) NOT NULL DEFAULT '' COMMENT '音频地址',
    image_url varchar(500) NOT NULL DEFAULT '' COMMENT '图片地址',
    video_url varchar(500) NOT NULL DEFAULT '' COMMENT '视频地址',
    example_word varchar(100) NOT NULL DEFAULT '' COMMENT '示例词语',
    example_sentence varchar(255) NOT NULL DEFAULT '' COMMENT '示例句子',
    tips varchar(255) NOT NULL DEFAULT '' COMMENT '学习提示',
    status tinyint NOT NULL DEFAULT 1 COMMENT '状态:0禁用,1启用',
    create_by bigint unsigned NOT NULL DEFAULT 0 COMMENT '创建人',
    create_time int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
    update_time int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_level_id (level_id),
    KEY idx_content_type (content_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='学习课程表';

-- 10. 学习进度记录表
CREATE TABLE IF NOT EXISTS xy_learning_progress (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    child_id bigint unsigned NOT NULL COMMENT '幼儿ID',
    lesson_id bigint unsigned NOT NULL COMMENT '课程ID',
    level_id bigint unsigned NOT NULL COMMENT '关卡ID',
    unit_id bigint unsigned NOT NULL COMMENT '单元ID',
    score int NOT NULL DEFAULT 0 COMMENT '得分',
    duration_seconds int NOT NULL DEFAULT 0 COMMENT '学习时长(秒)',
    completed tinyint NOT NULL DEFAULT 0 COMMENT '是否完成:0未完成,1已完成',
    completed_time int unsigned NOT NULL DEFAULT 0 COMMENT '完成时间',
    create_time int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_child_id (child_id),
    KEY idx_lesson_id (lesson_id),
    KEY idx_level_id (level_id),
    KEY idx_completed (completed)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='学习进度记录表';

-- 11. 幼儿关卡状态表
CREATE TABLE IF NOT EXISTS xy_child_level_status (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    child_id bigint unsigned NOT NULL COMMENT '幼儿ID',
    level_id bigint unsigned NOT NULL COMMENT '关卡ID',
    status varchar(20) NOT NULL DEFAULT 'locked' COMMENT '状态:locked锁定,unlocked解锁,completed已完成,perfect完美通关',
    best_score int NOT NULL DEFAULT 0 COMMENT '最高得分',
    attempt_count int NOT NULL DEFAULT 0 COMMENT '尝试次数',
    first_completed_time int unsigned NOT NULL DEFAULT 0 COMMENT '首次完成时间',
    last_played_time int unsigned NOT NULL DEFAULT 0 COMMENT '最后游玩时间',
    update_time int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_child_level (child_id, level_id),
    KEY idx_child_id (child_id),
    KEY idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='幼儿关卡状态表';

-- 12. 每日学习汇总表
CREATE TABLE IF NOT EXISTS xy_daily_learning_summary (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    child_id bigint unsigned NOT NULL COMMENT '幼儿ID',
    class_dept_id bigint unsigned NOT NULL COMMENT '班级部门ID',
    school_dept_id bigint unsigned NOT NULL COMMENT '学校部门ID',
    summary_date date NOT NULL COMMENT '汇总日期',
    lesson_count int NOT NULL DEFAULT 0 COMMENT '课次数',
    total_minutes int NOT NULL DEFAULT 0 COMMENT '学习总分钟',
    avg_score decimal(5,2) NOT NULL DEFAULT 0.00 COMMENT '平均分',
    total_stars int NOT NULL DEFAULT 0 COMMENT '获得星星数',
    create_time int unsigned NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_child_date (child_id, summary_date),
    KEY idx_class_date (class_dept_id, summary_date),
    KEY idx_school_date (school_dept_id, summary_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='每日学习汇总表';

-- 13. 幼儿学习统计表
CREATE TABLE IF NOT EXISTS xy_child_learning_stats (
    id bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    child_id bigint unsigned NOT NULL COMMENT '幼儿ID',
    total_lessons int NOT NULL DEFAULT 0 COMMENT '总课次',
    total_stars int NOT NULL DEFAULT 0 COMMENT '总星星数',
    avg_score decimal(5,2) NOT NULL DEFAULT 0.00 COMMENT '平均分',
    total_minutes int NOT NULL DEFAULT 0 COMMENT '总学习分钟',
    consecutive_days int NOT NULL DEFAULT 0 COMMENT '连续学习天数',
    last_learning_date date DEFAULT NULL COMMENT '最后学习日期',
    update_time int unsigned NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_child_id (child_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='幼儿学习统计表';

-- ============================================================
-- 初始化层级数据：创建中央节点
-- ============================================================
INSERT INTO xy_admin_dept (parent_id, dept_type, name, sort, status, create_time, update_time)
VALUES (0, 1, '中央管理', 0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 创建默认学习单元数据
INSERT INTO xy_learning_unit (unit_name, unit_type, description, difficulty_level, sequence_number, status, create_time, update_time)
VALUES
('第一单元：声母入门', 'normal', '学习基础声母发音', 1, 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('第二单元：韵母学习', 'normal', '学习单韵母和复韵母', 1, 2, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('第三单元：整体认读', 'normal', '整体认读音节学习', 2, 3, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('第四单元：声调练习', 'normal', '四声声调辨别与练习', 2, 4, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('第五单元：拼读入门', 'normal', '声母与韵母拼读练习', 3, 5, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('复习单元一', 'review', '声母韵母综合复习', 2, 6, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('测试单元一', 'test', '拼音基础能力测试', 3, 7, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());
