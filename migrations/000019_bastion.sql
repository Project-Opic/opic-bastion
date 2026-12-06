-- +goose Up
-- next-terminal v3.10.3 行为等价移植：堡垒机管理通用资源表。
-- 参照前端 Api<T> 基类对所有实体共用 getAll/getPaging/getById/create/updateById/deleteById，
-- 因此用 JSONB 承载实体字段，保持「存入什么、取回什么」的线路形状等价（C-03）。
CREATE TABLE IF NOT EXISTS bastion_entities (
    group_name TEXT        NOT NULL,
    id          TEXT        NOT NULL,
    data        JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (group_name, id)
);

CREATE INDEX IF NOT EXISTS idx_bastion_entities_group ON bastion_entities (group_name);
CREATE INDEX IF NOT EXISTS idx_bastion_entities_data ON bastion_entities USING GIN (data);

-- +goose Down
DROP INDEX IF EXISTS idx_bastion_entities_data;
DROP INDEX IF EXISTS idx_bastion_entities_group;
DROP TABLE IF EXISTS bastion_entities;
