-- 租户管理与租户套餐(gopherforge 系统管理:租户/套餐)
-- 口径:套餐约束"权限范围 + 用户上限 + 存储配额";租户绑定套餐后其用户上限取二者较小值。
-- +goose Up

CREATE TABLE IF NOT EXISTS sys_tenant_package (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) UNIQUE NOT NULL,
    name VARCHAR(80) NOT NULL,
    plan VARCHAR(20) DEFAULT 'free',
    user_limit INTEGER DEFAULT 0,          -- 0 = 不限
    storage_quota_mb INTEGER DEFAULT 0,    -- 0 = 不限
    price_monthly NUMERIC(12, 2) DEFAULT 0,
    permission_codes TEXT,                 -- 逗号分隔的权限码;空 = 不限
    status SMALLINT DEFAULT 1,
    remark VARCHAR(255),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS sys_tenant (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) UNIQUE NOT NULL,
    name VARCHAR(80) NOT NULL,
    plan VARCHAR(20) DEFAULT 'free',
    max_users INTEGER DEFAULT 0,           -- 0 = 按套餐/不限
    package_id BIGINT,
    contact VARCHAR(50),
    phone VARCHAR(30),
    email VARCHAR(120),
    expire_at TEXT,                        -- 空 = 长期
    status SMALLINT DEFAULT 1,
    remark VARCHAR(255),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

-- 用户归属租户(可空 = 平台侧账号)
ALTER TABLE sys_user ADD COLUMN IF NOT EXISTS tenant_id BIGINT;
CREATE INDEX IF NOT EXISTS idx_user_tenant ON sys_user (tenant_id);

-- 管理菜单(幂等)
INSERT INTO sys_resource (parent_id, name, code, permission_code, type, path, component, icon, sort_order, status)
SELECT r.id, x.name, x.code, 'system:manage', 'MENU', x.path, NULL, x.icon, x.sort, 1
FROM sys_resource r
CROSS JOIN (VALUES
  ('租户管理', 'menu-system-tenant', '/admin/system/tenants', 'TeamOutlined', 9),
  ('租户套餐', 'menu-system-tenant-package', '/admin/system/tenant-packages', 'AppstoreOutlined', 10)
) AS x(name, code, path, icon, sort)
WHERE r.code = 'menu-system' AND NOT EXISTS (SELECT 1 FROM sys_resource WHERE code = x.code);

-- 种子套餐(幂等)
INSERT INTO sys_tenant_package (code, name, plan, user_limit, storage_quota_mb, price_monthly, permission_codes, remark)
SELECT x.code, x.name, x.plan, x.user_limit, x.storage, x.price, x.perms, x.remark
FROM (VALUES
  ('pkg-free', '基础版', 'free', 10, 1024, 0.00,
   'customer:save,customer:submit,customer:query', '个人/试用租户:基础业务权限'),
  ('pkg-pro', '专业版', 'pro', 50, 10240, 980.00,
   'customer:save,customer:submit,customer:query,customer:approve-manager,flow:definition:add,flow:definition:edit', '团队租户:含流程编排'),
  ('pkg-enterprise', '旗舰版', 'enterprise', 0, 0, 4980.00, '', '不限用户与存储,全量权限')
) AS x(code, name, plan, user_limit, storage, price, perms, remark)
WHERE NOT EXISTS (SELECT 1 FROM sys_tenant_package p WHERE p.code = x.code);

-- 默认租户(幂等;承载存量用户)
INSERT INTO sys_tenant (code, name, plan, max_users, package_id, contact, remark)
SELECT 'default', '默认租户', 'free', 0,
       (SELECT id FROM sys_tenant_package WHERE code = 'pkg-free'),
       '管理员', '存量用户归属租户'
WHERE NOT EXISTS (SELECT 1 FROM sys_tenant t WHERE t.code = 'default');

UPDATE sys_user SET tenant_id = (SELECT id FROM sys_tenant WHERE code = 'default')
WHERE tenant_id IS NULL;

-- +goose Down
UPDATE sys_user SET tenant_id = NULL;
ALTER TABLE sys_user DROP COLUMN IF EXISTS tenant_id;
DELETE FROM sys_resource WHERE code IN ('menu-system-tenant', 'menu-system-tenant-package');
DROP TABLE IF EXISTS sys_tenant;
DROP TABLE IF EXISTS sys_tenant_package;
