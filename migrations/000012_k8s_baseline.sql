-- +goose Up
-- k8smanager B 层 k8s_config 版本基线：Kubernetes ↔ kubeasz ↔ 操作系统 对应关系。
-- 来源：k8smanager@1b6a1d82 backend/k8s_config/models.py:6-124
-- 时间列沿用底座 TEXT 格式（000001_init_techbase.sql），UTC 存储、展示层本地化。

CREATE TABLE IF NOT EXISTS biz_k8s_version_mapping (
    id                  BIGSERIAL PRIMARY KEY,
    kubernetes_version  VARCHAR(40) NOT NULL UNIQUE,
    kubeasz_version     VARCHAR(40) NOT NULL,
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order          INTEGER NOT NULL DEFAULT 0,
    remark              TEXT,
    created_at          TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at          TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS biz_k8s_version_active_idx ON biz_k8s_version_mapping (is_active, sort_order);

CREATE TABLE IF NOT EXISTS biz_k8s_supported_os (
    id         BIGSERIAL PRIMARY KEY,
    os_type    VARCHAR(80) NOT NULL,
    version    VARCHAR(80) NOT NULL,
    notes_url  VARCHAR(500),
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    remark     TEXT,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    CONSTRAINT uniq_k8s_os_type_and_version UNIQUE (os_type, version)
);
CREATE INDEX IF NOT EXISTS biz_k8s_os_active_idx ON biz_k8s_supported_os (is_active, sort_order);

-- M2M through 表：唯一权威在两张主表，本表只表达关联，不重复存 name（派生视图不做第二份真相）。
CREATE TABLE IF NOT EXISTS biz_k8s_version_supported_os (
    version_id BIGINT NOT NULL REFERENCES biz_k8s_version_mapping(id) ON DELETE CASCADE,
    os_id      BIGINT NOT NULL REFERENCES biz_k8s_supported_os(id) ON DELETE CASCADE,
    PRIMARY KEY (version_id, os_id)
);

-- +goose Down
DROP TABLE IF EXISTS biz_k8s_version_supported_os;
DROP TABLE IF EXISTS biz_k8s_supported_os;
DROP TABLE IF EXISTS biz_k8s_version_mapping;
