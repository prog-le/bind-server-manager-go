-- ====================================================
-- BIND Server Manager — 初始化数据库表结构
-- ====================================================

-- Zone 表
CREATE TABLE IF NOT EXISTS zones (
    id             SERIAL PRIMARY KEY,
    name           VARCHAR(255) NOT NULL UNIQUE,
    display_name   VARCHAR(255),
    zone_type      VARCHAR(20) NOT NULL DEFAULT 'master',
    status         VARCHAR(20) NOT NULL DEFAULT 'active',
    serial_number  BIGINT NOT NULL DEFAULT 2026043001,

    -- SOA 参数
    primary_ns     VARCHAR(255),
    admin_email    VARCHAR(255),
    refresh        INT NOT NULL DEFAULT 7200,
    retry          INT NOT NULL DEFAULT 3600,
    expire         INT NOT NULL DEFAULT 1209600,
    default_ttl    INT NOT NULL DEFAULT 3600,

    zone_file_path VARCHAR(512),
    created_by     INT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_zones_status ON zones(status);
CREATE INDEX idx_zones_name ON zones(name);

-- DNS 记录表
CREATE TABLE IF NOT EXISTS records (
    id             SERIAL PRIMARY KEY,
    zone_id        INT NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
    view_id        INT,

    name           VARCHAR(255) NOT NULL DEFAULT '@',
    type           VARCHAR(20) NOT NULL,
    value          TEXT NOT NULL,
    ttl            INT NOT NULL DEFAULT 0,
    priority       INT NOT NULL DEFAULT 0,

    disabled       BOOLEAN NOT NULL DEFAULT FALSE,
    comment        VARCHAR(512),
    sort_order     INT NOT NULL DEFAULT 0,

    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_records_zone_id ON records(zone_id);
CREATE INDEX idx_records_type ON records(type);
CREATE INDEX idx_records_zone_type ON records(zone_id, type);

-- DNS 视图表
CREATE TABLE IF NOT EXISTS views (
    id             SERIAL PRIMARY KEY,
    name           VARCHAR(100) NOT NULL UNIQUE,
    description    VARCHAR(255),
    match_clients  VARCHAR(512),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Zone 与 View 多对多关联
CREATE TABLE IF NOT EXISTS zone_views (
    zone_id        INT NOT NULL REFERENCES zones(id) ON DELETE CASCADE,
    view_id        INT NOT NULL REFERENCES views(id) ON DELETE CASCADE,
    PRIMARY KEY (zone_id, view_id)
);

-- DNS 服务器表
CREATE TABLE IF NOT EXISTS dns_servers (
    id              SERIAL PRIMARY KEY,
    hostname        VARCHAR(255) NOT NULL,
    ip_address      VARCHAR(45) NOT NULL,
    ssh_port        INT NOT NULL DEFAULT 22,
    role            VARCHAR(20) NOT NULL DEFAULT 'master',
    status          VARCHAR(20) NOT NULL DEFAULT 'offline',
    bind_version    VARCHAR(100),

    -- 认证信息
    ssh_user        VARCHAR(100) NOT NULL,
    ssh_password    VARCHAR(512) NOT NULL,
    ssh_key_path    VARCHAR(512),

    -- BIND 路径
    rndc_path       VARCHAR(512),
    zone_dir        VARCHAR(512),
    named_conf_path VARCHAR(512),

    -- 监控
    last_seen_at    TIMESTAMPTZ,
    last_error      VARCHAR(1024),

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dns_servers_role ON dns_servers(role);
CREATE INDEX idx_dns_servers_status ON dns_servers(status);

-- 操作审计日志表
CREATE TABLE IF NOT EXISTS audit_logs (
    id              SERIAL PRIMARY KEY,
    operator_id     INT,
    operator        VARCHAR(100),
    action          VARCHAR(50) NOT NULL,
    target_type     VARCHAR(50) NOT NULL,
    target_id       VARCHAR(100),
    target_name     VARCHAR(255),

    old_value       TEXT,
    new_value       TEXT,
    diff            TEXT,
    status          VARCHAR(20) NOT NULL DEFAULT 'success',
    remark          VARCHAR(1024),

    client_ip       VARCHAR(45),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_target ON audit_logs(target_type, target_id);
CREATE INDEX idx_audit_logs_created ON audit_logs(created_at DESC);
CREATE INDEX idx_audit_logs_operator ON audit_logs(operator);

-- 管理员用户表
CREATE TABLE IF NOT EXISTS users (
    id              SERIAL PRIMARY KEY,
    username        VARCHAR(100) NOT NULL UNIQUE,
    password_hash   VARCHAR(255) NOT NULL,
    email           VARCHAR(255),
    role            VARCHAR(20) NOT NULL DEFAULT 'admin',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_username ON users(username);

-- 插入默认管理员（密码: admin123）
INSERT INTO users (username, password_hash, email, role)
VALUES ('admin', '$2a$10$placeholder_hash_will_be_replaced_in_app', 'admin@example.com', 'admin')
ON CONFLICT (username) DO NOTHING;
