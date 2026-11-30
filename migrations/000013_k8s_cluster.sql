-- +goose Up
-- k8smanager B 层 k8s_cluster：集群档案、加密凭据、配置版本、健康检测历史。
-- 来源：k8smanager@1b6a1d82 backend/k8s_cluster/models.py:7-171
-- 时间列沿用底座 TEXT（to_char），UTC 存储、展示层本地化（E 系列差异 E001）。

CREATE TABLE IF NOT EXISTS biz_k8s_cluster (
    id                    BIGSERIAL PRIMARY KEY,
    organization_id       BIGINT,
    name                  VARCHAR(160) NOT NULL,
    slug                  VARCHAR(40) NOT NULL DEFAULT '',
    origin                VARCHAR(16) NOT NULL DEFAULT 'imported',
    cluster_name          VARCHAR(160) NOT NULL DEFAULT '',
    context_name          VARCHAR(200) NOT NULL DEFAULT '',
    user_name             VARCHAR(160) NOT NULL DEFAULT '',
    api_server            VARCHAR(320) NOT NULL DEFAULT '',
    public_api_server     VARCHAR(320) NOT NULL DEFAULT '',
    internal_api_server   VARCHAR(320) NOT NULL DEFAULT '',
    api_server_vip        VARCHAR(45) NOT NULL DEFAULT '',
    lb_mode               VARCHAR(16) NOT NULL DEFAULT 'none',
    auth_type             VARCHAR(32) NOT NULL DEFAULT 'kubeconfig',
    kube_version          VARCHAR(80) NOT NULL DEFAULT '',
    runtime_version       VARCHAR(120) NOT NULL DEFAULT '',
    network_plugin        VARCHAR(80) NOT NULL DEFAULT '',
    node_count            INTEGER NOT NULL DEFAULT 0,
    status                VARCHAR(32) NOT NULL DEFAULT 'configured',
    last_test_status      VARCHAR(32) NOT NULL DEFAULT '',
    last_test_message     VARCHAR(240) NOT NULL DEFAULT '',
    last_tested_at        TEXT,
    last_synced_at        TEXT,
    remark                TEXT NOT NULL DEFAULT '',
    created_at            TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at            TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_cluster_org_status_idx ON biz_k8s_cluster (organization_id, status);
CREATE INDEX IF NOT EXISTS biz_k8s_cluster_api_idx ON biz_k8s_cluster (api_server);
CREATE INDEX IF NOT EXISTS biz_k8s_cluster_slug_idx ON biz_k8s_cluster (slug);

-- Fernet 密文：kubeconfig / 客户端证书 / 私钥 / CA / Token 分别加密（C001：不是 SM4）。
CREATE TABLE IF NOT EXISTS biz_k8s_cluster_credential (
    id                               BIGSERIAL PRIMARY KEY,
    cluster_id                       BIGINT NOT NULL UNIQUE REFERENCES biz_k8s_cluster(id) ON DELETE CASCADE,
    encrypted_kubeconfig             TEXT NOT NULL DEFAULT '',
    encrypted_client_certificate     TEXT NOT NULL DEFAULT '',
    encrypted_client_key             TEXT NOT NULL DEFAULT '',
    encrypted_certificate_authority  TEXT NOT NULL DEFAULT '',
    encrypted_token                  TEXT NOT NULL DEFAULT '',
    source_path                      VARCHAR(260) NOT NULL DEFAULT '',
    fingerprint                      VARCHAR(64) NOT NULL DEFAULT '',
    rotated_at                       TEXT,
    created_at                       TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at                       TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_cluster_credential_fp_idx ON biz_k8s_cluster_credential (fingerprint);

CREATE TABLE IF NOT EXISTS biz_k8s_cluster_config_revision (
    id                  BIGSERIAL PRIMARY KEY,
    organization_id     BIGINT,
    cluster_id          BIGINT NOT NULL REFERENCES biz_k8s_cluster(id) ON DELETE CASCADE,
    revision            INTEGER NOT NULL,
    source_deployment_id BIGINT,
    snapshot            JSONB NOT NULL DEFAULT '{}'::jsonb,
    config_hash         VARCHAR(64) NOT NULL DEFAULT '',
    note                VARCHAR(240) NOT NULL DEFAULT '',
    created_at          TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at          TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    CONSTRAINT uniq_k8s_cluster_revision UNIQUE (cluster_id, revision)
);
CREATE INDEX IF NOT EXISTS biz_k8s_cfg_rev_cluster_idx ON biz_k8s_cluster_config_revision (cluster_id, revision DESC);

CREATE TABLE IF NOT EXISTS biz_k8s_cluster_health_check (
    id              BIGSERIAL PRIMARY KEY,
    organization_id BIGINT,
    cluster_id      BIGINT NOT NULL REFERENCES biz_k8s_cluster(id) ON DELETE CASCADE,
    status          VARCHAR(32) NOT NULL,
    latency_ms      INTEGER NOT NULL DEFAULT 0,
    message         VARCHAR(240) NOT NULL DEFAULT '',
    detail          JSONB NOT NULL DEFAULT '{}'::jsonb,
    checked_at      TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    created_at      TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at      TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_health_cluster_time_idx ON biz_k8s_cluster_health_check (cluster_id, checked_at);

-- +goose Down
DROP TABLE IF EXISTS biz_k8s_cluster_health_check;
DROP TABLE IF EXISTS biz_k8s_cluster_config_revision;
DROP TABLE IF EXISTS biz_k8s_cluster_credential;
DROP TABLE IF EXISTS biz_k8s_cluster;
