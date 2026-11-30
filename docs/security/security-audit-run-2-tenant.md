# 安全审计报告 — 租户模块增量(run-2)

- 运行:`run-2` · profile `quick`(增量 + 上轮结论复核)
- 范围:`internal/service/tenant.go`、`internal/api/adminconsole/tenant.go`、`routes.go`、
  `migrations/000007_tenant.sql`、前端租户页面
- 校验:`validate-coverage-ledger.cjs` 6 单元通过;`validate-findings.cjs` 3 条记录通过
- 前序:`run-1`(控制台补全全量,7 confirmed 已修复)

## 结论

| 结论 | 数量 | 说明 |
|---|---|---|
| 新增已确认 | 1 | 停用套餐仍可经 API 绑定(已修复) |
| 待验证 | 1 | 租户未作为业务数据隔离边界落地 |
| 已排除 | 1 | 租户模块 SQL 注入 |

**未发现高危问题**;租户模块的授权、参数校验、上限原子性、删除生命周期均已覆盖并通过。

## 发现

### 1. [低] 停用套餐仍可通过 API 绑定

前端只展示启用套餐,但 `TenantSave` 只校验套餐存在。直接调用 API 可把 `status=0` 的套餐绑定给租户,
使「停用」策略失效。

- 复现:创建 `pkg-off(status=0)` → `POST /api/admin/tenants {package_id:pkg-off}` → `SUC0000`
- 修复:服务层校验套餐 `status`;修复后返回 `SYS1001 套餐「停用套餐」已停用,不可绑定`
- 回归:E2E「停用套餐不可绑定」通过

### 2. [待验证] 租户未作为业务数据隔离边界

`sys_user.tenant_id` 只做账号归属与配额;客户/流程/会话等业务表无 `tenant_id`,查询无租户谓词。
当前控制台仅平台管理员可用,不构成越权;若开放租户自助,必须先补行级隔离。

- 已在 `docs/CONSOLE-COMPLETION.md` 明确标注该边界,避免"租户=数据隔离"的误读

## 已复核的既有结论

- run-1 的 7 条 confirmed 修复未被本次改动回退(审计中间件、错误归一化、请求体上限、
  配额三维、Redis 降级语义、指标保留、安全头)均在 E2E 与部署验证中保持生效
- 本轮新增的租户端点全部位于 `system:manage` 之下:未登录 401,仅 `customer:*` 的 sales 账号 403

## 覆盖声明

quick profile:6 个单元(5 covered/candidate,1 blocked)。
未覆盖:租户与业务数据的行级隔离实现(需产品决策)、计费/账单、跨租户迁移工具。
单轮增量审计不构成"模块已安全"的结论。
