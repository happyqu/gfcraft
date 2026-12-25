-- 系统基线：仅表结构，无账号、菜单、日志或示例数据。
--
-- 约定：
--   * 全库统一 utf8mb4 / utf8mb4_unicode_ci，避免跨表 JOIN 出现排序规则冲突；
--   * 列级不重复声明字符集与排序规则，继承表级设置；
--   * 使用 MySQL 8 语法，不写整型显示宽度、datetime 精度与 USING BTREE。
--
-- 调度任务的已领取次数重置由程序负责（后台保存执行配置、schedule:reset 命令），
-- 不再使用数据库触发器。

CREATE TABLE `casbin_rule` (
  `id` int NOT NULL AUTO_INCREMENT,
  `ptype` varchar(100) NOT NULL DEFAULT '',
  `v0` varchar(100) NOT NULL DEFAULT '',
  `v1` varchar(100) NOT NULL DEFAULT '',
  `v2` varchar(100) NOT NULL DEFAULT '',
  `v3` varchar(100) NOT NULL DEFAULT '',
  `v4` varchar(100) NOT NULL DEFAULT '',
  `v5` varchar(100) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `idx_casbin_rule`(`ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = 'Casbin规则表' ROW_FORMAT = Dynamic;

CREATE TABLE `sys_login_ip_rule` (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `rule_type` varchar(16) NOT NULL DEFAULT 'allow' COMMENT '规则类型：allow/deny',
  `ip_rule` varchar(64) NOT NULL DEFAULT '' COMMENT 'IP 或 CIDR',
  `description` varchar(255) NOT NULL DEFAULT '' COMMENT '说明',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：1启用 0禁用',
  `created_at` datetime NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` datetime NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  `deleted_at` datetime NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  INDEX `idx_rule_type_status`(`rule_type`, `status`),
  INDEX `idx_deleted_at`(`deleted_at`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '后台登录IP限制规则' ROW_FORMAT = Dynamic;

CREATE TABLE `sys_menu` (
  `id` int NOT NULL AUTO_INCREMENT,
  `parent_id` int NULL DEFAULT 0 COMMENT '父级菜单 ID',
  `name` varchar(50) NOT NULL COMMENT '菜单名称',
  `path` varchar(100) NULL DEFAULT NULL COMMENT '路由路径',
  `component` varchar(100) NULL DEFAULT NULL COMMENT '组件路径',
  `perms` varchar(100) NULL DEFAULT NULL COMMENT '权限资源前缀',
  `actions` varchar(255) NULL DEFAULT NULL COMMENT '支持的操作，逗号分隔',
  `icon` varchar(50) NULL DEFAULT NULL COMMENT '图标',
  `type` tinyint NULL DEFAULT 1,
  `order_num` int NULL DEFAULT 0 COMMENT '排序',
  `status` tinyint NULL DEFAULT 1 COMMENT '状态：1 启用，0 禁用',
  `created_at` datetime NULL DEFAULT CURRENT_TIMESTAMP(0),
  `updated_at` datetime NULL DEFAULT NULL,
  `deleted_at` datetime NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  INDEX `idx_sys_menu_deleted_at`(`deleted_at`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '菜单表' ROW_FORMAT = Dynamic;

CREATE TABLE `sys_menu_sync` (
  `config_key` varchar(191) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `module_key` varchar(100) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  `menu_id` int NOT NULL,
  PRIMARY KEY (`config_key`),
  UNIQUE INDEX `uk_sys_menu_sync_menu`(`menu_id`),
  INDEX `idx_sys_menu_sync_module`(`module_key`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci ROW_FORMAT = Dynamic;

CREATE TABLE `sys_operation_log` (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `user_id` int NOT NULL DEFAULT 0 COMMENT '操作用户ID',
  `username` varchar(64) NOT NULL DEFAULT '' COMMENT '操作用户名',
  `module` varchar(64) NOT NULL DEFAULT '' COMMENT '操作模块',
  `action` varchar(32) NOT NULL DEFAULT '' COMMENT '操作类型：create/update/delete/export/login/logout/other',
  `resource_type` varchar(64) NOT NULL DEFAULT '' COMMENT '资源类型：user/role/menu/lottery_activity/etc',
  `resource_id` varchar(64) NOT NULL DEFAULT '' COMMENT '资源ID',
  `description` varchar(512) NOT NULL DEFAULT '' COMMENT '操作描述',
  `request_data` json NULL COMMENT '请求数据',
  `response_data` json NULL COMMENT '响应数据',
  `ip_address` varchar(64) NOT NULL DEFAULT '' COMMENT 'IP地址',
  `user_agent` varchar(512) NOT NULL DEFAULT '' COMMENT '用户代理',
  `status` tinyint NOT NULL DEFAULT 1 COMMENT '状态：1-成功，0-失败',
  `error_msg` varchar(1024) NOT NULL DEFAULT '' COMMENT '错误信息',
  `duration` int NOT NULL DEFAULT 0 COMMENT '执行时长（毫秒）',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  PRIMARY KEY (`id`),
  INDEX `idx_user_id`(`user_id`),
  INDEX `idx_module`(`module`),
  INDEX `idx_action`(`action`),
  INDEX `idx_resource_type`(`resource_type`),
  INDEX `idx_status`(`status`),
  INDEX `idx_created_at`(`created_at`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '操作日志表' ROW_FORMAT = Dynamic;

CREATE TABLE `sys_permission` (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `code` varchar(255) NULL DEFAULT NULL,
  `created_at` datetime NULL DEFAULT NULL,
  `updated_at` datetime NULL DEFAULT NULL,
  `deleted_at` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci ROW_FORMAT = Dynamic;

CREATE TABLE `sys_role` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL COMMENT '角色名称',
  `code` varchar(50) NOT NULL COMMENT '角色编码',
  `description` varchar(255) NULL DEFAULT NULL COMMENT '角色说明',
  `status` tinyint NULL DEFAULT 1 COMMENT '状态：1 启用，0 禁用',
  `created_at` datetime NULL DEFAULT CURRENT_TIMESTAMP(0),
  `updated_at` datetime NULL DEFAULT NULL,
  `deleted_at` datetime NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_code`(`code`),
  INDEX `idx_sys_role_deleted_at`(`deleted_at`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '角色表' ROW_FORMAT = Dynamic;

CREATE TABLE `sys_role_menu` (
  `id` int NOT NULL AUTO_INCREMENT,
  `role_id` int NOT NULL COMMENT '角色 ID',
  `menu_id` int NOT NULL COMMENT '菜单 ID',
  `created_at` datetime NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` datetime NULL DEFAULT NULL COMMENT '更新时间',
  `deleted_at` datetime NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  INDEX `idx_sys_role_menu_deleted_at`(`deleted_at`),
  INDEX `uniq_role_menu`(`role_id`, `menu_id`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '角色菜单关联' ROW_FORMAT = Dynamic;

CREATE TABLE `sys_schedule_log` (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `task_code` varchar(120) NOT NULL,
  `task_name` varchar(120) NOT NULL DEFAULT '',
  `status` varchar(30) NOT NULL DEFAULT '',
  `trigger_type` varchar(30) NOT NULL DEFAULT 'schedule',
  `started_at` datetime NULL DEFAULT NULL,
  `finished_at` datetime NULL DEFAULT NULL,
  `duration_ms` int NOT NULL DEFAULT 0,
  `message` varchar(500) NOT NULL DEFAULT '',
  `error` text NULL,
  `created_at` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  INDEX `idx_sys_schedule_log_task_code`(`task_code`),
  INDEX `idx_sys_schedule_log_created_at`(`created_at`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci ROW_FORMAT = Dynamic;

CREATE TABLE `sys_schedule_task` (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT,
  `code` varchar(120) NOT NULL,
  `name` varchar(120) NOT NULL DEFAULT '',
  `group_name` varchar(80) NOT NULL DEFAULT '',
  `cron` varchar(120) NOT NULL DEFAULT '',
  `enabled` tinyint NOT NULL DEFAULT 1,
  `mode` varchar(20) NOT NULL DEFAULT 'normal',
  `times` int NOT NULL DEFAULT 0,
  `limited_run_generation` bigint UNSIGNED NOT NULL DEFAULT 1,
  `limited_run_count` int UNSIGNED NOT NULL DEFAULT 0,
  `no_overlap` tinyint NOT NULL DEFAULT 0,
  `single_node` tinyint NOT NULL DEFAULT 0,
  `max_runtime_seconds` int NOT NULL DEFAULT 300,
  `run_window_start` varchar(10) NOT NULL DEFAULT '',
  `run_window_end` varchar(10) NOT NULL DEFAULT '',
  `envs` varchar(255) NOT NULL DEFAULT '',
  `status` varchar(30) NOT NULL DEFAULT 'idle',
  `last_run_at` datetime NULL DEFAULT NULL,
  `next_run_at` datetime NULL DEFAULT NULL,
  `last_status` varchar(30) NOT NULL DEFAULT '',
  `last_message` varchar(500) NOT NULL DEFAULT '',
  `remark` varchar(500) NOT NULL DEFAULT '',
  `created_at` datetime NULL DEFAULT NULL,
  `updated_at` datetime NULL DEFAULT NULL,
  `deleted_at` datetime NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uk_sys_schedule_task_code`(`code`),
  INDEX `idx_sys_schedule_task_group`(`group_name`),
  INDEX `idx_sys_schedule_task_enabled`(`enabled`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci ROW_FORMAT = Dynamic;

CREATE TABLE `sys_user` (
  `id` int NOT NULL AUTO_INCREMENT,
  `username` varchar(50) NOT NULL COMMENT '用户名',
  `password` varchar(100) NOT NULL COMMENT '密码',
  `nickname` varchar(50) NULL DEFAULT NULL COMMENT '昵称',
  `avatar` varchar(255) NULL DEFAULT NULL COMMENT '头像地址',
  `email` varchar(100) NULL DEFAULT NULL COMMENT '邮箱',
  `phone` varchar(20) NULL DEFAULT NULL COMMENT '手机号',
  `status` tinyint NULL DEFAULT 1 COMMENT '状态：1 启用，0 禁用',
  `created_at` datetime NULL DEFAULT CURRENT_TIMESTAMP(0),
  `updated_at` datetime NULL DEFAULT CURRENT_TIMESTAMP(0) ON UPDATE CURRENT_TIMESTAMP(0),
  `deleted_at` datetime NULL DEFAULT NULL COMMENT '删除时间',
  `login_failures` int unsigned NOT NULL DEFAULT 0 COMMENT '连续登录密码错误次数',
  `password_changed_at` datetime NULL DEFAULT NULL COMMENT '用户最后修改密码时间，NULL 表示初始密码',
  `is_frozen` tinyint unsigned NOT NULL DEFAULT 0 COMMENT '登录冻结：0 正常，1 冻结',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_username`(`username`),
  INDEX `idx_sys_user_deleted_at`(`deleted_at`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '后台用户表' ROW_FORMAT = Dynamic;

CREATE TABLE `sys_user_role` (
  `id` int NOT NULL AUTO_INCREMENT,
  `user_id` int NOT NULL COMMENT '用户 ID',
  `role_id` int NOT NULL COMMENT '角色 ID',
  `created_at` datetime NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '创建时间',
  `updated_at` datetime NULL DEFAULT CURRENT_TIMESTAMP(0) COMMENT '更新时间',
  `deleted_at` datetime NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE INDEX `uniq_user_role`(`user_id`, `role_id`),
  INDEX `idx_sys_user_role_deleted_at`(`deleted_at`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '用户角色关联' ROW_FORMAT = Dynamic;

CREATE TABLE sys_schedule_request (
 id bigint unsigned NOT NULL AUTO_INCREMENT,
 task_code varchar(120) NOT NULL,
 status varchar(30) NOT NULL DEFAULT 'pending',
 message varchar(500) NOT NULL DEFAULT '',
 created_at datetime NOT NULL,
 started_at datetime NULL,
 finished_at datetime NULL,
 heartbeat_at datetime NULL,
 updated_at datetime NULL DEFAULT NULL COMMENT '更新时间',
 deleted_at datetime NULL DEFAULT NULL COMMENT '删除时间',
 PRIMARY KEY (id),
 KEY idx_schedule_request_status (status, id),
 KEY idx_schedule_request_heartbeat (status, heartbeat_at),
 KEY idx_schedule_request_active (task_code, status, id),
 KEY idx_schedule_request_expire (status, created_at),
 KEY idx_schedule_request_finished (finished_at)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE=utf8mb4_unicode_ci;
