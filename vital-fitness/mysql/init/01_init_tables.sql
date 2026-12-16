-- 创建数据库
CREATE DATABASE IF NOT EXISTS vital_fitness CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE vital_fitness;

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,

    username VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(100),
    phone VARCHAR(20),
    password VARCHAR(255) NOT NULL,
    avatar VARCHAR(255),
    nickname VARCHAR(50),
    gender TINYINT DEFAULT 0 COMMENT '0:未知 1:男 2:女',
    birthday DATE,
    height DECIMAL(5,2) COMMENT '身高(cm)',
    weight DECIMAL(5,2) COMMENT '体重(kg)',
    target_weight DECIMAL(5,2) DEFAULT 0 COMMENT '目标体重(kg)',
    weekly_workout_goal INT DEFAULT 4 COMMENT '每周训练目标(场)',
    daily_water_goal INT DEFAULT 2000 COMMENT '每日饮水目标(ml)',
    workout_schedule TEXT COMMENT '每周训练排程(JSON)',

    INDEX idx_username (username),
    INDEX idx_email (email),
    INDEX idx_phone (phone),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 健身动作表
CREATE TABLE IF NOT EXISTS exercises (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,

    name VARCHAR(100) NOT NULL,
    category VARCHAR(50),
    description TEXT,
    equipment VARCHAR(40),
    primary_muscle VARCHAR(80),
    secondary_muscles VARCHAR(120),
    difficulty VARCHAR(20),
    tempo VARCHAR(24),
    breathing_cue VARCHAR(120),
    tutorial_steps TEXT,
    common_mistakes TEXT,
    video_url VARCHAR(255),
    image_url VARCHAR(255),
    user_id BIGINT UNSIGNED DEFAULT 0 COMMENT '0 表示系统预置动作，>0 为用户自定义动作',
    is_custom TINYINT(1) DEFAULT 0,

    INDEX idx_name (name),
    INDEX idx_category (category),
    INDEX idx_user_id (user_id),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 训练记录表
CREATE TABLE IF NOT EXISTS workouts (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,

    user_id BIGINT UNSIGNED NOT NULL,
    exercise_id BIGINT UNSIGNED NOT NULL,
    workout_date DATE NOT NULL,

    weight DECIMAL(10,2) DEFAULT 0,
    sets INT NOT NULL DEFAULT 1,
    reps INT NOT NULL DEFAULT 1,
    set_details TEXT COMMENT '每组明细(JSON格式)',
    rest_time INT COMMENT '休息时间(秒)',
    duration_seconds INT DEFAULT 0 COMMENT '本次训练总时长(秒)',
    session_id VARCHAR(64) DEFAULT '' COMMENT '同一次实时训练会话ID',
    session_title VARCHAR(100) DEFAULT '' COMMENT '训练会话名称',
    superset_group VARCHAR(16) DEFAULT '' COMMENT '超级组标识(A/B/C)',

    feeling TINYINT DEFAULT 3 COMMENT '训练感受(1-5分)',
    notes TEXT,
    image_url VARCHAR(255),

    INDEX idx_user_id (user_id),
    INDEX idx_exercise_id (exercise_id),
    INDEX idx_workout_date (workout_date),
    INDEX idx_session_id (session_id),
    INDEX idx_deleted_at (deleted_at),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (exercise_id) REFERENCES exercises(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 体重记录表
CREATE TABLE IF NOT EXISTS weight_records (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,

    user_id BIGINT UNSIGNED NOT NULL,
    record_date DATE NOT NULL,
    weight DECIMAL(5,2) NOT NULL COMMENT '体重(kg)',
    height DECIMAL(5,2) COMMENT '身高(cm)',
    bmi DECIMAL(5,2) COMMENT 'BMI值',
    body_fat DECIMAL(5,2) COMMENT '体脂率(%)',
    waist DECIMAL(5,2) COMMENT '腰围(cm)',
    chest DECIMAL(5,2) COMMENT '胸围(cm)',
    arm DECIMAL(5,2) COMMENT '臂围(cm)',
    hip DECIMAL(5,2) COMMENT '臀围(cm)',
    thigh DECIMAL(5,2) COMMENT '大腿围(cm)',
    note VARCHAR(255) COMMENT '备注',

    INDEX idx_user_id (user_id),
    INDEX idx_record_date (record_date),
    INDEX idx_bmi (bmi),
    INDEX idx_deleted_at (deleted_at),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 饮食记录表
CREATE TABLE IF NOT EXISTS diet_records (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,

    user_id BIGINT UNSIGNED NOT NULL,
    record_date DATE NOT NULL,
    meal_type VARCHAR(20) NOT NULL COMMENT 'breakfast,lunch,dinner,snack',
    food_items TEXT COMMENT '食物列表(JSON格式)',
    total_calories DECIMAL(10,2),
    protein DECIMAL(10,2) COMMENT '蛋白质(g)',
    carbs DECIMAL(10,2) COMMENT '碳水化合物(g)',
    fat DECIMAL(10,2) COMMENT '脂肪(g)',
    water_intake INT COMMENT '饮水量(ml)',
    notes TEXT,

    INDEX idx_user_id (user_id),
    INDEX idx_record_date (record_date),
    INDEX idx_meal_type (meal_type),
    INDEX idx_deleted_at (deleted_at),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 食物库表
CREATE TABLE IF NOT EXISTS foods (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,

    name VARCHAR(100) NOT NULL,
    category VARCHAR(50),
    calories DECIMAL(10,2),
    protein DECIMAL(10,2),
    carbs DECIMAL(10,2),
    fat DECIMAL(10,2),
    unit VARCHAR(20) DEFAULT '100g',
    is_custom BOOLEAN DEFAULT FALSE,
    user_id BIGINT UNSIGNED DEFAULT 0,

    INDEX idx_food_category (category),
    INDEX idx_food_user_id (user_id),
    INDEX idx_food_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 饮食规划表
CREATE TABLE IF NOT EXISTS diet_plans (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,

    client_id VARCHAR(64) NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    template_id VARCHAR(64) NULL,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(32) NOT NULL DEFAULT 'fixed',
    is_active BOOLEAN DEFAULT FALSE,
    started_at VARCHAR(64),
    macro_targets TEXT NOT NULL,
    cycle_config TEXT,
    taper_config TEXT,

    UNIQUE KEY idx_diet_plan_user_client (user_id, client_id),
    INDEX idx_diet_plan_user_id (user_id),
    INDEX idx_diet_plan_is_active (is_active),
    INDEX idx_diet_plan_deleted_at (deleted_at),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 每日饮水打卡表
CREATE TABLE IF NOT EXISTS water_records (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,

    user_id BIGINT UNSIGNED NOT NULL,
    record_date VARCHAR(10) NOT NULL COMMENT 'YYYY-MM-DD',
    amount_ml INT NOT NULL COMMENT '饮水量(ml)',

    INDEX idx_water_user_id (user_id),
    INDEX idx_water_record_date (record_date),
    INDEX idx_water_deleted_at (deleted_at),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 自定义训练模板表
CREATE TABLE IF NOT EXISTS workout_templates (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,

    user_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255) DEFAULT '',
    exercises_json TEXT NOT NULL COMMENT '模板动作列表(JSON)',
    use_count INT DEFAULT 0,

    INDEX idx_wt_user_id (user_id),
    INDEX idx_wt_deleted_at (deleted_at),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 云端饮食常用套餐表
CREATE TABLE IF NOT EXISTS meal_combos (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,

    user_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(100) NOT NULL,
    items_json TEXT NOT NULL COMMENT '套餐食物列表(JSON)',
    total_calories DECIMAL(10,2) DEFAULT 0,
    protein DECIMAL(10,2) DEFAULT 0,
    carbs DECIMAL(10,2) DEFAULT 0,
    fat DECIMAL(10,2) DEFAULT 0,

    INDEX idx_mc_user_id (user_id),
    INDEX idx_mc_deleted_at (deleted_at),

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 插入一些基础动作数据（后端启动时也会幂等补齐完整动作库和常见食物库）
INSERT INTO exercises (name, category, description) VALUES
('杠铃卧推', '胸部', '经典的胸部训练动作，主要锻炼胸大肌'),
('哑铃飞鸟', '胸部', '孤立训练胸部的动作，增加胸部宽度'),
('俯卧撑', '胸部', '自重训练动作，方便实用'),
('引体向上', '背部', '经典的背部训练动作，主要锻炼背阔肌'),
('杠铃划船', '背部', '复合型背部训练动作'),
('哑铃划船', '背部', '单侧背部训练，纠正左右不平衡'),
('杠铃深蹲', '腿部', '最全面的下肢训练动作'),
('腿举', '腿部', '器械训练动作，安全性较高'),
('腿弯举', '腿部', '专门训练腘绳肌的动作'),
('杠铃推举', '肩部', '经典的肩部训练动作'),
('哑铃侧平举', '肩部', '孤立训练三角肌中束'),
('哑铃弯举', '手臂', '经典的肱二头肌训练动作'),
('杠铃弯举', '手臂', '大重量肱二头肌训练'),
('平板支撑', '核心', '静态核心稳定性训练');