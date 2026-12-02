-- +goose Up
-- k8smanager B 层 k8s_machine：机器台账、SSH 会话留痕、主机水位缓存。
-- 来源：k8smanager@1b6a1d82 backend/k8s_machine/models.py:7-300
-- 时间列沿用底座 TEXT（to_char），UTC 存储、展示层本地化（E001）。

CREATE TABLE IF NOT EXISTS biz_k8s_machine (
    id                   BIGSERIAL PRIMARY KEY,
    organization_id      BIGINT,
    name                 VARCHAR(160) NOT NULL,
    ip_address           VARCHAR(64)  NOT NULL,
    ssh_port             INTEGER      NOT NULL DEFAULT 22,
    ssh_user             VARCHAR(120) NOT NULL DEFAULT 'root',
    roles                JSONB        NOT NULL DEFAULT '[]'::jsonb,
    cluster_name         VARCHAR(160) NOT NULL DEFAULT '',
    status               VARCHAR(32)  NOT NULL DEFAULT 'unknown',
    last_test_message    VARCHAR(240) NOT NULL DEFAULT '',
    last_tested_at       TEXT,
    remark               TEXT         NOT NULL DEFAULT '',
    encrypted_password   TEXT         NOT NULL DEFAULT '',
    password_rotated_at  TEXT,
    created_at           TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at           TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

-- IP 全局唯一（对齐上游 ip_address unique=True）：同一台机器不允许在两个组织下各登记一份。
CREATE UNIQUE INDEX IF NOT EXISTS biz_k8s_machine_ip_uniq ON biz_k8s_machine (ip_address);
CREATE INDEX IF NOT EXISTS biz_k8s_machine_org_status_idx ON biz_k8s_machine (organization_id, status);
CREATE INDEX IF NOT EXISTS biz_k8s_machine_cluster_idx ON biz_k8s_machine (cluster_name);

-- 一次 SSH 会话一行。主机名/IP/登录用户是快照：机器删除或改名后记录仍要说得清「当时登的是哪台」，
-- 故 machine_id 用 SET NULL 而快照独立存。
CREATE TABLE IF NOT EXISTS biz_k8s_machine_ssh_session (
    id              BIGSERIAL PRIMARY KEY,
    organization_id BIGINT,
    machine_id      BIGINT REFERENCES biz_k8s_machine(id) ON DELETE SET NULL,
    machine_name    VARCHAR(160) NOT NULL DEFAULT '',
    ip_address      VARCHAR(64)  NOT NULL DEFAULT '',
    ssh_user        VARCHAR(120) NOT NULL DEFAULT '',
    actor           VARCHAR(120) NOT NULL DEFAULT '',
    client_ip       VARCHAR(64)  NOT NULL DEFAULT '',
    status          VARCHAR(16)  NOT NULL DEFAULT 'active',
    ended_at        TEXT,
    command_count   INTEGER      NOT NULL DEFAULT 0,
    output_preview  TEXT         NOT NULL DEFAULT '',
    failure_reason  VARCHAR(240) NOT NULL DEFAULT '',
    created_at      TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at      TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_ssh_session_org_status_idx ON biz_k8s_machine_ssh_session (organization_id, status);
CREATE INDEX IF NOT EXISTS biz_k8s_ssh_session_machine_idx ON biz_k8s_machine_ssh_session (machine_id, created_at DESC);

-- 水位缓存：一机一行，采一次覆盖一次，不保留历史（界面问的是「现在怎么样」）。
-- 三个使用率允许 NULL：0 与「没采到」是两件事，存 0 会让「连不上」看起来像「很闲」。
-- 采集失败也照样写一行（status='failed'），否则关机的机器每次刷新都要等一次连接超时。
CREATE TABLE IF NOT EXISTS biz_k8s_machine_metric (
    id              BIGSERIAL PRIMARY KEY,
    machine_id      BIGINT NOT NULL UNIQUE REFERENCES biz_k8s_machine(id) ON DELETE CASCADE,
    status          VARCHAR(16) NOT NULL DEFAULT 'ok',
    error           VARCHAR(240) NOT NULL DEFAULT '',
    hostname        VARCHAR(160) NOT NULL DEFAULT '',
    cpu_percent     DOUBLE PRECISION,
    memory_percent  DOUBLE PRECISION,
    disk_percent    DOUBLE PRECISION,
    sampled_at      TEXT,
    created_at      TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at      TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_machine_metric_sampled_idx ON biz_k8s_machine_metric (sampled_at DESC);

-- +goose Down
DROP TABLE IF EXISTS biz_k8s_machine_metric;
DROP TABLE IF EXISTS biz_k8s_machine_ssh_session;
DROP TABLE IF EXISTS biz_k8s_machine;
