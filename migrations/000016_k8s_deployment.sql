-- +goose Up
-- K8s 部署任务域：任务快照、节点快照、事件流、执行日志。
-- 来源：k8smanager@1b6a1d82 backend/k8s_deployment/models.py。
-- 时间列沿用底座 TEXT；状态与任务类型的取值逐字沿用上游枚举。

CREATE TABLE IF NOT EXISTS biz_k8s_deployment (
    id                BIGSERIAL PRIMARY KEY,
    organization_id   BIGINT,
    cluster_id        BIGINT,
    name              VARCHAR(160) NOT NULL DEFAULT '',
    slug              VARCHAR(40) NOT NULL UNIQUE,
    task_type         VARCHAR(32) NOT NULL DEFAULT 'deploy_aio',
    status            VARCHAR(32) NOT NULL DEFAULT 'draft',
    execution_mode    VARCHAR(16) NOT NULL DEFAULT 'simulated',
    spec              JSONB NOT NULL DEFAULT '{}'::jsonb,
    request_snapshot  JSONB NOT NULL DEFAULT '{}'::jsonb,
    message           VARCHAR(500) NOT NULL DEFAULT '',
    operator          VARCHAR(160) NOT NULL DEFAULT 'admin',
    created_at        TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at        TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    started_at        TEXT,
    finished_at       TEXT
);
CREATE INDEX IF NOT EXISTS biz_k8s_deploy_status_idx ON biz_k8s_deployment (status, id DESC);
CREATE INDEX IF NOT EXISTS biz_k8s_deploy_cluster_idx ON biz_k8s_deployment (cluster_id, id DESC);

CREATE TABLE IF NOT EXISTS biz_k8s_deployment_node (
    id             BIGSERIAL PRIMARY KEY,
    deployment_id  BIGINT NOT NULL REFERENCES biz_k8s_deployment(id) ON DELETE CASCADE,
    machine_id     BIGINT,
    name           VARCHAR(160) NOT NULL DEFAULT '',
    ip_address     VARCHAR(64) NOT NULL DEFAULT '',
    ssh_port       INTEGER NOT NULL DEFAULT 22,
    ssh_user       VARCHAR(80) NOT NULL DEFAULT 'root',
    roles          JSONB NOT NULL DEFAULT '[]'::jsonb,
    node_name      VARCHAR(160) NOT NULL DEFAULT '',
    status         VARCHAR(32) NOT NULL DEFAULT 'pending',
    message        VARCHAR(500) NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS biz_k8s_deploy_node_idx ON biz_k8s_deployment_node (deployment_id, id);

CREATE TABLE IF NOT EXISTS biz_k8s_deployment_event (
    id             BIGSERIAL PRIMARY KEY,
    deployment_id  BIGINT NOT NULL REFERENCES biz_k8s_deployment(id) ON DELETE CASCADE,
    level          VARCHAR(16) NOT NULL DEFAULT 'info',
    event          VARCHAR(80) NOT NULL DEFAULT '',
    message        VARCHAR(500) NOT NULL DEFAULT '',
    detail         JSONB NOT NULL DEFAULT '{}'::jsonb,
    event_at       TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    created_at     TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_deploy_event_idx ON biz_k8s_deployment_event (deployment_id, id);

CREATE TABLE IF NOT EXISTS biz_k8s_deployment_log (
    id             BIGSERIAL PRIMARY KEY,
    deployment_id  BIGINT NOT NULL REFERENCES biz_k8s_deployment(id) ON DELETE CASCADE,
    level          VARCHAR(16) NOT NULL DEFAULT 'info',
    message        TEXT NOT NULL DEFAULT '',
    created_at     TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_deploy_log_idx ON biz_k8s_deployment_log (deployment_id, id);

-- +goose Down
DROP TABLE IF EXISTS biz_k8s_deployment_log;
DROP TABLE IF EXISTS biz_k8s_deployment_event;
DROP TABLE IF EXISTS biz_k8s_deployment_node;
DROP TABLE IF EXISTS biz_k8s_deployment;
