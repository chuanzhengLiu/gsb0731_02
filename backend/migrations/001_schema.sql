-- SuccuCare 表结构（schema only，不含库创建 / USE / 种子数据）
-- MySQL 8 / utf8mb4
--
-- 库名不在本文件写死：由调用方决定（compose 的 MYSQL_DATABASE、scripts/db.sh 的 --database，
-- 或测试里连到独立测试库）。这样 DB_NAME 才是个真正生效的旋钮，而不是摆设。
-- 种子数据见 002_seed.sql（用 INSERT IGNORE，可重复执行不翻倍）。

-- 确保导入会话使用 utf8mb4，避免中文被按 latin1 双重编码成乱码
SET NAMES utf8mb4;

CREATE TABLE IF NOT EXISTS users (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    openid VARCHAR(64) NOT NULL UNIQUE,
    unionid VARCHAR(64) DEFAULT '',
    nickname VARCHAR(64) DEFAULT '',
    avatar VARCHAR(512) DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_openid (openid)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS species (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    category VARCHAR(32) DEFAULT '',
    family VARCHAR(32) DEFAULT '',
    water_days INT DEFAULT 14,
    fertilize_days INT DEFAULT 60,
    repot_days INT DEFAULT 365,
    sunlight VARCHAR(64) DEFAULT '',
    summer_tip VARCHAR(255) DEFAULT '',
    description TEXT,
    image VARCHAR(512) DEFAULT '',
    is_custom BOOLEAN DEFAULT FALSE,
    user_id BIGINT DEFAULT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    -- 仅对参考品种（is_custom=FALSE）按 name 去重：生成列在自定义品种时为 NULL，
    -- 而 MySQL 唯一约束允许多个 NULL，因此不影响用户添加同名的自定义品种。
    -- 配合 002_seed.sql 的 INSERT IGNORE，实现种子可重复执行而不翻倍。
    seed_name VARCHAR(64) GENERATED ALWAYS AS (IF(is_custom = FALSE, name, NULL)) STORED,
    INDEX idx_name (name),
    INDEX idx_family (family),
    INDEX idx_custom (is_custom, user_id),
    UNIQUE KEY uk_seed_name (seed_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS plants (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    species_id BIGINT DEFAULT NULL,
    name VARCHAR(64) NOT NULL,
    species_name VARCHAR(64) DEFAULT '',
    pot_size VARCHAR(32) DEFAULT '',
    acquired_at DATE DEFAULT NULL,
    status VARCHAR(32) DEFAULT 'healthy',
    location VARCHAR(64) DEFAULT '',
    note TEXT,
    avatar VARCHAR(512) DEFAULT '',
    last_watered DATETIME DEFAULT NULL,
    last_fertilized DATETIME DEFAULT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_user (user_id),
    INDEX idx_user_status (user_id, status),
    FOREIGN KEY (species_id) REFERENCES species(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS care_tasks (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    plant_id BIGINT NOT NULL,
    type VARCHAR(32) NOT NULL COMMENT 'water/fertilize/repot/summer',
    plan_time DATETIME NOT NULL,
    done_time DATETIME DEFAULT NULL,
    status VARCHAR(32) DEFAULT 'pending',
    note VARCHAR(255) DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_status (user_id, status),
    INDEX idx_user_time (user_id, plan_time),
    INDEX idx_pending_time (status, plan_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS growth_records (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    plant_id BIGINT NOT NULL,
    record_at DATETIME NOT NULL,
    images TEXT DEFAULT ('') COMMENT 'JSON array of image urls',
    height DECIMAL(6,2) DEFAULT 0,
    width DECIMAL(6,2) DEFAULT 0,
    note TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_plant (plant_id, record_at),
    INDEX idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS propagations (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    plant_id BIGINT DEFAULT NULL,
    method VARCHAR(32) DEFAULT 'leaf' COMMENT 'leaf/cutting',
    species_name VARCHAR(64) DEFAULT '',
    started_at DATE DEFAULT NULL,
    status VARCHAR(32) DEFAULT '进行中',
    images TEXT DEFAULT (''),
    note TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS diagnosis_rules (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    symptom VARCHAR(64) NOT NULL,
    keywords VARCHAR(255) DEFAULT '' COMMENT 'comma separated',
    cause VARCHAR(255) DEFAULT '',
    suggestion TEXT,
    severity VARCHAR(32) DEFAULT 'general',
    -- symptom 唯一，配合 002_seed.sql 的 INSERT IGNORE 实现种子幂等
    UNIQUE KEY uk_symptom (symptom)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS posts (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    plant_id BIGINT DEFAULT NULL,
    content TEXT,
    images TEXT DEFAULT (''),
    like_count INT DEFAULT 0,
    comment_count INT DEFAULT 0,
    is_public BOOLEAN DEFAULT TRUE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_public (is_public, created_at),
    INDEX idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS comments (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    post_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    parent_id BIGINT DEFAULT NULL,
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_post (post_id),
    INDEX idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS likes (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    post_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_post_user (post_id, user_id),
    INDEX idx_post (post_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS subscribe_messages (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    plant_id BIGINT NOT NULL,
    task_id BIGINT NOT NULL,
    template_id VARCHAR(128) DEFAULT '',
    sent_at DATETIME DEFAULT NULL,
    status VARCHAR(32) DEFAULT 'pending',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_status (status),
    INDEX idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
