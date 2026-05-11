-- 设置字符集
SET NAMES utf8mb4;
SET CHARACTER SET utf8mb4;

-- 创建数据库（如果不存在）
CREATE DATABASE IF NOT EXISTS geekedu DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE geekedu;

-- 用户表（用于鉴权）
CREATE TABLE IF NOT EXISTS `users` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '用户ID',
  `email` VARCHAR(100) NOT NULL COMMENT '邮箱(登录账号)',
  `username` VARCHAR(100) NOT NULL COMMENT '姓名',
  `password` VARCHAR(255) NOT NULL COMMENT '密码(加密存储)',
  `role` TINYINT NOT NULL DEFAULT 2 COMMENT '角色(1:管理员,2:普通用户)',
  `last_login_time` DATETIME DEFAULT NULL COMMENT '上次登录时间',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态(0:禁用,1:启用)',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_email` (`email`),
  UNIQUE KEY `idx_username` (`username`),
  KEY `idx_role` (`role`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 课程表
CREATE TABLE IF NOT EXISTS `courses` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '课程ID',
  `title` VARCHAR(255) NOT NULL COMMENT '课程标题',
  `payment_methods` SET('monthly','yearly','lifetime') NOT NULL COMMENT '支付方式',
  `price_monthly` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '课程月付价格',
  `price_yearly` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '课程年付价格',
  `price_lifetime` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '课程永久价格',
  `description` TEXT COMMENT '课程简介',
  `cover_image` VARCHAR(1000) DEFAULT NULL COMMENT '封面图URL',
  `cover_path` VARCHAR(255) DEFAULT NULL COMMENT '课程封面图在OSS的存储路径',
  `cover_expire_at` TIMESTAMP DEFAULT NULL COMMENT '课程封面图URL过期时间',
  `video_name` TEXT COMMENT '课程视频文件名',
  `video_uid` TEXT COMMENT '课程视频在OSS的唯一标识符',
  `video_suffix` TEXT COMMENT '课程视频文件后缀',
  `duration` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '课程时长(分钟)',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态(0:下架,1:上架)',
  `created_by` INT UNSIGNED NOT NULL COMMENT '创建者用户ID',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='课程表';

-- 分类表
CREATE TABLE IF NOT EXISTS `categories` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '分类ID',
  `name` VARCHAR(100) NOT NULL COMMENT '分类名称',
  `description` TEXT COMMENT '分类描述',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='分类表';

-- 课程-分类关系表
CREATE TABLE IF NOT EXISTS `course_category_relation` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '记录ID',
  `course_id` INT UNSIGNED NOT NULL COMMENT '课程ID',
  `category_id` INT UNSIGNED NOT NULL COMMENT '分类ID',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_course_category` (`course_id`, `category_id`),
  KEY `idx_category_id` (`category_id`),
  KEY `idx_course_id` (`course_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='课程-分类关系表';

-- 订单表
CREATE TABLE IF NOT EXISTS `orders` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '订单ID',
  `order_number` VARCHAR(50) NOT NULL COMMENT '订单编号',
  `user_id` INT UNSIGNED NOT NULL COMMENT '用户ID',
  `course_id` INT UNSIGNED NOT NULL COMMENT '课程ID', 
  `duration` INT NOT NULL COMMENT '购买时长(天数)',
  `amount` DECIMAL(10,2) NOT NULL COMMENT '订单金额',
  `status` TINYINT NOT NULL DEFAULT 0 COMMENT '订单状态(0:未支付,1:已支付,2:已取消)',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_order_number` (`order_number`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_course_id` (`course_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='订单表';

-- 用户已购课程有效期表
CREATE TABLE IF NOT EXISTS `expiry` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '记录ID',
  `user_id` INT UNSIGNED NOT NULL COMMENT '用户ID',
  `course_id` INT UNSIGNED NOT NULL COMMENT '课程ID',
  `valid_until` TIMESTAMP COMMENT '有效期至, 为空则永久有效',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态(0:禁用, 1:有效)',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_user_course` (`user_id`, `course_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户已购课程有效期表';

-- 题目表
CREATE TABLE IF NOT EXISTS `questions` (
  `id` INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '题目ID',
  `title` VARCHAR(255) NOT NULL COMMENT '题目标题',
  `content` TEXT COMMENT '题目内容',
  `option_a` VARCHAR(255) COMMENT '选项A',
  `option_b` VARCHAR(255) COMMENT '选项B',
  `option_c` VARCHAR(255) COMMENT '选项C',
  `option_d` VARCHAR(255) COMMENT '选项D',
  `answer` JSON COMMENT '答案(JSON数组)',
  `type` VARCHAR(50) NOT NULL COMMENT '题目类型(单选题/多选题/编程题)',
  `language` JSON COMMENT '适用语言(JSON数组)',
  `course_id` INT UNSIGNED NOT NULL COMMENT '所属课程ID',
  `created_by` INT UNSIGNED NOT NULL COMMENT '创建者用户ID',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  KEY `idx_course_id` (`course_id`),
  KEY `idx_created_by` (`created_by`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='题目表';

-- 向分类表插入初始数据 (暂时没有写创建分类的页面, 所以先手动插入 )
INSERT INTO `categories` (`name`, `description`) VALUES
('C语言', '关于C语言的课程'),
('Python', '关于Python的课程'),
('Go语言', '关于Go语言的课程'),
('React', '关于React的课程'),
('Docker', '关于Docker的课程'),
('计算机', '关于计算机的课程'),
('编程', '关于编程的课程');
