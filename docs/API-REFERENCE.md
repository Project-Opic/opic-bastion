# opic-techbase-demo RESTful API 参考

> 基线：`main @ 7395824`（goose 迁移 v11）
> 线上地址：https://techbase.opic-ai.ccoe.tech
> 生成方式：从 `internal/api/routes.go` 与 `internal/api/adminconsole/temporalflow.go` 的路由注册自动提取，非手工维护

## 1. 总览

| 项 | 值 |
|---|---|
| 业务端点 | **204** |
| 健康检查端点 | 5（匿名） |
| 业务模块 | 15 |
| HTTP 方法分布 | GET 91 / POST 53 / PUT 36 / DELETE 24 |
| 接口前缀 | `/api`，管理控制台为 `/api/admin` |
| 服务端口 | 9680（对外经 Traefik 443 暴露） |

## 2. 通用约定

### 2.1 认证

- **Bearer Token（JWT）**：请求头 `Authorization: Bearer <token>`，默认 12 小时有效。
- 获取方式：`POST /api/auth/login`（需图形验证码 `captcha_id` + `captcha_code`），或经 Zitadel / Casdoor SSO 回调换取本地令牌。
- 退出：`POST /api/auth/logout` 吊销当前会话令牌。
- 强制下线：修改 `sys_user.session_epoch` 会使该用户**所有**令牌立即失效。
- 未登录访问受保护接口返回 HTTP 401；无权限返回 `SYS9103`。

### 2.2 响应封装

所有业务接口统一信封：

```json
{ "returnInfo": { "returnCode": "SUC0000", "errorMsg": "" }, "data": ... }
```

- 成功固定 `SUC0000`。
- **业务失败也返回 HTTP 200**，错误信息放在 `returnInfo` 中；只有认证失败返回 401。
- 分页接口 `data` 形如 `{"list":[],"total":0,"page":1,"size":20}`。
- 分页参数：`page`（默认 1）、`size`（默认 10 或 20，上限 200，越界回退默认值）。

### 2.3 错误码

| 错误码 | 含义 |
|---|---|
| `SYS1001` | 参数错误 |
| `SYS1002` | 对象不存在 |
| `SYS1003` | 唯一性冲突 |
| `SYS1004` | 状态不允许该操作 |
| `SYS1005` | 流程状态错误（已处理 / 已结束） |
| `SYS1006` | 任务不属于当前用户 |
| `SYS1007` | 流程未发布 |
| `SYS1008` | 流程图非法 |
| `SYS1009` | 规则校验未通过 |
| `SYS9001` | 服务内部错误 |
| `SYS9002` | 数据库错误 |
| `SYS9003` | 配置错误 |
| `SYS9101` | 未登录或凭证失效 |
| `SYS9102` | 凭证无效 |
| `SYS9103` | 无权限 |
| `SYS9104` | 用户名或密码错误 / 账号禁用 |

### 2.4 权限模型（三级）

| 级别 | 范围 | 说明 |
|---|---|---|
| 匿名 | `/api/auth/*` 登录入口、`/health*` | 无需令牌 |
| 登录 | `/api/*` | 有效 JWT 即可 |
| 管理 | `/api/admin/*` | 需权限码 `system:manage`（超管 `*` 放行） |

部分写操作还需**细分权限码**（见下表「额外权限码」列）。管理端写操作统一经过 `OperationAudit` 中间件落操作日志（含客户端 IP / 地域 / UA）。

### 2.5 路径参数

`:id` / `:userId` / `:code` 均为路径参数，替换为实际值即可，例如 `GET /api/admin/tenants/3/users`。

## 3. 健康检查（匿名）

| 方法 | 路径 | 说明 |
|---|---|---|
| `GET` | `/health` | 进程存活，返回 `{"status":"ok"}` |
| `GET` | `/health/live` | 存活探针，返回 `{"status":"live"}` |
| `GET` | `/health/ready` | 就绪探针（探测数据库），不可用时返回 503 |
| `GET` | `/health/check` | 存活 + 当前时间 |
| `GET` | `/metrics` | Prometheus 指标，**仅指标开关开启时注册**，且需登录 + `system:manage` |

## 4. 模块统计

| 模块 | 端点数 |
|---|---|
| 智能客服 | 28 |
| AI 与智能体 | 26 |
| 用户/角色/权限/资源 | 23 |
| 运维监控 | 23 |
| 部门/岗位/字典/设置 | 18 |
| 消息中心 | 14 |
| 租户与套餐 | 13 |
| 流程 V1 | 12 |
| Temporal 流程 | 10 |
| 认证 | 9 |
| 客户申请 | 6 |
| 工作台/审批 | 6 |
| 日志审计/在线用户 | 6 |
| 元数据/AI 助手 | 5 |
| 系统其它 | 5 |

## 5. 端点明细


### Temporal 流程（10 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/admin/temporalflow/definitions` | 登录 + system:manage | — |
| `POST` | `/api/admin/temporalflow/definitions` | 登录 + system:manage | — |
| `GET` | `/api/admin/temporalflow/definitions/:id` | 登录 + system:manage | — |
| `POST` | `/api/admin/temporalflow/definitions/:id/publish` | 登录 + system:manage | — |
| `POST` | `/api/admin/temporalflow/definitions/:id/run` | 登录 + system:manage | — |
| `GET` | `/api/admin/temporalflow/runs` | 登录 + system:manage | — |
| `GET` | `/api/admin/temporalflow/tasks` | 登录 + system:manage | — |
| `POST` | `/api/admin/temporalflow/tasks/:id/approve` | 登录 + system:manage | — |
| `POST` | `/api/admin/temporalflow/tasks/:id/reject` | 登录 + system:manage | — |
| `POST` | `/api/admin/temporalflow/validate` | 登录 + system:manage | — |

### 认证（9 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/auth/callback` | 匿名 | — |
| `GET` | `/api/auth/captcha` | 匿名 | — |
| `GET` | `/api/auth/casdoor/callback` | 匿名 | — |
| `GET` | `/api/auth/casdoor/login-url` | 匿名 | — |
| `GET` | `/api/auth/info` | 登录 | — |
| `POST` | `/api/auth/login` | 匿名 | — |
| `GET` | `/api/auth/login-url` | 匿名 | — |
| `POST` | `/api/auth/logout` | 登录 | — |
| `GET` | `/api/auth/mode` | 匿名 | — |

### 元数据/AI 助手（5 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `POST` | `/api/assistant/chat` | 登录 | — |
| `GET` | `/api/assistant/models` | 登录 | — |
| `GET` | `/api/meta/customer-status` | 登录 | — |
| `GET` | `/api/meta/dictionaries` | 登录 | — |
| `GET` | `/api/meta/rules` | 登录 | — |

### 客户申请（6 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/customer` | 登录 | — |
| `GET` | `/api/customer/:id` | 登录 | — |
| `PUT` | `/api/customer/:id/draft` | 登录 | — |
| `POST` | `/api/customer/:id/submit` | 登录 | — |
| `POST` | `/api/customer/:id/withdraw` | 登录 | — |
| `POST` | `/api/customer/draft` | 登录 | — |

### 工作台/审批（6 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/workbench/done` | 登录 | — |
| `GET` | `/api/workbench/requested` | 登录 | — |
| `GET` | `/api/workbench/todo` | 登录 | — |
| `POST` | `/api/workbench/todo/:id/approve` | 登录 | — |
| `POST` | `/api/workbench/todo/:id/reject` | 登录 | — |
| `POST` | `/api/workbench/todo/:id/return` | 登录 | — |

### 流程 V1（12 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/flow/definitions` | 登录 | — |
| `POST` | `/api/flow/definitions` | 登录 | `flow:definition:add` |
| `GET` | `/api/flow/definitions/:id` | 登录 | — |
| `PUT` | `/api/flow/definitions/:id` | 登录 | `flow:definition:edit` |
| `GET` | `/api/flow/definitions/:id/graph` | 登录 | — |
| `POST` | `/api/flow/definitions/:id/publish` | 登录 | `flow:definition:publish` |
| `GET` | `/api/flow/instances` | 登录 | — |
| `GET` | `/api/flow/instances/:id` | 登录 | — |
| `PUT` | `/api/flow/instances/:id/terminate` | 登录 | `flow:instance:terminate` |
| `GET` | `/api/flow/tasks` | 登录 | — |
| `PUT` | `/api/flow/tasks/:id/transfer` | 登录 | `flow:task:transfer` |
| `PUT` | `/api/flow/tasks/:id/urge` | 登录 | `flow:task:urge` |

### 用户/角色/权限/资源（23 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/permissions` | 登录 | — |
| `POST` | `/api/permissions` | 登录 | `system:permission:add` |
| `DELETE` | `/api/permissions/:id` | 登录 | `system:permission:delete` |
| `PUT` | `/api/permissions/:id` | 登录 | `system:permission:edit` |
| `GET` | `/api/permissions/all` | 登录 | — |
| `GET` | `/api/resources` | 登录 | — |
| `POST` | `/api/resources` | 登录 | `system:resource:add` |
| `DELETE` | `/api/resources/:id` | 登录 | `system:resource:delete` |
| `PUT` | `/api/resources/:id` | 登录 | `system:resource:edit` |
| `GET` | `/api/resources/tree` | 登录 | — |
| `GET` | `/api/roles` | 登录 | — |
| `POST` | `/api/roles` | 登录 | `system:role:add` |
| `DELETE` | `/api/roles/:id` | 登录 | `system:role:delete` |
| `PUT` | `/api/roles/:id` | 登录 | `system:role:edit` |
| `PUT` | `/api/roles/:id/permissions` | 登录 | `system:role:assign` |
| `PUT` | `/api/roles/:id/resources` | 登录 | `system:role:assign` |
| `GET` | `/api/users` | 登录 | — |
| `POST` | `/api/users` | 登录 | `system:user:add` |
| `DELETE` | `/api/users/:id` | 登录 | `system:user:delete` |
| `PUT` | `/api/users/:id` | 登录 | `system:user:edit` |
| `PUT` | `/api/users/:id/reset-pwd` | 登录 | `system:user:reset-pwd` |
| `PUT` | `/api/users/:id/roles` | 登录 | `system:user:assign-role` |
| `GET` | `/api/users/options` | 登录 | — |

### 部门/岗位/字典/设置（18 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/admin/depts` | 登录 + system:manage | — |
| `POST` | `/api/admin/depts` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/depts/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/depts/:id` | 登录 + system:manage | — |
| `POST` | `/api/admin/dict-items` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/dict-items/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/dict-items/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/dicts` | 登录 + system:manage | — |
| `POST` | `/api/admin/dicts` | 登录 + system:manage | — |
| `GET` | `/api/admin/dicts/:code/items` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/dicts/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/dicts/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/posts` | 登录 + system:manage | — |
| `POST` | `/api/admin/posts` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/posts/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/posts/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/settings` | 登录 + system:manage | — |
| `PUT` | `/api/admin/settings` | 登录 + system:manage | — |

### 租户与套餐（13 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/admin/tenant-package-options` | 登录 + system:manage | — |
| `GET` | `/api/admin/tenant-packages` | 登录 + system:manage | — |
| `POST` | `/api/admin/tenant-packages` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/tenant-packages/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/tenant-packages/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/tenant-stats` | 登录 + system:manage | — |
| `GET` | `/api/admin/tenants` | 登录 + system:manage | — |
| `POST` | `/api/admin/tenants` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/tenants/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/tenants/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/tenants/:id/users` | 登录 + system:manage | — |
| `POST` | `/api/admin/tenants/:id/users` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/tenants/:id/users/:userId` | 登录 + system:manage | — |

### 消息中心（14 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/admin/inbox` | 登录 + system:manage | — |
| `POST` | `/api/admin/inbox` | 登录 + system:manage | — |
| `PUT` | `/api/admin/inbox/:id/read` | 登录 + system:manage | — |
| `PUT` | `/api/admin/inbox/read-all` | 登录 + system:manage | — |
| `GET` | `/api/admin/notice` | 登录 + system:manage | — |
| `POST` | `/api/admin/notice` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/notice/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/notice/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/notify-templates` | 登录 + system:manage | — |
| `POST` | `/api/admin/notify-templates` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/notify-templates/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/notify-templates/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/sms` | 登录 + system:manage | — |
| `POST` | `/api/admin/sms` | 登录 + system:manage | — |

### 日志审计/在线用户（6 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/admin/logs/audit` | 登录 + system:manage | — |
| `GET` | `/api/admin/logs/login` | 登录 + system:manage | — |
| `GET` | `/api/admin/logs/login/geo` | 登录 + system:manage | — |
| `GET` | `/api/admin/logs/login/region` | 登录 + system:manage | — |
| `GET` | `/api/admin/logs/operation` | 登录 + system:manage | — |
| `GET` | `/api/admin/online-users` | 登录 + system:manage | — |

### 运维监控（21 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `POST` | `/api/admin/alerts/evaluate` | 登录 + system:manage | — |
| `GET` | `/api/admin/alerts/events` | 登录 + system:manage | — |
| `GET` | `/api/admin/alerts/rules` | 登录 + system:manage | — |
| `POST` | `/api/admin/alerts/rules` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/alerts/rules/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/alerts/rules/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/alerts/summary` | 登录 + system:manage | — |
| `GET` | `/api/admin/jobs` | 登录 + system:manage | — |
| `POST` | `/api/admin/jobs` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/jobs/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/jobs/:id` | 登录 + system:manage | — |
| `POST` | `/api/admin/jobs/:id/run` | 登录 + system:manage | — |
| `GET` | `/api/admin/jobs/runs` | 登录 + system:manage | — |
| `GET` | `/api/admin/monitor/database` | 登录 + system:manage | — |
| `GET` | `/api/admin/monitor/metrics` | 登录 + system:manage | — |
| `GET` | `/api/admin/monitor/nats` | 登录 + system:manage | — |
| `GET` | `/api/admin/monitor/overview` | 登录 + system:manage | — |
| `GET` | `/api/admin/monitor/temporal` | 登录 + system:manage | — |
| `GET` | `/api/admin/monitor/redis` | 登录 + system:manage | — |
| `GET` | `/api/admin/monitor/server` | 登录 + system:manage | — |
| `GET` | `/api/admin/monitor/trend` | 登录 + system:manage | — |
| `GET` | `/api/admin/traces` | 登录 + system:manage | — |
| `GET` | `/api/admin/traces/summary` | 登录 + system:manage | — |

### 智能客服（28 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/admin/cs/conversations` | 登录 + system:manage | — |
| `GET` | `/api/admin/cs/conversations/:id` | 登录 + system:manage | — |
| `POST` | `/api/admin/cs/conversations/:id/assign` | 登录 + system:manage | — |
| `POST` | `/api/admin/cs/conversations/:id/close` | 登录 + system:manage | — |
| `POST` | `/api/admin/cs/conversations/:id/rate` | 登录 + system:manage | — |
| `POST` | `/api/admin/cs/conversations/:id/reply` | 登录 + system:manage | — |
| `GET` | `/api/admin/cs/kb-misses` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/cs/kb-misses/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/cs/kb-misses/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/cs/low-ratings` | 登录 + system:manage | — |
| `GET` | `/api/admin/cs/sensitive-words` | 登录 + system:manage | — |
| `POST` | `/api/admin/cs/sensitive-words` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/cs/sensitive-words/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/cs/sensitive-words/:id` | 登录 + system:manage | — |
| `POST` | `/api/admin/cs/sensitive-words/check` | 登录 + system:manage | — |
| `GET` | `/api/admin/cs/sites` | 登录 + system:manage | — |
| `POST` | `/api/admin/cs/sites` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/cs/sites/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/cs/sites/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/cs/skill-groups` | 登录 + system:manage | — |
| `POST` | `/api/admin/cs/skill-groups` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/cs/skill-groups/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/cs/skill-groups/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/cs/stats` | 登录 + system:manage | — |
| `GET` | `/api/admin/cs/tickets` | 登录 + system:manage | — |
| `POST` | `/api/admin/cs/tickets` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/cs/tickets/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/cs/tickets/:id` | 登录 + system:manage | — |

### AI 与智能体（26 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/admin/ai/accounts` | 登录 + system:manage | — |
| `POST` | `/api/admin/ai/accounts` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/ai/accounts/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/ai/accounts/:id` | 登录 + system:manage | — |
| `POST` | `/api/admin/ai/accounts/:id/test` | 登录 + system:manage | — |
| `GET` | `/api/admin/ai/agents` | 登录 + system:manage | — |
| `POST` | `/api/admin/ai/agents` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/ai/agents/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/ai/agents/:id` | 登录 + system:manage | — |
| `POST` | `/api/admin/ai/agents/:id/run` | 登录 + system:manage | — |
| `GET` | `/api/admin/ai/agents/runs` | 登录 + system:manage | — |
| `GET` | `/api/admin/ai/catalog` | 登录 + system:manage | — |
| `GET` | `/api/admin/ai/kb` | 登录 + system:manage | — |
| `POST` | `/api/admin/ai/kb` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/ai/kb/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/ai/kb/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/ai/kb/:id` | 登录 + system:manage | — |
| `GET` | `/api/admin/ai/kb/search` | 登录 + system:manage | — |
| `GET` | `/api/admin/ai/quotas` | 登录 + system:manage | — |
| `POST` | `/api/admin/ai/quotas` | 登录 + system:manage | — |
| `DELETE` | `/api/admin/ai/quotas/:id` | 登录 + system:manage | — |
| `PUT` | `/api/admin/ai/quotas/:id` | 登录 + system:manage | — |
| `POST` | `/api/admin/ai/quotas/:id/reset` | 登录 + system:manage | — |
| `GET` | `/api/admin/ai/upstream-models` | 登录 + system:manage | — |
| `POST` | `/api/admin/ai/upstream-models` | 登录 + system:manage | — |
| `GET` | `/api/admin/ai/usage` | 登录 + system:manage | — |

### 系统其它（5 个）

| 方法 | 路径 | 鉴权 | 额外权限码 |
|---|---|---|---|
| `GET` | `/api/admin/errcodes` | 登录 + system:manage | — |
| `GET` | `/api/admin/isolation` | 登录 + system:manage | — |
| `GET` | `/api/admin/llm-config` | 登录 + system:manage | — |
| `PUT` | `/api/admin/llm-config` | 登录 + system:manage | — |
| `GET` | `/api/admin/system-stats` | 登录 + system:manage | — |

**合计 204 个业务端点**

## 6. 说明与注意事项

1. **两套流程引擎并存**：
   - `/api/flow/*` 为 V1 自研审批流（`flow_definition` / `flow_instance` / `flow_task`），仅保留运行兼容，管理控制台已不再挂菜单。
   - `/api/admin/temporalflow/*` 为 Temporal 流程（`flow_definition.flow_type='TEMPORAL'` / `temporalflow_run` / `temporalflow_task`），是流程设计、流程实例、任务管理、工作台的当前数据源。
2. **审批动作**：Temporal 流程只支持 `APPROVE` / `REJECT` 两种人工结果（通过 Signal `tf-task-<id>` 回传），`/api/workbench/todo/:id/return`（退回）会返回 `SYS1005` 明确错误。
3. **地域字段**：登录审计在 `audit_logs` 中记录 `ip` / `region` / `country` / `province` / `city` / `lng` / `lat` / `user_agent`；`GET /api/admin/logs/login/geo` 提供地域分布聚合，`region` 为兼容旧接口的展示串。
4. **安全边界**：
   - 登录按来源 IP 与账号双维限速退避，失败与限速均落审计。
   - 请求体上限 8MB；操作审计最多截取 4KB 请求体。
   - 数据库错误不回显细节到客户端（服务端日志记录）。
   - `X-Forwarded-For` 由反向代理覆盖，客户端无法伪造来源 IP。
5. **租户隔离**：业务数据按 `sys_tenant` 归属，接口层按用户所属租户过滤；`GET /api/admin/isolation` 可查看当前隔离配置（schema / NATS 主题 / Temporal 任务队列）。

## 7. 快速示例

```bash
# 1. 取验证码并登录（验证码为 SVG，需人工或解码）
curl -s https://techbase.opic-ai.ccoe.tech/api/auth/captcha

# 2. 登录
curl -s -X POST https://techbase.opic-ai.ccoe.tech/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"****","captcha_id":"<id>","captcha_code":"<code>"}'

# 3. 带令牌查询我的待办
curl -s https://techbase.opic-ai.ccoe.tech/api/workbench/todo \
  -H 'Authorization: Bearer <token>'

# 4. 查询登录地域分布（近 7 天）
curl -s 'https://techbase.opic-ai.ccoe.tech/api/admin/logs/login/geo?days=7' \
  -H 'Authorization: Bearer <token>'
```
