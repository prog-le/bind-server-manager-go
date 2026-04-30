-- BIND Manager 数据库初始化
-- 数据库由 POSTGRES_DB 环境变量自动创建

-- 扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- 此处放置初始表结构，
-- 生产环境的表由 Go 后端 migrate 管理，
-- 此文件仅用于创建扩展和初始权限。
