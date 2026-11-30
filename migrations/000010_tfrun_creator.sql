-- +goose Up
-- 运行台账补发起人:工作台「我发起的」需要按发起人过滤。
-- 此前 temporalflow_run 只有 def_id/code,无法回答「谁发起的」。
ALTER TABLE temporalflow_run ADD COLUMN IF NOT EXISTS creator_id BIGINT;
ALTER TABLE temporalflow_run ADD COLUMN IF NOT EXISTS creator_name TEXT;

CREATE INDEX IF NOT EXISTS idx_tfrun_creator ON temporalflow_run (creator_id);

-- +goose Down
DROP INDEX IF EXISTS idx_tfrun_creator;
ALTER TABLE temporalflow_run DROP COLUMN IF EXISTS creator_id;
ALTER TABLE temporalflow_run DROP COLUMN IF EXISTS creator_name;
