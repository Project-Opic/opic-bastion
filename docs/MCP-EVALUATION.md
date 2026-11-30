# opic-techbase-demo 接入 MCP Server 评估

> 基线：`main @ 7395824`（goose 迁移 v11）
> 配套文档：`docs/API-REFERENCE.md`（202 个 REST 端点）
> 评估日期：2026-10-24

## 1. 结论（TL;DR）

| 项 | 结论 |
|---|---|
| 是否建议做 | **建议做**。项目已有 RBAC、审计、限速、JWT 的完整底座，改造成本主要在工具集设计而非基础设施 |
| 推荐方案 | **独立进程的 MCP Server**，复用 `internal/service` 层，走 Streamable HTTP |
| SDK 选型 | 官方 `github.com/modelcontextprotocol/go-sdk`（已确认可拉取，当前稳定版 v1.7.0） |
| 开放范围 | **只读工具优先**；写操作按权限码门禁；删除类默认禁用 |
| 最小 PoC | 3 个只读工具 + JWT 认证，约 **2～3 天** |
| 完整三阶段 | 约 **7～9 天** |

## 2. 现状盘点

### 2.1 对 MCP 友好的既有能力

| 能力 | 位置 | 对 MCP 的价值 |
|---|---|---|
| service 层薄封装 | `internal/service/*.go` | 工具实现可直接调函数，不必再走 HTTP |
| RBAC 权限码 | `GetPermissionCodes` / `middleware.RequirePermission` | 工具级授权可直接复用，无需重建模型 |
| 操作审计 | `service.WriteAudit`（含 IP/地域/UA） | MCP 写操作天然可审计 |
| JWT 解析与会话代际 | `internal/pkg/auth`、`sys_user.session_epoch` | 可强制失效 agent 凭证 |
| 限速退避器 | `internal/api/auth` 的 source/account limiter | 同款思路可做工具级限速 |
| LLM 账号 / 知识库 / 智能体 | `/api/admin/ai/*`、`/api/assistant/*` | 项目本身就是 agent 基础设施，MCP 是自然延伸 |
| Temporal 工作流 | `pkg/temporalflow` | 可暴露「发起流程」「查询运行」这类高价值 agent 动作 |

### 2.2 需要处理的问题

1. **端点粒度太细**：202 个端点直接镜像成工具不可行（工具描述会占满上下文、模型也选不准）。必须**面向任务重组**，预计收敛到 20～30 个工具。
2. **`service` 包依赖全局 `store.DB`**：独立进程启动时需先完成 store 初始化与 goose 迁移检查，否则工具调用会 panic。
3. **攻击面扩大**：MCP 端点一旦暴露，等于把管理能力交给外部模型驱动，必须比 REST 更严格的默认拒绝策略。
4. **Prompt 注入**：工具返回值里的用户内容（工单正文、知识库、客户名称）可能携带指令，诱导 agent 调用危险工具。

## 3. 方案对比

| 方案 | 做法 | 优点 | 缺点 | 结论 |
|---|---|---|---|---|
| **A. 独立进程**（推荐） | 新建 `cmd/mcpserver` 二进制，复用 `internal/service`，以 Streamable HTTP 对外 | 故障隔离、可独立部署与限流、不扩大主服务面、可按需裁剪工具 | 多一个部署单元；需自行完成 store 初始化 | ✅ **推荐** |
| B. 进程内嵌 | 在现有 gin 中增加 `/mcp` 路由 | 无新部署单元、直接复用全部中间件 | 长连接/并发压力直接冲击主服务；安全面扩大到全部管理能力；升级耦合 | ❌ |
| C. 网关代理 | MCP Server 只做协议转换，转发到现有 REST | 与主仓完全解耦、语言无关 | 多一跳网络；认证传递与错误映射重复实现；无法复用 service 的事务语义 | ⚠️ 备选（若未来要跨语言） |

## 4. 推荐架构

```
MCP Client（Agent / IDE）
   │  Streamable HTTP + Authorization: Bearer <JWT>
   ▼
mcpserver（新二进制，同 compose 栈）
   ├─ JWT 解析 + 会话代际校验
   ├─ 工具级权限码校验（复用 GetPermissionCodes）
   ├─ 工具级限速（userID + tool）
   └─ 调用 internal/service（与 REST 完全同源）
          ├─ PostgreSQL / Redis
          ├─ Temporal（流程运行、Signal）
          └─ NATS（事件）
```

复用清单：`internal/service`、`pkg/temporalflow`、`pkg/errcode`、`internal/pkg/auth`、`pkg/logger`。
**不复用**：`internal/api/*`（HTTP 层），工具直接调 service，避免二次解析。

## 5. 工具集设计

### 5.1 分层原则

| 层级 | 风险 | 默认策略 |
|---|---|---|
| T0 只读查询 | 低 | 默认开放（仍需登录） |
| T1 流程/审批动作 | 中 | 需对应权限码 + 强制审计 |
| T2 管理写操作 | 高 | 需权限码 + 二次确认；删除类默认禁用 |

### 5.2 建议工具清单（T0 只读，约 14 个）

| 工具名 | 入参 | 权限码 | 对应现有端点 |
|---|---|---|---|
| `get_dashboard_stats` | — | 登录即可 | `/api/admin/system-stats` |
| `list_my_todo` | `page`/`size` | 登录即可 | `/api/workbench/todo` |
| `list_my_done` | `page`/`size` | 登录即可 | `/api/workbench/done` |
| `list_my_requested` | `page`/`size` | 登录即可 | `/api/workbench/requested` |
| `list_online_users` | — | `system:manage` | `/api/admin/online-users` |
| `query_login_logs` | `page`/`size`/`username`/`ip` | `system:manage` | `/api/admin/logs/login` |
| `get_login_geo_distribution` | `days`(7/14/30) | `system:manage` | `/api/admin/logs/login/geo` |
| `query_operation_logs` | `page`/`size` | `system:manage` | `/api/admin/logs/operation` |
| `list_tenants` | `keyword`/`page`/`size` | `system:manage` | `/api/admin/tenants` |
| `list_users` | `keyword`/`page`/`size` | `system:manage` | `/api/users` |
| `get_monitor_overview` | — | `system:manage` | `/api/admin/monitor/overview` |
| `list_alerts` | `status` | `system:manage` | `/api/admin/alerts/events` |
| `list_cs_tickets` | `status`/`page`/`size` | `system:manage` | `/api/admin/cs/tickets` |
| `get_ai_usage` | `days` | `system:manage` | `/api/admin/ai/usage` |
| `list_flow_runs` | `status`/`limit` | `system:manage` | `/api/admin/temporalflow/runs` |
| `list_flow_tasks` | `status` | `system:manage` | `/api/admin/temporalflow/tasks` |

### 5.3 建议工具清单（T1 动作，约 4 个）

| 工具名 | 入参 | 权限码 | 说明 |
|---|---|---|---|
| `approve_flow_task` | `task_id`、`comment` | 任务归属校验（同 REST） | 发 `tf-task-<id>` Signal |
| `reject_flow_task` | `task_id`、`comment` | 任务归属校验 | 同上 |
| `start_flow_run` | `definition_code`、`vars` | `system:manage` | 发起 Temporal 流程 |
| `search_knowledge` | `query`、`top_k` | 登录即可 | 知识库检索，agent 最常用 |

### 5.4 设计原则

1. **面向任务，不做 CRUD 镜像**。例：`get_login_geo_distribution(days)` 一个工具胜过 `logs/login` + `logs/login/geo` + `logs/login/region` 三个。
2. **命名 `动词_名词`**，snake_case，与 REST 路径保持可辨认的映射关系。
3. **入参白名单化**，禁止透传任意 JSON；每个字段显式声明类型与取值范围。
4. **返回结构化结果 + 简短摘要**，不要把 200 行原始记录塞回上下文；分页由 agent 通过参数控制。
5. 工具描述（description）中**不得包含任何用户可控内容**，防止注入。

## 6. 认证与授权

| 环节 | 做法 |
|---|---|
| 身份 | MCP client 持用户 JWT；`Authorization: Bearer <token>` |
| 校验 | server 启动时解析 → 校验 `session_epoch` → 取 userID/username |
| 授权 | 每个工具声明所需权限码，**执行前**校验，不满足直接返回 MCP error（不触达 service） |
| 审计 | 所有 T1/T2 工具调用走 `service.WriteAudit`，action 统一加 `MCP:` 前缀，便于与人工操作区分 |
| 限速 | 按 `userID + tool` 双维限速，复用现有退避器思路 |
| 吊销 | 修改 `session_epoch` 即使所有 agent 凭证失效 |

## 7. 安全评估

| 风险 | 等级 | 缓解措施 |
|---|---|---|
| Prompt 注入（工具返回值携带指令，诱导 agent 调危险工具） | **高** | ① 对用户内容字段（工单正文、客户名、知识片段）做长度截断与转义；② 危险工具（T1/T2）要求显式参数，不接受从文本解析；③ 工具输出与指令严格分离 |
| 越权调用 | 高 | 工具级权限码前置校验 + 任务归属校验（与 REST 同口径） |
| 批量破坏 | 高 | 删除类工具默认不注册；批量入参设上限；写操作走现有事务与校验 |
| 敏感信息外泄 | 中 | 沿用现有脱敏（AI 账号 `api_key` 打码、密码不回显）；MCP 输出统一过一遍脱敏 |
| 凭证泄露 | 中 | 仅内网暴露或经 Traefik + 额外鉴权；JWT 12h 短有效期 + `session_epoch` 可吊销 |
| 信号风暴 | 中 | `approve_flow_task` 等对 Temporal 发 Signal 的工具加单用户并发上限 |
| 拒绝服务 | 中 | 请求体上限、单次返回行数上限、工具级超时 |

## 8. 工作量与分期

| 阶段 | 内容 | 估时 | 验收标准 |
|---|---|---|---|
| P0 PoC | `cmd/mcpserver` 骨架 + store 初始化 + 3 个只读工具（`list_my_todo`、`get_login_geo_distribution`、`list_flow_runs`）+ JWT 认证 | 2～3 天 | 任意 MCP client 连通并正确返回数据；无 token 被拒 |
| P1 只读全量 | 补齐 T0 全部工具 + 权限码门禁 + 限速 + 脱敏 + 工具描述审校 | 2 天 | 16 个只读工具全部可用；越权返回明确错误 |
| P2 动作类 | T1 四个工具 + 审计 + 并发上限 + 二次确认 | 2 天 | 审批动作可在 agent 侧完成，审计可区分 MCP 来源 |
| P3 部署与文档 | compose 接入、Traefik 路由、`docs/MCP-GUIDE.md`、E2E | 1 天 | 线上可访问；E2E 覆盖正常/越权/失效凭证三种路径 |

合计约 **7～9 天**（单人）。

## 9. 风险与未决问题

1. **SDK 版本较新**：官方 Go SDK 目前 v1.7.0 稳定、v1.8.0 为预发布，建议锁定 `v1.7.0` 并关注协议变更。
2. **service 层全局依赖**：`store.DB` 是包级变量，独立进程必须保证初始化顺序；建议在 mcpserver 的 `main` 中显式调用与主程序相同的初始化函数，避免隐式耦合。
3. **多租户隔离传递**：MCP 场景下 agent 可能跨租户查询，需确认工具是否按用户租户过滤（现有 service 已按用户过滤，但工具若按 id 直查需复核）。
4. **工具数量增长**：超过 30 个后建议按域拆分多个 MCP server（监控域 / 流程域 / 客服域），避免单 server 工具表过大。
5. **是否需要 Resource 能力**：除 Tool 外，可考虑把「仪表盘快照」「监控概览」等作为 MCP Resource 暴露，便于 agent 订阅式读取。P0 阶段不建议做。

## 10. 建议的第一步

先做 P0：一个最小可运行的 MCP Server（3 个只读工具 + JWT 认证），部署进现有 compose 栈，用任意 MCP client（如 Claude Desktop / Cline）实际连通一次。这样能在投入完整工具集之前，验证协议、认证与部署链路是否顺畅。
