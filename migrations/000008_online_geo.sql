-- 在线会话 + 登录地理信息(gopherforge 在线用户 / 登录地域分布)
-- 1) sys_online_session:登录即落一笔,每次鉴权心跳刷新 last_active_at;在线 = 近 15 分钟活跃。
--    session_id 唯一:同一会话重复心跳走 ON CONFLICT 更新,不会膨胀。
-- 2) audit_logs 增补 ip / region / user_agent,登录日志据此呈现登录地域分布。
-- +goose Up

CREATE TABLE IF NOT EXISTS sys_online_session (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    username VARCHAR(50) NOT NULL,
    session_id VARCHAR(64) UNIQUE NOT NULL,
    ip VARCHAR(64),
    region VARCHAR(120),
    user_agent TEXT,
    login_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    last_active_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    expire_at BIGINT
);
CREATE INDEX IF NOT EXISTS idx_online_session_id ON sys_online_session(session_id);
CREATE INDEX IF NOT EXISTS idx_online_last_active ON sys_online_session(last_active_at);

ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS ip VARCHAR(64);
ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS region VARCHAR(120);
ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS user_agent TEXT;

-- +goose Down
ALTER TABLE audit_logs DROP COLUMN IF EXISTS user_agent;
ALTER TABLE audit_logs DROP COLUMN IF EXISTS region;
ALTER TABLE audit_logs DROP COLUMN IF EXISTS ip;
DROP TABLE IF EXISTS sys_online_session;
