-- +goose Up
-- 工作台「我的申请」已切换为 Temporal 运行台账(展示我发起的流程实例),
-- 菜单名同步为「我发起的」,避免与客户申请混淆。
UPDATE sys_resource SET name = '我发起的'
WHERE code = 'menu-workbench-requested' AND name = '我的申请';

-- +goose Down
UPDATE sys_resource SET name = '我的申请'
WHERE code = 'menu-workbench-requested' AND name = '我发起的';
