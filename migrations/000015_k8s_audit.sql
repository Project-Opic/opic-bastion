-- +goose Up
-- K8s 治理域：操作审计 / Secret 访问审计 / 命名空间授权 / 资源快照。
-- 来源：k8smanager@1b6a1d82 backend/{k8s_audit,k8s_resource}/models.py。

CREATE TABLE IF NOT EXISTS biz_k8s_operation_audit (
    id               BIGSERIAL PRIMARY KEY,
    organization_id  BIGINT,
    cluster_id       BIGINT,
    action           VARCHAR(80) NOT NULL DEFAULT '',
    resource         VARCHAR(320) NOT NULL DEFAULT '',
    detail           JSONB NOT NULL DEFAULT '{}'::jsonb,
    operator         VARCHAR(160) NOT NULL DEFAULT '',
    status           VARCHAR(24) NOT NULL DEFAULT 'success',
    message          VARCHAR(500) NOT NULL DEFAULT '',
    created_at       TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_audit_cluster_idx ON biz_k8s_operation_audit (cluster_id, created_at DESC);

CREATE TABLE IF NOT EXISTS biz_k8s_secret_access_audit (
    id             BIGSERIAL PRIMARY KEY,
    organization_id BIGINT,
    cluster_id     BIGINT,
    namespace      VARCHAR(160) NOT NULL DEFAULT '',
    secret_name    VARCHAR(160) NOT NULL DEFAULT '',
    operator       VARCHAR(160) NOT NULL DEFAULT '',
    action         VARCHAR(40) NOT NULL DEFAULT 'reveal',
    created_at     TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_secret_audit_cluster_idx ON biz_k8s_secret_access_audit (cluster_id, created_at DESC);

CREATE TABLE IF NOT EXISTS biz_k8s_namespace_policy (
    id               BIGSERIAL PRIMARY KEY,
    organization_id  BIGINT,
    name             VARCHAR(160) NOT NULL DEFAULT '',
    cluster_id       BIGINT NOT NULL DEFAULT 0,
    namespace        VARCHAR(160) NOT NULL DEFAULT '',
    users            JSONB NOT NULL DEFAULT '[]'::jsonb,
    permissions      JSONB NOT NULL DEFAULT '[]'::jsonb,
    status           VARCHAR(24) NOT NULL DEFAULT 'active',
    remark           TEXT NOT NULL DEFAULT '',
    created_at       TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at       TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_ns_policy_cluster_idx ON biz_k8s_namespace_policy (cluster_id, namespace);

CREATE TABLE IF NOT EXISTS biz_k8s_resource_snapshot (
    id             BIGSERIAL PRIMARY KEY,
    organization_id BIGINT,
    cluster_id     BIGINT,
    snapshot_type  VARCHAR(40) NOT NULL DEFAULT 'statistics',
    payload        JSONB NOT NULL DEFAULT '{}'::jsonb,
    status         VARCHAR(24) NOT NULL DEFAULT 'completed',
    message        VARCHAR(500) NOT NULL DEFAULT '',
    created_at     TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_snapshot_cluster_idx ON biz_k8s_resource_snapshot (cluster_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS biz_k8s_resource_snapshot;
DROP TABLE IF EXISTS biz_k8s_namespace_policy;
DROP TABLE IF EXISTS biz_k8s_secret_access_audit;
DROP TABLE IF EXISTS biz_k8s_operation_audit;
