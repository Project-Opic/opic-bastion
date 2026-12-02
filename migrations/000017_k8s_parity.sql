-- +goose Up
-- 对齐 k8smanager@1b6a1d8 的 namespace 授权与统计快照能力。
ALTER TABLE biz_k8s_namespace_policy
    ADD COLUMN IF NOT EXISTS scope          VARCHAR(24) NOT NULL DEFAULT 'namespace',
    ADD COLUMN IF NOT EXISTS resource_types JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS action_scope   VARCHAR(24) NOT NULL DEFAULT 'read',
    ADD COLUMN IF NOT EXISTS department_id  BIGINT,
    ADD COLUMN IF NOT EXISTS role           VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS valid_from     TEXT,
    ADD COLUMN IF NOT EXISTS valid_until    TEXT;
CREATE INDEX IF NOT EXISTS biz_k8s_ns_policy_status_idx ON biz_k8s_namespace_policy (status, action_scope);

-- +goose Down
DROP INDEX IF EXISTS biz_k8s_ns_policy_status_idx;
ALTER TABLE biz_k8s_namespace_policy
    DROP COLUMN IF EXISTS valid_until,
    DROP COLUMN IF EXISTS valid_from,
    DROP COLUMN IF EXISTS role,
    DROP COLUMN IF EXISTS department_id,
    DROP COLUMN IF EXISTS action_scope,
    DROP COLUMN IF EXISTS resource_types,
    DROP COLUMN IF EXISTS scope;
