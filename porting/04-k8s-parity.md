# K8s / 机器管理能力对等台账（parity）

参照基准：`https://k8smanager.opic-dev.ccoe.tech/`（镜像 `k8smanager-reference:1b6a1d8`，
源码 `liuhaixiao837-collab/k8smanager@1b6a1d8`）。
对等目标：`https://techbase.opic-dev.ccoe.tech/`（`Project-Opic/opic-k8smanager`）。

口径：**按语义对等，不按路径逐字对照。** 上游用 DRF ViewSet 的复数资源名，移植侧沿用
底座 `/api/v1` 的既有命名（例如上游 `k8s/config/versions` ↔ 移植侧 `version-baselines`），
两者视为同一能力项。判定「已有」需要满足：接口可达 + 落库字段语义一致 + 前端有入口。

## 一、总览

| # | 能力域 | 上游 app | 上游路由 | 移植侧状态 | 批次 |
|---|---|---|---|---|---|
| 1 | 机器台账 | `k8s_machine` | `machines/servers`（CRUD + summary/usage/assign/unassign/test） | **缺** | B1 |
| 2 | 机器水位 | `k8s_machine.MachineMetric` | `machines/servers/usage/` | **缺** | B1 |
| 3 | 机器 SSH 终端 | `k8s_machine.consumers` | `ws/machines/<id>/ssh/` | **缺** | B4 |
| 4 | 集群接入 | `k8s_cluster` | `k8s/clusters` | 已有（11 条） | — |
| 5 | 集群健康检测 | `k8s_cluster` | `k8s/cluster-health-checks` | 已有 | — |
| 6 | 版本/OS 基线 | `k8s_config` | `k8s/config/versions`、`k8s/config/systems` | 已有（`version-baselines`、`os-systems`） | — |
| 7 | 部署选项 | `k8s_config` | `k8s/deploy-options/` | 已有 | — |
| 8 | 部署任务编排 | `k8s_deployment` | `k8s/deployments` | **缺**（2270 行，含 kubeasz 执行器） | B4 |
| 9 | 资源浏览 | `k8s_resource` | `k8s/resources/<resource>/` | **缺**（9 类资源 + 分页/过滤/事件附加） | B2 |
| 10 | 资源动作 | `k8s_resource` | `k8s/actions/<action>/` | **缺**（cordon/drain/scale/restart/trigger/suspend/reveal/delete） | B2 |
| 11 | 单对象读改删 | `k8s_resource` | `k8s/resources/<resource>/item/` | **缺** | B2 |
| 12 | 命名空间授权 | `k8s_resource` | `k8s/namespace-policies` | **缺** | B3 |
| 13 | 总览大盘 | `k8s_resource` | `k8s/dashboard/` | **缺** | B3 |
| 14 | 资源统计 | `k8s_observability` | `k8s/statistics/` | **缺** | B3 |
| 15 | Pod 日志 | `k8s_observability` | `k8s/logs/pods/` | **缺** | B2 |
| 16 | 主机水位（按集群） | `k8s_observability` | `k8s/host-usage/` | **缺** | B3 |
| 17 | 操作审计 | `k8s_audit` | `k8s/audits/operations` | **缺** | B3 |
| 18 | Secret 访问审计 | `k8s_audit` | `k8s/audits/secrets` | **缺** | B3 |
| 19 | Helm 发布 | `k8s_platform` | `k8s/platform/helm/releases/` | **缺** | B3 |
| 20 | Pod 终端（exec） | `k8s_platform.consumers` | `ws/k8s/.../exec/` | **缺** | B4 |
| 21 | Pod 日志流 | `k8s_platform.consumers` | `ws/k8s/.../logs/` | **缺** | B4 |

## 二、批次定义与依赖

- **B1 机器管理**：无外部依赖，纯 SSH + DB。是 B4 部署向导 `NodePickerModal` 的前置
  （向导从机器台账选节点并 `assign` 角色）。
- **B2 资源浏览**：唯一外部依赖是 **Kubernetes API 客户端**。移植侧已有 `probe.go`
  的裸 HTTP 实现对账（不引 SDK），但 `exec`/`logs -f` 需要协议级支持，故本批次引入
  `k8s.io/client-go v0.36.2`（离线可用：模块缓存已含 zip，`x/net`、`x/term`、`x/oauth2`
  以缓存内更高版本覆盖即可，`GOPROXY=off` 可构建）。
- **B3 治理域**：只依赖 B2 产出的审计写入点；Helm 走 `helm` 二进制 + Secret 解码，
  集群内无 helm 时降级为空列表（同上游 `_is_transient_k8s_error` 口径）。
- **B4 编排与终端**：部署任务是最大单体（上游 2270 行），终端需要 WebSocket。
  **环境限制**：本机模块缓存无 `gorilla/websocket`，`proxy.golang.org` 返回 502 无法拉取，
  故 WebSocket 采用**自实现最小 RFC 6455 服务端**（handshake + 帧编解码 + ping/pong），
  不引入新依赖。

## 三、口径差异（需登记到 02-differences.md）

| 编号 | 上游 | 移植侧 | 处理 |
|---|---|---|---|
| P01 | SSH 密码 SM4 加密（`data_security.sm4`） | 复用 `SecretCipher`（Fernet，AES-128-CBC+HMAC） | 等价安全强度，密文格式不同；C001 已有同类登记 |
| P02 | `Machine.roles` 为 JSONField | PG `JSONB` | 语义一致 |
| P03 | DRF 分页 `page_size` 默认 10 | 底座 `size` 默认 10 | 参数名差异，前端各自适配 |
| P04 | `machine.cluster_name` 存集群 slug | 同 | 展示名由 `cluster_display_name` 解析 |
| P05 | 审计写 `platform_logs.AuditLog` | 写底座审计表（`OperationAudit` 中间件同源） | 批次三统一 |

## 四、实施进度（2026-12-02）

| 批次 | 状态 | 镜像 tag | 现网验证 |
|---|---|---|---|
| B1 机器管理 | **已交付** | `69a463f-m1` | 6 台基线数据已灌入；`machines/servers` 列表/summary 200+SUC0000；SSH 检测与水位采集服务层落地 |
| B2 资源浏览 | **已交付** | `69a463f-b2` | 9 类资源路由可达；namespace-options/pods 返回业务错误而非 404（现网无 kubeconfig 凭据，符合预期）；迁移版本 15 |

### B1 实测修正

- `intOf` 原未覆盖 `int32`，PG `INTEGER`（`ssh_port`）经 pgx 读出后变 0；已补 `int32/int16` 分支并加回归测试。
- 参照侧 SSH 密码为 SM4 密文，无法直接解密复用；导入时只迁台账字段与检测结论，密码留空（前端显示「未托管密码」）。

### B2 实现口径变更（登记 P06）

| 编号 | 台账原计划 | 实际实现 | 理由 |
|---|---|---|---|
| P06 | 引入 `k8s.io/client-go v0.36.2` | 复用 `probe.go` 的 kubeconfig/TLS 接缝，走通用 REST | 资源浏览只需 list/get/patch/delete；离线构建不引新依赖，镜像体积与攻击面更小。exec/logs 流仍按 B4 单独处理 |

新增差分语料与行为测试：`internal/service/k8s/resource_test.go`（YAML 摘要字段剔除、三条件过滤、字节格式化、路径注入防护、条件摊平）。其中
路径注入测试抓到 core/v1 资源缺 `/api/v1` 前缀的真实缺陷，已修复。

### B3 / B4 交付（2026-12-02）

| 批次 | 状态 | 镜像 tag | 覆盖项 |
|---|---|---|---|
| B3 治理域 | **已交付** | `69a463f-b3` | 大盘、统计快照、集群水位、命名空间授权、操作/Secret 审计、Helm 发布（12-14、16-19） |
| B4 编排与终端 | **已交付** | 见下 | 部署任务状态机（含模拟/真实两种执行模式）、机器 SSH 终端、Pod exec 终端（8、20、21） |

新增文件：

- `migrations/000015_k8s_audit.sql`、`000016_k8s_deployment.sql`
- `internal/service/k8s/{audit,governance,deployment,resource_client,resource}.go`
- `internal/api/k8s/{resource,governance,deployment,terminal}.go`
- `frontend/src/pages/k8s/{ResourceList,Governance,DeploymentList,MachineTerminal,PodTerminal}.tsx`

#### 口径差异补充登记

| 编号 | 上游 | 移植侧 | 理由 |
|---|---|---|---|
| P07 | Pod exec 走 Kubernetes SPDY 协议 | 在集群节点上执行 `kubectl exec -it`，SSH 流桥接 WebSocket | 本地模块缓存无 SPDY 客户端且外网不可达；要求节点已托管 SSH 密码且装有 kubectl |
| P08 | Channels / `gorilla-websocket` 终端 | 自实现最小 RFC 6455（握手、掩码帧、ping/pong、close） | 无新依赖，二进制不膨胀；仅文本帧，满足终端需求 |
| P09 | 部署由 Django Celery worker 排队 | Go goroutine 异步执行，状态与日志落 PG | 底座已有 Temporal 但 K8s 域沿用轻量执行器；`simulated` 为默认模式，避免误操作真实机器 |
| P10 | `K8sDeployment` 全字段快照 | 精简为 spec/request_snapshot JSONB | 保留编译内核所需的全部字段，其余审计字段由底座审计表承载 |

新增行为测试：`resource_test.go`、`deployment_test.go`。路径注入测试抓到 core/v1 资源缺 `/api/v1` 前缀的真实缺陷并修复。

#### 最终交付镜像与现网验证（2026-12-02 08:56）

| 组件 | 最终 tag | digest |
|---|---|---|
| 后端 | `opic-k8smanager:69a463f-b4fix3`（同时 `:latest`） | `sha256:ead54d8a…` |
| 前端 | `opic-k8smanager-frontend:69a463f-b4`（同时 `:latest`） | `sha256:6a3aeb42…` |

现网 `https://techbase.opic-dev.ccoe.tech` 实测（迁移版本 16）：

- 页面：`/`、`/k8s/clusters`、`/k8s/baselines`、`/k8s/resources`、`/k8s/governance`、
  `/k8s/deployments`、`/machines/servers` 全部 200。
- 接口：机器台账列表/summary、资源浏览 9 类、namespace-options、dashboard/statistics/host-usage、
  namespace-policies、两类审计、Helm releases、部署任务 CRUD/start/cancel/retry/dry-run 均返回
  业务码而非 404。无集群或无凭据时返回 `SYS9001` 中文提示，符合上游「先接入集群」的前置约束。
- 端到端状态机：任务 1 从 `draft → queued → validating → failed` 完整流转，
  事件 4 条、日志 4 条齐备；失败原因是参照机器 `192.168.10.2:22` 不可达（示例数据，预期行为）。
- WebSocket：`GET /api/v1/machines/servers/:id/ssh` 经 `--http1.1` 升级返回 **101**，
  `Sec-Websocket-Accept` 与 RFC 6455 计算值一致；未托管密码的机器给出明确提示。
- 注意：HTTP/2 下 `Upgrade` 头被规范化丢弃，必须用 HTTP/1.1 建连（浏览器原生 WebSocket 自动使用 1.1，不受影响）。

#### 端到端验证发现并修复的缺陷

| 缺陷 | 根因 | 修复 | 回归测试 |
|---|---|---|---|
| 创建任务报 `INSERT has more expressions than target columns` | SQL 占位符 `$8` 未绑定，且 status/execution_mode 实参与占位符错位 | 重排 VALUES，改用 `$1-$7` | 端到端复测 |
| `machine_id` / `created_at` 静默读成零值 | pgx 把无别名的 `COALESCE(...)` 映射成列名 `coalesce` | 全部 COALESCE 补 `AS <列名>`（涉及 5 个文件 29 处） | `TestCoalesceColumnsHaveAliases` |
| 草稿任务无法启动 | `nonTerminalDeployment[draft]` 被误判为「重复启动」 | 仅 validating/queued/running 拒绝启动 | `TestDeploymentStartEligibility` |
| 端口读成 0 | `intOf` 未覆盖 pgx 的 `int32` | 补 `int32/int16` 分支 | 端到端复测 |

以上缺陷均为「编译通过 + 单元测试通过」无法发现的跨层问题，靠现网端到端验证才暴露。

## 五、浏览器对比复核与全量补齐（2026-12-02 09:30）

用浏览器（Chromium 无头，真实登录态）逐页对照 `k8smanager.opic-dev.ccoe.tech`，
不是仅按源码路由推断。采集方式：参照站 admin/admin123 登录；移植站注入有效 `cp_token`；
两站各展开全部分组后抓菜单锚点、按钮、表头与正文。

### 对照结论（补齐前 → 补齐后）

| 维度 | 参照站 | 移植站补齐前 | 移植站补齐后 |
|---|---|---|---|
| 一级导航 | 总览 / K8s管理 / 机器管理 | 客户/审批/机器台账/K8s运维（5 个聚合页） | 总览 / K8s管理 / 机器管理 |
| K8s 叶子页 | 17 个 | 5 个聚合页 | **17 个独立页，路径逐字对齐** |
| 机器页 | 机器列表（6 台、汇总卡、SSH/检测/编辑/删除） | 机器台账（字段与操作已等价） | 机器列表，口径对齐 |
| 授权规则字段 | 范围/名称/集群/Namespace/资源类型/动作/用户·部门·角色/有效期/状态 | 仅名称/集群/命名空间/用户/权限/备注 | **全字段落地**（迁移 17） |
| 统计页 | 导出 / 刷新快照 | 只在治理中心 tab 有展示 | 独立页 + 导出 + 快照刷新接口 |
| 审计页 | 操作审计 / Secret 访问双 tab + 导出 + 详情 | 单下拉 + 无导出 | 双 tab + 导出 + 详情抽屉 |
| 任务中心 | 类型/状态过滤、删除选中、耗时/阶段列 | 部署任务页，无批量删除 | 独立任务中心 + 批量删除 + 参照列 |
| 集群行操作 | 详情/连接测试/同步/检测历史/证书/禁用/删除 | 平铺按钮 | 更多操作下拉，逐项对齐 |

### 浏览器复核结果

- 18 个页面全部可达，无 404、无 JS 运行时错误（`JS_ERRORS []`）。
- 菜单锚点与参照站逐项一致：总览、集群接入、任务中心、节点管理、命名空间、Namespace 授权、
  部署基线、工作负载、Pod 管理、镜像管理、服务与入口、配置与密钥、存储管理、Helm 管理、
  事件中心、资源统计、操作审计、机器列表。
- 表头逐页核对：节点(IP/Runtime/Kubelet)、Pod(IP/重启/所在节点)、镜像(节点/大小/别名数)、
  事件(原因/对象/消息/次数)、Helm(Chart/Revision/App版本) 等均与参照一致。
- 新增后端接口现网验证：快照刷新在无 kubeconfig 时返回业务码 `SYS9001`（前置约束）；
  策略全字段写入/回读成功；批量删除对不存在 ID 返回 `skipped` 而非 500。
- 导入参照站 2 个集群、6 台机器作为对比基线；SM4 加密的 kubeconfig 不可解，故凭据留空，
  资源类页面按预期提示「集群未配置 kubeconfig」，这与参照站「先接入集群」的前置条件一致。

### 新增文件（前端）

- `pages/k8s/{K8sResourcePage,Dashboard,TaskCenter,DeploymentDetail,NamespaceAuthz,Helm,Statistics,Audit}.tsx`
- `api/k8s/{governance,deployment,cluster}.ts` 扩展策略全字段、批量删除、快照刷新、检测历史

### 差异登记补充

| 编号 | 说明 |
|---|---|
| P11 | 总览页「运维操作趋势」由操作审计表按天聚合（最近 7 天），未新增专用时序表；口径与参照「最近 7 天次数」一致 |
| P12 | 资源新增统一走 YAML/JSON 清单输入，参照站为分资源表单；底层同为 K8s API create，字段能力等价但交互形式不同 |
| P13 | 快照刷新接口在无 kubeconfig 时返回业务错误而不生成空快照，避免把失败伪装成成功快照 |

## 六、现网报错 `[SYS9001] unexpected end of JSON input` 修复（2026-12-02 10:50）

### 现象与定位

用户报告配置与密钥、Helm 管理、资源统计三页报 `[SYS9001] unexpected end of JSON input`。
现网复现：`/api/v1/k8s/resources/configs?cluster=3`、`/platform/helm/releases?cluster=3`、
`/statistics?cluster=3` 三条接口均返回该错误，其余资源类型正常。

根因：三页都读取 K8s Secret 列表（Helm release 存于 `sh.helm.release.v1.*` Secret，
统计复用 configs 资源）。集群 cic3fs 的 `/api/v1/secrets` 响应约 **8.5 MiB**，
而 `internal/service/k8s/resource_client.go` 的 `io.LimitReader(resp.Body, 8<<20)`
把响应截断在 JSON 中间，`json.Unmarshal` 报 `unexpected end of JSON input`，
经统一响应包装为 `SYS9001`。

### 修复

| 位置 | 改动 |
|---|---|
| `internal/service/k8s/resource_client.go` | 响应体上限 8 MiB → **128 MiB**；请求超时 10s → 20s；读到上限+1 字节时显式报「响应超过上限」，不再产生含糊的 JSON 截断错误 |
| `internal/service/k8s/probe.go` | 集群探测 `/version`、`/api/v1/nodes` 读取上限同步改为 128 MiB（大集群节点列表同理） |
| `internal/service/k8s/resource_client_body_test.go` | 新增 9 MiB Secret 列表回归测试，防止再次被上限截断 |

### 现网验证

- 镜像：后端 `opic-k8smanager:69a463f-bodylimit1`（同时 `:latest`，
  digest `sha256:2436cd0b…`），私有仓库 `registry.opic-dev.ccoe.tech/opic/`；
  前端沿用 `opic-k8smanager-frontend:69a463f-full2`。迁移版本仍为 17。
- API：配置与密钥 `count=531`、Helm `count=29`、资源统计返回完整分布数据、
  快照刷新 `SUC0000`（`generated_at=2026-12-02 02:48:59`）。
- 浏览器复核（`/tmp/browser-compare/verify-bodylimit.js`）：三页分别渲染 10 / 20 / 21 行，
  无告警条、无 JS 错误，页面正文含真实数据。
