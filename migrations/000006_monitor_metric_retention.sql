-- 监控指标清理任务(补齐指标采样表的保留期治理;幂等)
-- +goose Up
INSERT INTO monitor_job (name, cron, handler, params, enabled)
SELECT '指标清理', '0 4 * * *', 'purge_metrics', '{}', 1
WHERE NOT EXISTS (SELECT 1 FROM monitor_job WHERE handler = 'purge_metrics');

-- +goose Down
DELETE FROM monitor_job WHERE handler = 'purge_metrics';
