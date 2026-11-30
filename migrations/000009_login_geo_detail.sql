-- +goose Up
-- 登录地域结构化:此前只有 region 单串(如「中国 浙江 杭州」),无法直接落图。
-- 拆出国家/省/市 + 经纬度,供「登录地域分布」地图聚合使用;旧行为保留 region 列。
ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS country VARCHAR(64);
ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS province VARCHAR(64);
ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS city VARCHAR(64);
ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS lng DOUBLE PRECISION;
ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS lat DOUBLE PRECISION;

-- 地域聚合按 action + 时间窗口过滤,建部分索引避免全表扫。
CREATE INDEX IF NOT EXISTS idx_audit_logs_login_geo
    ON audit_logs (created_at) WHERE action IN ('LOGIN', 'LOGIN_FAIL');

-- +goose Down
DROP INDEX IF EXISTS idx_audit_logs_login_geo;
ALTER TABLE audit_logs DROP COLUMN IF EXISTS country;
ALTER TABLE audit_logs DROP COLUMN IF EXISTS province;
ALTER TABLE audit_logs DROP COLUMN IF EXISTS city;
ALTER TABLE audit_logs DROP COLUMN IF EXISTS lng;
ALTER TABLE audit_logs DROP COLUMN IF EXISTS lat;
