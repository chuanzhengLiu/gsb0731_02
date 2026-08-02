-- SuccuCare 初始化脚本
-- MySQL 8 / utf8mb4
--
-- 本脚本不含 CREATE DATABASE / USE：目标库由执行方选择，保证库名可配置（.env 的 MYSQL_DATABASE）：
--   - compose 首次启动：entrypoint 按 MYSQL_DATABASE 选库执行（--database="$MYSQL_DATABASE"）
--   - scripts/db-reset.sh：重建 MYSQL_DATABASE 库后带库名重放
--   - 手动导入：先自行建库，再 mysql ... <库名> < 本文件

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
    INDEX idx_name (name),
    INDEX idx_family (family),
    INDEX idx_custom (is_custom, user_id)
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
    INDEX idx_symptom (symptom)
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

-- 初始品种数据（示例 10 条，可扩展至 200+）
INSERT INTO species (name, category, family, water_days, fertilize_days, repot_days, sunlight, summer_tip, description) VALUES
('吉娃娃', 'Echeveria', '景天科拟石莲属', 14, 45, 365, '充足散射光，夏季遮阴', '高温休眠，减少浇水，加强通风', '小型拟石莲，叶尖红晕，株型紧凑。'),
('玉露', 'Haworthia', '百合科十二卷属', 10, 60, 365, '明亮散射光，忌暴晒', '半阴养护，避免暴晒导致窗面浑浊', '叶片透明如玉，喜湿润环境。'),
('生石花', 'Lithops', '番杏科生石花属', 20, 90, 730, '充足光照', '严格控水，蜕皮期断水', '俗称屁股花，耐旱极强。'),
('熊童子', 'Cotyledon', '景天科银波锦属', 12, 60, 365, '充足光照', '高温高湿易掉叶，加强通风', '叶片像小熊掌，毛绒可爱。'),
('桃蛋', 'Graptopetalum', '景天科风车草属', 14, 45, 365, '全日照', '夏季遮阴通风，控水', '圆润粉嫩，光照足颜色更粉。'),
('法师', 'Aeonium', '景天科莲花掌属', 10, 60, 365, '充足光照', '夏季休眠明显，几乎断水', '莲座状，颜色随季节变化。'),
('仙人球', 'Cactus', '仙人掌科', 21, 90, 730, '充足直射光', '耐旱耐热，雨季注意排水', '球形肉质茎，刺座明显。'),
('静夜', 'Echeveria', '景天科拟石莲属', 14, 45, 365, '充足光照', '夏季控水遮阴', '小型石莲，红边明显。'),
('子持莲华', 'Orostachys', '景天科瓦松属', 12, 60, 365, '充足光照', '夏季半休眠，控水', '侧芽繁多，易爆盆。'),
('黑王子', 'Echeveria', '景天科拟石莲属', 14, 45, 365, '全日照', '夏季遮阴，避免积水', '叶色紫黑，光照足更黑亮。');

-- 状态诊断规则示例
INSERT INTO diagnosis_rules (symptom, keywords, cause, suggestion, severity) VALUES
('叶片化水', '化水,透明,软烂', '浇水过多、通风差、低温冻伤', '立即停止浇水，摘掉化水叶片，换干土通风处养护，必要时砍头。', '严重'),
('徒长', '徒长,拔高,细长', '光照不足、浇水过多', '增加光照，减少浇水，可考虑砍头繁殖。', '一般'),
('黑腐', '黑腐,发黑,腐烂', '真菌感染、高温高湿、伤口进水', '砍头去腐，伤口晾干后扦插，土壤消毒。', '严重'),
('叶片发皱', '发皱,干瘪,皱缩', '缺水、根系问题', '检查土壤湿度，适量补水；若土壤湿润仍皱，检查根系。', '一般'),
('叶片掉落', '掉叶,脱落', '浇水过多、环境突变', '减少浇水，保持环境稳定，避免暴晒。', '一般'),
('烟煤病', '煤烟,黑斑,黑霉', '蚧壳虫分泌物诱发真菌', '擦拭病斑，喷施多菌灵，同时治理蚧壳虫。', '中等'),
('蚧壳虫', '蚧壳虫,白色,虫子', '通风差、环境闷热', '用棉签蘸酒精擦拭，或喷施护花神等药剂。', '中等');
