# 安全审计报告 — opic-techbase-demo(管理控制台补全)

- 运行:`run-1` · profile `standard`
- 目标:`/Users/ccoe/WorkBuddy AI/opic-infra/demo`(基线 `ddcd07a` + 本次补全改动)
- 方法:security-audit skill(侦察 → 覆盖单元 → 候选验证 → 结构化输出 → 独立复核 → 报告)
- 校验:`validate-coverage-ledger.cjs` 9 单元通过;`validate-findings.cjs` 11 条记录通过
- 执行边界:仅源码审阅 + 本地回环实例(独立测试库/Redis 容器),未触达生产端点与真实数据

## 结论摘要

| 级别 | 数量 | 说明 |
|---|---|---|
| 高 | 2 | 管理写请求体被截断(功能/完整性)、Redis 未启用即全站自锁(可用性) |
| 中 | 4 | 数据库错误外泄、角色配额失效、请求体无上限、前端缺安全头(低) |
| 低 | 1 | 监控指标无保留期治理 |
| 待验证 | 2 | 知识库提示注入、仓库默认数据库口令 |
| 已排除 | 2 | SQL 注入、会话越权读取 |

**7 条 confirmed 全部已在本次修订中修复**,并在本地实例上完成修复前后对照验证(证据见 `agents/hunter-main/artifacts/`)。

## 关键发现

### 1. [高] 审计中间件把管理写请求体截断为 4KB

`OperationAudit` 为写审计日志读取请求体前 4KB 后,用 `bytes.NewBuffer(raw)` 覆盖了 `c.Request.Body`。
结果:`/api/admin/*` 所有 POST/PUT/DELETE 中序列化后超过 4096 字节的请求在 handler 处解析失败。
新增的「AI 知识库」长文档、「批量系统设置」直接不可用。

- 复现:6KB 文档 → `SYS1001 请求体格式错误`;1.2KB 文档 → `SUC0000`
- 修复:`io.MultiReader` 拼回前缀与剩余字节,保留原 `Closer`
- 验证:同一 6KB 请求修复后 `SUC0000` 并成功切块

### 2. [高] Redis 未启用时全部令牌被判吊销

`token.Revoked` 在 `!redisx.Enabled()` 时直接 `return true`。按文档关闭 Redis(`redis.enabled=false`)后,
登录能成功但所有接口返回 `SYS9101`,整个控制台不可用——与 README「Redis 可选、未启用静默降级」相矛盾。

- 修复:`redisx` 记录 `Configured()`;未配置 → 进程内黑名单 + `session_epoch` 兜底;已配置但故障 → 保持失败闭合
- 验证:未配置时管理接口 `SUC0000`;配置但端口不可达时 HTTP 401(失败闭合保持)

### 3. [中] 数据库错误原文回传客户端

超长字段触发 `ERROR: value too long for type character varying(80) (SQLSTATE 22001)` 原样返回,泄露列类型与约束。

- 修复:`fail()` 统一归一化,细节写 `logger.Warnf`,对外只回通用提示

### 4. [中] 角色维度 AI 配额不参与校验

`checkQuota` 仅覆盖 `global` 与 `user`,种子里的 `role/admin` 配额从未生效,成本控制可被绕过。

- 修复:查询与记账加入 role 分支(按用户所属角色编码匹配)
- 验证:额度收紧为 1 后第二次运行 `SYS1004`,用量同步递增

### 5. [中] 请求体无大小上限

组合根未使用 `MaxBytesReader`,9MiB JSON 会被整包读入。

- 修复:新增 `BodyLimit(8MB)` 中间件;超限请求被拒绝且内存无异常增长

### 6. [低] 前端静态托管缺安全响应头

nginx 仅设置缓存与 gzip,无 CSP / X-Frame-Options / nosniff / Referrer-Policy。

- 修复:统一 `add_header`;CSP 保留 `style-src 'unsafe-inline'`(antd 运行时注入样式),`script-src 'self'`(构建产物无内联脚本)

### 7. [低] 监控指标无保留期治理

每分钟 7 项采样,只有链路清理任务;`monitor.metric_retention_hours` 设置项无消费者。

- 修复:新增 `purge_metrics` 处理器与每日任务(迁移 `000006`),保留期读设置

## 覆盖与局限

- 已覆盖:新增 60+ 管理端点、认证/授权链、审计中间件、配额、监控任务、知识库/智能体、前端托管配置
- 未覆盖:呼叫中心、CRM、BPM、公众号、社媒、Hermes 集群、支付中心(本次未改动,`out_of_scope`)
- 单轮审计不等于穷尽;后续改动应做增量复核

## 复现环境

- 后端:`GO_TECHBASE_DSN` 指向本地 PostgreSQL 16 容器(`:55432`),Redis 7(`:56379`),`APP_PORT=19680`
- 登录:图形验证码为自绘 SVG 点阵,测试脚本 `opic_login.py` 解码后完成登录(仅测试用途)
- 端到端回归:`opic_e2e.py` 83 项断言全部通过
