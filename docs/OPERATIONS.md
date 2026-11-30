# OPIC 技术底座 · 运维手册

> 事实源：[opic-techbase](https://gitcode.com/opic-ontology/opic-techbase) 仓库 `docs/OPERATIONS.md`。生产环境 192.168.3.200（opic-ai），入口 `https://techbase.opic-ai.ccoe.tech`。

## 1. 日常健康检查

```bash
# 存活/就绪（ready 含 DB ping，503=数据库不可达）
curl -sk https://techbase.opic-ai.ccoe.tech/health/live
curl -sk https://techbase.opic-ai.ccoe.tech/health/ready

# 容器状态
ssh root@192.168.3.200 'docker ps --format "{{.Names}} {{.Status}}" | grep techbase'
```

## 2. 监控与告警（Pigsty 栈）

| 项 | 入口 |
|---|---|
| 指标抓取 | VictoriaMetrics `:8428`（job=techbase，经 Traefik 抓 /metrics，file_sd 5s 刷新） |
| Grafana 面板 | `http://192.168.3.200:3000` →「OPIC 技术底座 · 应用监控」：up / QPS / 5xx 率 / P95 / goroutine / DB 连接池 |
| 告警规则 | vmalert `/infra/rules/techbase.yml`：应用失联(critical)、5xx 率>5%(warning)、DB 池≥16(warning) |

接入配置归档于 opic-deploy 仓 `observability/techbase/`（`install.sh` 幂等安装）。

## 3. 日志体系（三页面 + 采集）

- **操作日志**：`/api/admin/*` 写操作由 OperationAudit 中间件自动记录（action=OPERATE，请求体摘要含敏感字段脱敏）；
- **审计日志**：业务动作显式埋点（SUBMIT/APPROVE/REJECT/RETURN，覆盖 V1 审批与 Temporal 任务）；
- **登录日志**：LOGIN/LOGOUT；
- 以上落 `audit_logs` 表，管理控制台「日志审计」三视图查询。NATS 访问日志/应用 stdout 走 `docker logs opic-techbase-app`。

## 4. 数据面（Pigsty 纳管）

| 库/Schema | 用途 |
|---|---|
| opicdb.otechbase | 业务数据（19 表，goose 迁移至 v3） |
| casdoor | Casdoor 身份库 |
| temporal / temporal_visibility | Temporal 持久化（2026-10-03 迁入，旧 pgdata 目录 `/opt/opic/temporal/pgdata` 保留可回滚） |
| NATS | 无外部数据库——JetStream 文件存储 `/opt/opic/nats/data/jetstream`，随部署目录备份 |

隔离边界实时视图：管理控制台「系统工具 → 隔离信息」。

## 5. 备份与恢复

- Pigsty 自带备份（pgbackrest，Pigsty 栈纳管）覆盖全部库；
- NATS JetStream：随 `/opt/opic` 部署目录周期备份（BACKUP_DIR）；
- 应用无状态：镜像 + git 任意重建；`.env`（凭据）务必备份且勿入库。

## 6. 凭据管理（台账制）

统一在 `192.168.3.200:/opt/opic-prod/.env`（chmod 600）：ZITADEL_ADMIN_PASSWORD、ZITADEL_TECHBASE_ADMIN_PASSWORD（admin）、TEMPORAL_PG_PASSWORD 等。**口令不进 git、不进聊天记录归档**。管理员 SSO：登录名 `admin`。

## 7. 常见运维任务

```bash
# 重启应用
ssh root@192.168.3.200 'cd /opt/opic-prod/apps/techbase && set -a && source .env && set +a && \
  set -a && source /opt/opic-prod/.env && set +a && BASE_DOMAIN=opic-ai.ccoe.tech \
  TRAEFIK_ENTRYPOINT=websecure docker compose restart'
# 看实时日志
ssh root@192.168.3.200 'docker logs -f --tail 100 opic-techbase-app'
# Temporal 栈（独立 compose）
ssh root@192.168.3.200 'cd /opt/opic-prod/stacks/temporal && docker compose ps'
```

## 8. 故障速查

| 症状 | 首查 | 处置 |
|---|---|---|
| 整页打不开 | Traefik/容器状态 | `docker ps`；Traefik 面板看路由 |
| /health/ready 503 | Pigsty/haproxy :5433 | haproxy 状态、opicdb 连接 |
| 接口 401 | SSO/会话 | 重新登录；查 ZITADEL/Casdoor 可达性 |
| 接口 404 | 路由注册 | 前后端契约比对（gin 重复注册会 panic） |
| AI 助理"暂时不可用" | 模型账号 | 管理台「AI 模型配置」点测试；看 `docker logs | grep assistant` |
| 流程不流转 | Temporal | UI :8088？→ Temporal UI 容器；查 worker（techbase 内嵌）日志 |
| SQL 42601 类 | 业务空参数 | 空集合勿拼 `IN ()`（已修 todo/done，新增查询注意） |
| **打开站点跳转到陌生域名** | **本机/内网 DNS** | 见下方 §9；先确认服务器本身是否正常 |

更多历史踩坑 → [FAQ](/docs/techbase/faq)。

## 9. 内网域名解析异常（DNS 劫持）排障

**症状**：访问 `https://techbase.<domain>/` 没有进入控制台，而是跳到某个陌生域名（形如 `https://www.xxxxxxxx.my/xxxx#/?c=xxxx`）。

这类现象**绝大多数不是服务器被入侵**，而是访问链路上的 DNS 被投毒或加了重定向规则。按下面三步区分「服务器问题」与「解析问题」，整个过程只读，不改任何配置。

### 9.1 三步定位

```bash
# ① 本机（或路由器）解析到什么 IP
dscacheutil -q host -a name techbase.<domain>      # macOS
# 或 dig +short techbase.<domain>

# ② 公共 DNS 解析到什么 IP（应与生产机 IP 一致）
dig +short @223.5.5.5 techbase.<domain>
dig +short @8.8.8.8  techbase.<domain>

# ③ 绕过 DNS，强制指向真实 IP 访问（判定服务器是否正常）
curl -ks --resolve techbase.<domain>:443:<生产IP> https://techbase.<domain>/health/live
curl -ks --resolve techbase.<domain>:443:<生产IP> https://techbase.<domain>/ | head -c 200
```

### 9.2 结果判读

| ① 本机解析 | ② 公共 DNS | ③ 强制 IP 访问 | 结论 |
|---|---|---|---|
| 异常 IP | 正确 IP | 200 且内容正常 | **DNS 劫持**，服务器无恙 |
| 异常 IP | 异常 IP | 200 | 权威 DNS 记录被改（需在域名商侧处理） |
| 正确 IP | 正确 IP | 非 200 | 服务器/网关问题，走 §8 |
| 正确 IP | 正确 IP | 200 但页面被插入脚本 | 前端产物被篡改，比对 `frontend/dist` 与仓库构建 |

补充判据：

- **只劫持单个域名**：对照解析 `baidu.com`、`github.com`，若正常则说明是**定向规则或缓存投毒**，而非 DNS 全面失守。
- **证书指纹**：劫持站通常用自签证书（例如 `subject=O=redirect-cnzz` 这类广告跳转证书），而本站证书为 `CN=*.opic-ai.ccoe.tech`、签发者 `OPIC Root CA`。看到自签证书说明**对方未通过权威 DNS 校验**，劫持点在本机/内网。
- **定位劫持设备**：`scutil --dns` 看当前 DNS 服务器，`arp -an` / `ndp -an` 用 MAC 反查是哪台设备；DHCP 下发的 DNS 可用 `ipconfig getpacket en0 | grep domain_name_server` 确认。

### 9.3 立即恢复

```bash
# 方式一：hosts 固定（与仓库已有的 *.devops.ccoe.vip 条目同一做法）
sudo sh -c 'printf "192.168.3.200  techbase.opic-ai.ccoe.tech\n" >> /etc/hosts'
sudo dscacheutil -flushcache && sudo killall -HUP mDNSResponder

# 方式二：改用公共 DNS 后刷新缓存
#   系统设置 → 网络 → 详细信息 → DNS → 添加 223.5.5.5 / 119.29.29.29

# 验证
dig +short techbase.opic-ai.ccoe.tech      # 应输出 192.168.3.200
```

### 9.4 根因处置（在路由器/内网 DNS 上）

1. 检查路由器 WAN/LAN 的 DNS 设置是否被改成陌生 IP，以及是否存在「静态 DNS / 域名重定向 / hosts」条目；
2. 检查管理口令是否仍为出厂值、是否开启远程管理；
3. 升级固件，必要时恢复出厂后重新配置；
4. 同一局域网内**所有设备**都会受影响，需同步排查；长期方案是在内网 DNS 上直接固定该记录。

### 9.5 安全提醒

劫持页往往是仿冒登录页。若曾在跳转后的页面**输入过账号密码**，应立即修改密码；该行为不影响服务端，但凭据已泄露。服务端侧的会话失效手段：`UPDATE sys_user SET session_epoch = session_epoch + 1 WHERE username = '<用户>'`，可使该用户所有令牌立即失效。

