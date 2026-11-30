# opic-techbase MCP Server 使用指南

> 基线：`cmd/mcpserver`（独立进程，复用 `internal/service`）
> 设计依据：`docs/MCP-EVALUATION.md`

## 1. 服务信息

| 项 | 值 |
|---|---|
| 进程 | `cmd/mcpserver`（与主服务同镜像，`command: ["/app/mcpserver"]`） |
| 容器 | `opic-techbase-mcp` |
| 端点 | `POST /mcp`（MCP Streamable HTTP，Stateless） |
| 端口 | 9681（默认仅 LAN 可达：`http://192.168.3.200:9681/mcp`） |
| 健康检查 | `GET /health`、`GET /health/live`（免鉴权） |
| 认证 | `Authorization: Bearer <JWT>`，与主服务 REST 同一套令牌 |

## 2. 认证说明

MCP 服务**不提供自己的登录流程**，客户端必须先通过主服务取得令牌：

```bash
# 1. 主服务登录（需图形验证码）
POST https://techbase.opic-ai.ccoe.tech/api/auth/login
{"username":"admin","password":"****","captcha_id":"<id>","captcha_code":"<code>"}
→ data.token

# 2. 用该令牌调 MCP
POST http://192.168.3.200:9681/mcp
Authorization: Bearer <token>
Content-Type: application/json
Accept: application/json, text/event-stream
```

令牌口径与 REST 完全一致：12 小时有效；吊销（`token.Revoked`）、账号禁用、`session_epoch` 变更都会立即失效。
**提升 `sys_user.session_epoch` 即可一键吊销某个用户的所有 Agent 凭证。**

## 3. 工具清单

### 3.1 只读工具（T0）

| 工具 | 权限 | 说明 |
|---|---|---|
| `list_my_todo` | 登录 | 我的流程待办 |
| `list_my_done` | 登录 | 我的已办 |
| `list_my_requested` | 登录 | 我发起的流程运行 |
| `get_dashboard_stats` | 登录 | 运营态势总览 |
| `search_knowledge` | 登录 | 知识库检索 |
| `list_online_users` | `system:manage` | 在线用户（含 IP/地域） |
| `query_login_logs` | `system:manage` | 登录日志（可按用户名/IP 过滤） |
| `get_login_geo_distribution` | `system:manage` | 登录地域分布 |
| `query_operation_logs` | `system:manage` | 操作日志 |
| `list_tenants` | `system:manage` | 租户列表 |
| `list_users` | `system:manage` | 用户列表 |
| `get_monitor_overview` | `system:manage` | 运维监控总览 |
| `list_alert_events` | `system:manage` | 告警事件 |
| `list_cs_tickets` | `system:manage` | 客服工单 |
| `get_ai_usage` | `system:manage` | AI 用量报表 |
| `list_flow_runs` | `system:manage` | 流程运行实例 |
| `list_flow_tasks` | `system:manage` | 流程人工任务 |

### 3.2 动作工具（T1）

| 工具 | 权限 | 说明 |
|---|---|---|
| `approve_flow_task` | 任务归属 | 审批通过（发 Temporal Signal） |
| `reject_flow_task` | 任务归属 | 审批驳回（发 Temporal Signal） |
| `start_flow_run` | `system:manage` | 发起已发布的 Temporal 流程 |

所有 T1 调用都会写审计，action 形如 `MCP:approve_flow_task`，便于与人工操作区分。

## 4. 客户端配置示例

### Claude Desktop / 通用 Streamable HTTP 客户端

```json
{
  "mcpServers": {
    "opic-techbase": {
      "type": "http",
      "url": "http://192.168.3.200:9681/mcp",
      "headers": {
        "Authorization": "Bearer <token>"
      }
    }
  }
}
```

### curl 手动调用

```bash
# 列出工具
curl -X POST http://192.168.3.200:9681/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'

# 调用工具(参数可省略,未传的走默认)
curl -X POST http://192.168.3.200:9681/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_my_todo","arguments":{}}}'
```

## 5. 返回格式

成功时返回 `structuredContent`（结构化对象）与 `content`（同内容 JSON 文本）两份，便于不同客户端解析。
失败时 `isError: true`，`content[0].text` 为中文错误说明，**不会泄露 SQL / 驱动 / 连接串等内部细节**。

列表类工具统一返回 `{ "total": n, "items": [...] }`。**任务类工具的 `items` 带 `id` 字段**，
可直接作为 `approve_flow_task` / `reject_flow_task` 的 `task_id` 使用。

典型 Agent 调用链：

```
list_flow_tasks(status="TODO")  →  items[0].id
    ↓
approve_flow_task(task_id=items[0].id, comment="同意")
```

## 6. 安全约定

1. **越权即拒**：每个工具声明所需权限码，执行前校验，不满足直接返回「权限不足：需要 xxx」，不触达业务层。
2. **失败不审计**：只有执行成功的 T1 调用才落审计。
3. **输出收敛**：不回吐原始 DB 行，只返回受控字段；字符串统一截断（默认 64～400 字符），
   既控制 token 占用，也降低 prompt 注入面。
4. **工具描述固定**：下发给客户端的 instructions 是固定文案，绝不回显用户可控内容。
5. **默认不对外**：9681 仅 LAN 可达；需要外网访问时再评估是否加 Traefik 路由与额外鉴权。
6. **入参白名单**：分页/天数等参数在服务端二次夹取（如 `days` 只接受 7/14/30），不透传任意值。

## 7. 部署与运维

```bash
# 部署(镜像内含 techbase 与 mcpserver 两个二进制)
make deploy-prod

# 查看 MCP 容器
ssh root@192.168.3.200 "docker ps --format '{{.Names}}\t{{.Status}}' | grep mcp"

# 查看日志
ssh root@192.168.3.200 "docker logs --tail 100 \$(docker ps -q -f name=opic-techbase-mcp)"
```

修改 `MCP_PORT` 可改监听端口（默认 9681，避免与主服务 9680 冲突）。
