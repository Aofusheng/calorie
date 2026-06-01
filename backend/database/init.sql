-- ============================================================
-- 卡路里向导 - MySQL 5.7 数据库初始化脚本
-- ============================================================

-- 创建数据库（需手动执行）
-- CREATE DATABASE IF NOT EXISTS nutrition_analysis DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;
-- USE nutrition_analysis;

-- ===================== 用户中心模块 =====================

-- 1. 用户表
CREATE TABLE IF NOT EXISTS `users` (
    `id`            CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `username`      VARCHAR(50) NOT NULL,
    `password_hash` VARCHAR(255) NOT NULL,
    `email`         VARCHAR(100) DEFAULT NULL,
    `phone`         VARCHAR(20) DEFAULT NULL,
    `role`          VARCHAR(20) NOT NULL DEFAULT 'user' COMMENT 'user|nutritionist|admin',
    `is_active`     TINYINT(1) DEFAULT 1,
    `created_at`    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`    TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_username` (`username`),
    UNIQUE KEY `uk_email` (`email`),
    KEY `idx_phone` (`phone`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 2. 健康档案表
CREATE TABLE IF NOT EXISTS `health_profiles` (
    `id`               CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `user_id`          CHAR(36) NOT NULL,
    `nickname`         VARCHAR(50) DEFAULT NULL,
    `gender`           VARCHAR(10) DEFAULT NULL COMMENT 'male|female|other',
    `birth_date`       DATE DEFAULT NULL,
    `height_cm`        DECIMAL(5,1) DEFAULT NULL,
    `weight_kg`        DECIMAL(5,1) DEFAULT NULL,
    `waist_cm`         DECIMAL(5,1) DEFAULT NULL,
    `hip_cm`           DECIMAL(5,1) DEFAULT NULL,
    `body_fat_percent` DECIMAL(4,1) DEFAULT NULL,
    `bmr`              INT(11) DEFAULT NULL COMMENT '基础代谢率(kcal)',
    `bmi`              DECIMAL(4,1) DEFAULT NULL COMMENT '身体质量指数',
    `created_at`       TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`       TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_user_id` (`user_id`),
    CONSTRAINT `fk_profile_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='健康档案表';

-- 3. 目标设定表
CREATE TABLE IF NOT EXISTS `diet_goals` (
    `id`             CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `user_id`        CHAR(36) NOT NULL,
    `goal_type`      VARCHAR(20) NOT NULL COMMENT 'lose_weight|gain_muscle|maintain',
    `activity_level` VARCHAR(20) DEFAULT 'moderate' COMMENT 'sedentary|light|moderate|active|very_active',
    `weekly_loss_kg` DECIMAL(4,2) DEFAULT NULL COMMENT '每周目标减重(kg)',
    `daily_calories` INT(11) DEFAULT NULL COMMENT '每日推荐热量(kcal)',
    `protein_g`      DECIMAL(6,1) DEFAULT NULL COMMENT '每日蛋白质(g)',
    `fat_g`          DECIMAL(6,1) DEFAULT NULL COMMENT '每日脂肪(g)',
    `carbs_g`        DECIMAL(6,1) DEFAULT NULL COMMENT '每日碳水量(g)',
    `protein_ratio`  DECIMAL(4,1) DEFAULT NULL COMMENT '蛋白质供能比(%)',
    `fat_ratio`      DECIMAL(4,1) DEFAULT NULL COMMENT '脂肪供能比(%)',
    `carbs_ratio`    DECIMAL(4,1) DEFAULT NULL COMMENT '碳水供能比(%)',
    `created_at`     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`     TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_user_id` (`user_id`),
    CONSTRAINT `fk_goal_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='目标设定表';

-- 4. 慢病与过敏标签表
CREATE TABLE IF NOT EXISTS `health_tags` (
    `id`        CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `user_id`   CHAR(36) NOT NULL,
    `tag_type`  VARCHAR(20) NOT NULL COMMENT 'chronic_disease|allergy|dietary_preference',
    `tag_name`  VARCHAR(50) NOT NULL,
    `tag_value` VARCHAR(100) DEFAULT NULL,
    `severity`  VARCHAR(20) DEFAULT NULL COMMENT 'mild|moderate|severe',
    `notes`     TEXT DEFAULT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_user_tag` (`user_id`, `tag_type`, `tag_name`),
    CONSTRAINT `fk_tag_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='慢病与过敏标签表';

-- ===================== 饮食记录模块 =====================

-- 5. 食物分类表
CREATE TABLE IF NOT EXISTS `food_categories` (
    `id`         INT(11) PRIMARY KEY AUTO_INCREMENT,
    `name`       VARCHAR(50) NOT NULL,
    `parent_id`  INT(11) DEFAULT NULL,
    `icon`       VARCHAR(100) DEFAULT NULL,
    `sort_order` INT(11) DEFAULT 0,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    KEY `idx_parent` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='食物分类表';

-- 6. 基础食物库表
CREATE TABLE IF NOT EXISTS `food_items` (
    `id`              CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `category_id`     INT(11) DEFAULT NULL,
    `name`            VARCHAR(100) NOT NULL,
    `barcode`         VARCHAR(50) DEFAULT NULL COMMENT '条形码',
    `brand`           VARCHAR(100) DEFAULT NULL,
    `serving_unit`    VARCHAR(20) NOT NULL DEFAULT 'g' COMMENT '标准单位',
    `serving_size`    DECIMAL(8,1) DEFAULT 100 COMMENT '标准份量',
    `calories_kcal`   DECIMAL(8,1) DEFAULT NULL,
    `protein_g`       DECIMAL(8,1) DEFAULT NULL,
    `fat_g`           DECIMAL(8,1) DEFAULT NULL,
    `carbs_g`         DECIMAL(8,1) DEFAULT NULL,
    `fiber_g`         DECIMAL(8,1) DEFAULT NULL,
    `sugar_g`         DECIMAL(8,1) DEFAULT NULL,
    `sodium_mg`       DECIMAL(8,1) DEFAULT NULL,
    `cholesterol_mg`  DECIMAL(8,1) DEFAULT NULL,
    `saturated_fat_g` DECIMAL(8,1) DEFAULT NULL,
    `trans_fat_g`     DECIMAL(8,1) DEFAULT NULL,
    `vitamin_a_mcg`   DECIMAL(8,1) DEFAULT NULL,
    `vitamin_c_mg`    DECIMAL(8,1) DEFAULT NULL,
    `vitamin_d_mcg`   DECIMAL(8,1) DEFAULT NULL,
    `calcium_mg`      DECIMAL(8,1) DEFAULT NULL,
    `iron_mg`         DECIMAL(8,1) DEFAULT NULL,
    `potassium_mg`    DECIMAL(8,1) DEFAULT NULL,
    `purine_mg`       DECIMAL(8,1) DEFAULT NULL,
    `glycemic_index`  INT(11) DEFAULT NULL COMMENT '升糖指数',
    `is_verified`     TINYINT(1) DEFAULT 0 COMMENT '是否审核通过',
    `image_url`       VARCHAR(255) DEFAULT NULL,
    `created_at`      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`      TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_barcode` (`barcode`),
    KEY `idx_category` (`category_id`),
    KEY `idx_name` (`name`),
    CONSTRAINT `fk_food_category` FOREIGN KEY (`category_id`) REFERENCES `food_categories` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='基础食物库 - 系统核心数据资产';

-- 7. 推荐食材表（仅包含适合推荐的常见食材）
CREATE TABLE IF NOT EXISTS `common_meal_foods` (
    `id`              CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `food_item_id`    CHAR(36) NOT NULL COMMENT '对应 food_items.id',
    `category_id`     INT(11) DEFAULT NULL,
    `name`            VARCHAR(100) NOT NULL,
    `serving_unit`    VARCHAR(20) NOT NULL DEFAULT 'g',
    `serving_size`    DECIMAL(8,1) DEFAULT 100,
    `calories_kcal`   DECIMAL(8,1) DEFAULT NULL,
    `protein_g`       DECIMAL(8,1) DEFAULT NULL,
    `fat_g`           DECIMAL(8,1) DEFAULT NULL,
    `carbs_g`         DECIMAL(8,1) DEFAULT NULL,
    `fiber_g`         DECIMAL(8,1) DEFAULT NULL,
    `sodium_mg`       DECIMAL(8,1) DEFAULT NULL,
    `is_active`       TINYINT(1) DEFAULT 1 COMMENT '是否启用',
    `created_at`      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    KEY `idx_food_item` (`food_item_id`),
    KEY `idx_category` (`category_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='推荐食材表 - 从基础食物库筛选的常见食材';

-- 8. 饮食记录主表
CREATE TABLE IF NOT EXISTS `diet_records` (
    `id`           CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `user_id`      CHAR(36) NOT NULL,
    `record_date`  DATE NOT NULL,
    `meal_type`    VARCHAR(20) NOT NULL COMMENT 'breakfast|lunch|dinner|snack',
    `record_time`  TIME DEFAULT NULL,
    `input_method` VARCHAR(20) DEFAULT NULL COMMENT 'image|voice|barcode|manual|ai_suggest',
    `source_image` VARCHAR(255) DEFAULT NULL COMMENT '图片来源',
    `voice_text`   TEXT DEFAULT NULL COMMENT '语音原文',
    `notes`        TEXT DEFAULT NULL,
    `created_at`   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`   TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY `idx_user_date` (`user_id`, `record_date`),
    CONSTRAINT `fk_record_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='饮食记录主表';

-- 8. 饮食记录明细表
CREATE TABLE IF NOT EXISTS `diet_record_items` (
    `id`             CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `record_id`      CHAR(36) NOT NULL,
    `food_item_id`   CHAR(36) NOT NULL,
    `food_name`      VARCHAR(100) NOT NULL,
    `quantity`       DECIMAL(8,1) NOT NULL DEFAULT 1,
    `unit`           VARCHAR(20) NOT NULL DEFAULT '份',
    `serving_weight` DECIMAL(8,1) DEFAULT NULL COMMENT '实际食用重量(g)',
    `calories_kcal`  DECIMAL(8,1) DEFAULT NULL,
    `protein_g`      DECIMAL(8,1) DEFAULT NULL,
    `fat_g`          DECIMAL(8,1) DEFAULT NULL,
    `carbs_g`        DECIMAL(8,1) DEFAULT NULL,
    `fiber_g`        DECIMAL(8,1) DEFAULT NULL,
    `sugar_g`        DECIMAL(8,1) DEFAULT NULL,
    `sodium_mg`      DECIMAL(8,1) DEFAULT NULL,
    `confidence`     DECIMAL(3,2) DEFAULT NULL COMMENT 'AI置信度',
    `is_corrected`   TINYINT(1) DEFAULT 0,
    `created_at`     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    KEY `idx_record` (`record_id`),
    CONSTRAINT `fk_item_record` FOREIGN KEY (`record_id`) REFERENCES `diet_records` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='饮食记录明细表';

-- ===================== 营养分析模块 =====================

-- 9. 每日营养汇总表
CREATE TABLE IF NOT EXISTS `daily_nutrition_summary` (
    `id`            CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `user_id`       CHAR(36) NOT NULL,
    `record_date`   DATE NOT NULL,
    `total_calories`  DECIMAL(8,1) DEFAULT 0,
    `total_protein`   DECIMAL(8,1) DEFAULT 0,
    `total_fat`       DECIMAL(8,1) DEFAULT 0,
    `total_carbs`     DECIMAL(8,1) DEFAULT 0,
    `total_fiber`     DECIMAL(8,1) DEFAULT 0,
    `total_sugar`     DECIMAL(8,1) DEFAULT 0,
    `total_sodium`    DECIMAL(8,1) DEFAULT 0,
    `total_calcium`   DECIMAL(8,1) DEFAULT 0,
    `total_iron`      DECIMAL(8,1) DEFAULT 0,
    `total_vitamin_a` DECIMAL(8,1) DEFAULT 0,
    `total_vitamin_c` DECIMAL(8,1) DEFAULT 0,
    `total_purine`    DECIMAL(8,1) DEFAULT 0,
    `diet_score`      INT(11) DEFAULT NULL COMMENT '饮食评分0-100',
    `score_comment`   TEXT DEFAULT NULL,
    `created_at`      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`      TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_user_date` (`user_id`, `record_date`),
    CONSTRAINT `fk_summary_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='每日营养汇总表';

-- 10. 三餐供能分析表
CREATE TABLE IF NOT EXISTS `meal_energy_analysis` (
    `id`               CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `user_id`          CHAR(36) NOT NULL,
    `record_date`      DATE NOT NULL,
    `meal_type`        VARCHAR(20) NOT NULL,
    `calories_kcal`    DECIMAL(8,1) DEFAULT 0,
    `energy_ratio`     DECIMAL(4,1) DEFAULT NULL COMMENT '占全日比例(%)',
    `recommended_ratio` DECIMAL(4,1) DEFAULT NULL COMMENT '推荐比例(%)',
    `protein_g`        DECIMAL(8,1) DEFAULT 0,
    `fat_g`            DECIMAL(8,1) DEFAULT 0,
    `carbs_g`          DECIMAL(8,1) DEFAULT 0,
    `created_at`       TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_user_date_meal` (`user_id`, `record_date`, `meal_type`),
    CONSTRAINT `fk_meal_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='三餐供能分析表';

-- ===================== 智能推荐模块 =====================

-- 11. 推荐食谱表
CREATE TABLE IF NOT EXISTS `recipes` (
    `id`             CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `name`           VARCHAR(100) NOT NULL,
    `description`    TEXT DEFAULT NULL,
    `meal_type`      VARCHAR(20) DEFAULT NULL COMMENT 'breakfast|lunch|dinner|snack',
    `calories_kcal`  DECIMAL(8,1) DEFAULT NULL,
    `protein_g`      DECIMAL(8,1) DEFAULT NULL,
    `fat_g`          DECIMAL(8,1) DEFAULT NULL,
    `carbs_g`        DECIMAL(8,1) DEFAULT NULL,
    `prep_time_min`  INT(11) DEFAULT NULL,
    `difficulty`     VARCHAR(10) DEFAULT NULL COMMENT 'easy|medium|hard',
    `image_url`      VARCHAR(255) DEFAULT NULL,
    `tags`           JSON DEFAULT NULL,
    `is_official`    TINYINT(1) DEFAULT 0,
    `created_at`     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`     TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='食谱表';

-- 12. 食谱食材关联表
CREATE TABLE IF NOT EXISTS `recipe_ingredients` (
    `id`           CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `recipe_id`    CHAR(36) NOT NULL,
    `food_item_id` CHAR(36) NOT NULL,
    `quantity`     DECIMAL(8,1) NOT NULL,
    `unit`         VARCHAR(20) NOT NULL,
    `created_at`   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT `fk_ingredient_recipe` FOREIGN KEY (`recipe_id`) REFERENCES `recipes` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='食谱食材关联表';

-- 13. 用户个性化推荐记录表
CREATE TABLE IF NOT EXISTS `user_recommendations` (
    `id`             CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `user_id`        CHAR(36) NOT NULL,
    `recommend_type` VARCHAR(20) NOT NULL COMMENT 'daily_meal|weekly_plan|food_swap|shopping_list',
    `recommend_date` DATE NOT NULL,
    `content`        JSON NOT NULL COMMENT '推荐内容(JSON)',
    `is_accepted`    TINYINT(1) DEFAULT NULL COMMENT '是否采纳',
    `created_at`     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    KEY `idx_user_recommend` (`user_id`, `recommend_date`),
    CONSTRAINT `fk_recommend_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户推荐记录表';

-- 14. 采购清单表
CREATE TABLE IF NOT EXISTS `shopping_lists` (
    `id`           CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `user_id`      CHAR(36) NOT NULL,
    `name`         VARCHAR(100) DEFAULT '采购清单',
    `source_type`  VARCHAR(20) DEFAULT NULL COMMENT 'recipe|manual',
    `source_id`    CHAR(36) DEFAULT NULL,
    `is_completed` TINYINT(1) DEFAULT 0,
    `created_at`   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`   TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT `fk_list_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='采购清单表';

-- 15. 采购清单明细表
CREATE TABLE IF NOT EXISTS `shopping_list_items` (
    `id`           CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `list_id`      CHAR(36) NOT NULL,
    `food_item_id` CHAR(36) DEFAULT NULL,
    `food_name`    VARCHAR(100) NOT NULL,
    `quantity`     DECIMAL(8,1) NOT NULL,
    `unit`         VARCHAR(20) NOT NULL,
    `is_purchased` TINYINT(1) DEFAULT 0,
    `sort_order`   INT(11) DEFAULT 0,
    `created_at`   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT `fk_item_list` FOREIGN KEY (`list_id`) REFERENCES `shopping_lists` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='采购清单明细表';

-- ===================== 健康预警模块 =====================

-- 16. 风险阈值配置表
CREATE TABLE IF NOT EXISTS `risk_thresholds` (
    `id`             CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `nutrient_name`  VARCHAR(50) NOT NULL,
    `unit`           VARCHAR(20) NOT NULL,
    `per_meal_max`   DECIMAL(8,1) DEFAULT NULL COMMENT '单餐上限',
    `per_day_max`    DECIMAL(8,1) DEFAULT NULL COMMENT '每日上限',
    `severity`       VARCHAR(20) DEFAULT NULL COMMENT 'warning|danger',
    `warning_message` TEXT DEFAULT NULL COMMENT '预警消息模板',
    `suggestion`     TEXT DEFAULT NULL COMMENT '改善建议',
    `is_active`      TINYINT(1) DEFAULT 1,
    `created_at`     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`     TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_nutrient` (`nutrient_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='风险阈值配置表';

-- 17. 预警记录表
CREATE TABLE IF NOT EXISTS `alert_records` (
    `id`              CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `user_id`         CHAR(36) NOT NULL,
    `alert_type`      VARCHAR(50) NOT NULL COMMENT '预警类型',
    `severity`        VARCHAR(20) DEFAULT NULL COMMENT 'warning|danger',
    `nutrient_name`   VARCHAR(50) NOT NULL,
    `current_value`   DECIMAL(8,1) NOT NULL,
    `threshold_value` DECIMAL(8,1) NOT NULL,
    `meal_type`       VARCHAR(20) DEFAULT NULL,
    `record_date`     DATE NOT NULL,
    `message`         TEXT NOT NULL,
    `suggestion`      TEXT DEFAULT NULL,
    `is_read`         TINYINT(1) DEFAULT 0,
    `created_at`      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    KEY `idx_alert_user` (`user_id`, `record_date`),
    CONSTRAINT `fk_alert_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='预警记录表';

-- ===================== 知识图谱模块 =====================

-- 18. 知识图谱节点表
CREATE TABLE IF NOT EXISTS `knowledge_nodes` (
    `id`          CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `node_type`   VARCHAR(30) NOT NULL COMMENT 'food|nutrient|disease|population|health_goal',
    `name`        VARCHAR(100) NOT NULL,
    `description` TEXT DEFAULT NULL,
    `icon`        VARCHAR(100) DEFAULT NULL,
    `metadata`    JSON DEFAULT NULL COMMENT '额外属性',
    `created_at`  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`  TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_node` (`node_type`, `name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='知识图谱节点表';

-- 19. 知识图谱关系表
CREATE TABLE IF NOT EXISTS `knowledge_relations` (
    `id`              CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `source_node_id`  CHAR(36) NOT NULL,
    `target_node_id`  CHAR(36) NOT NULL,
    `relation_type`   VARCHAR(50) NOT NULL COMMENT 'rich_in|contraindicated|recommended|risk_factor|suitable_for|may_cause',
    `weight`          DECIMAL(3,2) DEFAULT 1.0 COMMENT '关系强度',
    `description`     TEXT DEFAULT NULL,
    `created_at`      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_relation` (`source_node_id`, `target_node_id`, `relation_type`),
    CONSTRAINT `fk_relation_source` FOREIGN KEY (`source_node_id`) REFERENCES `knowledge_nodes` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_relation_target` FOREIGN KEY (`target_node_id`) REFERENCES `knowledge_nodes` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='知识图谱关系表';

-- ===================== 内容管理模块 =====================

-- 20. 文章/内容表
CREATE TABLE IF NOT EXISTS `articles` (
    `id`           CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `title`        VARCHAR(200) NOT NULL,
    `summary`      VARCHAR(500) DEFAULT NULL,
    `content`      TEXT NOT NULL,
    `content_type` VARCHAR(20) NOT NULL COMMENT 'article|video|infographic',
    `cover_image`  VARCHAR(255) DEFAULT NULL,
    `video_url`    VARCHAR(255) DEFAULT NULL,
    `tags`         JSON DEFAULT NULL,
    `author_id`    CHAR(36) DEFAULT NULL,
    `status`       VARCHAR(20) DEFAULT 'draft' COMMENT 'draft|published|archived',
    `view_count`   INT(11) DEFAULT 0,
    `published_at` TIMESTAMP NULL DEFAULT NULL,
    `created_at`   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`   TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY `idx_article_status` (`status`, `published_at`),
    CONSTRAINT `fk_article_author` FOREIGN KEY (`author_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='文章内容表';

-- ===================== AI 模型管理模块 =====================

-- 21. 标注任务表
CREATE TABLE IF NOT EXISTS `annotation_tasks` (
    `id`             CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `task_type`      VARCHAR(30) NOT NULL COMMENT 'image_recognition|food_segmentation|nlp_parsing',
    `source_data`    TEXT NOT NULL COMMENT '原始数据',
    `ai_result`      JSON DEFAULT NULL COMMENT 'AI预测结果',
    `corrected_result` JSON DEFAULT NULL COMMENT '人工纠正确认',
    `status`         VARCHAR(20) DEFAULT 'pending' COMMENT 'pending|annotated|confirmed|rejected',
    `annotator_id`   CHAR(36) DEFAULT NULL,
    `confidence`     DECIMAL(3,2) DEFAULT NULL,
    `created_at`     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    `updated_at`     TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY `idx_task_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='标注任务表';

-- 22. 模型评估记录表
CREATE TABLE IF NOT EXISTS `model_evaluations` (
    `id`                           CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `model_name`                   VARCHAR(100) NOT NULL,
    `model_version`                VARCHAR(50) NOT NULL,
    `task_type`                    VARCHAR(30) NOT NULL,
    `accuracy`                     DECIMAL(5,2) DEFAULT NULL,
    `precision_val`                DECIMAL(5,2) DEFAULT NULL,
    `recall_val`                   DECIMAL(5,2) DEFAULT NULL,
    `f1_score`                     DECIMAL(5,2) DEFAULT NULL,
    `sample_count`                 INT(11) DEFAULT NULL,
    `recommendation_adoption_rate` DECIMAL(5,2) DEFAULT NULL,
    `evaluated_at`                 TIMESTAMP NULL DEFAULT NULL,
    `notes`                        TEXT DEFAULT NULL,
    `created_at`                   TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='模型评估记录表';

-- 23. 用户行为日志表
CREATE TABLE IF NOT EXISTS `user_activity_logs` (
    `id`           CHAR(36) PRIMARY KEY COMMENT 'UUID',
    `user_id`      CHAR(36) DEFAULT NULL,
    `action_type`  VARCHAR(50) NOT NULL,
    `action_detail` JSON DEFAULT NULL,
    `ip_address`   VARCHAR(45) DEFAULT NULL,
    `user_agent`   TEXT DEFAULT NULL,
    `created_at`   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    KEY `idx_activity_time` (`created_at`),
    KEY `idx_activity_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户行为日志表';

-- ===================== 初始种子数据 =====================

-- 管理员账号（密码: admin123）
INSERT INTO `users` (`id`, `username`, `password_hash`, `role`, `is_active`) VALUES
('00000000-0000-0000-0000-000000000001', 'admin', '$2b$10$WvXJo/vqOiNjg5LEgigK9ORqim6jm93P3aQCgc7EiA6myogybUk.G', 'admin', 1);

-- 风险阈值
INSERT INTO `risk_thresholds` (`id`, `nutrient_name`, `unit`, `per_meal_max`, `per_day_max`, `severity`, `warning_message`, `suggestion`) VALUES
(UUID(), 'sodium', 'mg', 2000, 6000, 'danger', '当前餐次钠含量已偏高，建议减少盐、酱油等高钠调味品用量', '建议用醋、柠檬汁、香料替代部分盐调味'),
(UUID(), 'sugar', 'g', 25, 50, 'warning', '当前糖摄入偏高，建议减少含糖饮料和甜点摄入', '可选择无糖饮品，水果代替甜点'),
(UUID(), 'saturated_fat', 'g', 20, 30, 'warning', '饱和脂肪摄入偏高，建议选择瘦肉和植物油', '将部分动物脂肪替换为橄榄油、鱼油等不饱和脂肪'),
(UUID(), 'purine', 'mg', 150, 400, 'danger', '嘌呤摄入过高，高尿酸风险增加', '建议避免动物内脏、浓汤等高嘌呤食物，多饮水'),
(UUID(), 'cholesterol', 'mg', 300, 600, 'warning', '胆固醇摄入偏高，建议控制动物内脏和蛋黄摄入', '每日蛋黄不超过1个，优先选择植物蛋白'),
(UUID(), 'fat', 'g', 30, 65, 'warning', '当前餐次脂肪摄入偏高', '建议选择瘦肉、去皮禽肉，减少油炸食品'),
(UUID(), 'carbs', 'g', 100, 300, 'warning', '当前餐次碳水摄入偏高', '建议减少精制碳水，增加粗粮比例');

-- 食物分类
INSERT INTO `food_categories` (`id`, `name`, `parent_id`, `sort_order`) VALUES
(1, '主食', NULL, 1),
(2, '肉类', NULL, 2),
(3, '蔬菜', NULL, 3),
(4, '水果', NULL, 4),
(5, '乳制品', NULL, 5),
(6, '豆制品', NULL, 6),
(7, '蛋类', NULL, 7),
(8, '海鲜', NULL, 8),
(9, '油脂', NULL, 9),
(10, '饮料', NULL, 10),
(11, '零食', NULL, 11),
(12, '调味品', NULL, 12);

INSERT INTO `food_categories` (`id`, `name`, `parent_id`, `sort_order`) VALUES
(101, '米饭', 1, 1),
(102, '面食', 1, 2),
(103, '杂粮', 1, 3),
(201, '猪肉', 2, 1),
(202, '牛肉', 2, 2),
(203, '羊肉', 2, 3),
(204, '禽肉', 2, 4);

-- 示例食物数据
INSERT INTO `food_items` (`id`, `category_id`, `name`, `serving_unit`, `serving_size`, `calories_kcal`, `protein_g`, `fat_g`, `carbs_g`, `fiber_g`, `sodium_mg`) VALUES
(UUID(), 101, '白米饭(熟)', 'g', 100, 116, 2.6, 0.3, 25.9, 0.3, 1),
(UUID(), 101, '小米粥', 'g', 100, 46, 1.4, 0.7, 8.4, 0.1, 2),
(UUID(), 102, '馒头(标准)', 'g', 100, 221, 7.0, 1.1, 45.7, 1.3, 1),
(UUID(), 102, '全麦面包', 'g', 100, 246, 8.5, 3.4, 41.3, 5.8, 400),
(UUID(), 103, '燕麦片', 'g', 100, 367, 13.5, 6.7, 66.3, 10.6, 2),
(UUID(), 201, '猪瘦肉', 'g', 100, 143, 20.3, 6.2, 1.5, 0, 56),
(UUID(), 202, '牛腱子肉', 'g', 100, 106, 20.2, 2.3, 0.2, 0, 64),
(UUID(), 204, '鸡胸肉(去皮)', 'g', 100, 133, 31.0, 1.2, 0, 0, 67),
(UUID(), 7, '鸡蛋(煮)', 'g', 50, 72, 6.6, 5.0, 0.3, 0, 71),
(UUID(), 3, '西兰花', 'g', 100, 34, 2.8, 0.4, 6.6, 2.6, 33),
(UUID(), 3, '菠菜(熟)', 'g', 100, 23, 2.9, 0.2, 3.8, 2.4, 79),
(UUID(), 3, '番茄', 'g', 100, 18, 0.9, 0.2, 3.9, 1.2, 5),
(UUID(), 4, '苹果', 'g', 100, 52, 0.3, 0.2, 13.8, 2.4, 1),
(UUID(), 4, '香蕉', 'g', 100, 89, 1.1, 0.3, 22.8, 2.6, 1),
(UUID(), 5, '纯牛奶', 'ml', 100, 66, 3.2, 3.6, 4.8, 0, 50),
(UUID(), 5, '希腊酸奶', 'g', 100, 97, 9.0, 5.0, 3.6, 0, 36),
(UUID(), 6, '北豆腐', 'g', 100, 81, 8.1, 3.7, 4.2, 0.4, 7),
(UUID(), 8, '三文鱼(熟)', 'g', 100, 182, 23.4, 9.3, 0, 0, 59),
(UUID(), 8, '虾仁(熟)', 'g', 100, 99, 23.3, 0.6, 0.2, 0, 148),
(UUID(), 9, '橄榄油', 'ml', 10, 88, 0, 10.0, 0, 0, 0);
