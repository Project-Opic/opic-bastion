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
| P07 | Pod exec 走 Kubernetes SPDY 协议 | 已在 2026-12-03 改为 kubeconfig 直连 WebSocket exec（`v4.channel.k8s.io`），与参照站同口径；不再要求节点托管 SSH 密码（详见下方「Pod exec 直连化」） | 早期因本地模块缓存无 SPDY 客户端退化为 SSH 跳板；K8s ≥1.20 的 exec 子资源支持 WebSocket，用标准库自研最小客户端即可绕开 SPDY 依赖 |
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

## 七、界面交互体验对齐（2026-12-02 14:40）

用浏览器逐页登录参照站与移植站，采集按钮 class、更多操作子菜单、弹窗字段与表单控件
（`/tmp/browser-compare/ux-deep-ref.txt`），对照移植站现状后补齐。

### 交互差异与补齐

| 维度 | 参照站 | 补齐前 | 补齐后 |
|---|---|---|---|
| 行操作 | `icon-button k8s-action-trigger` 更多操作图标 + 浮动子菜单 | 平铺的 link 文字按钮 | 统一 `K8sActionMenu`：34×34 图标按钮 + 带图标下拉菜单，危险项红色 |
| 资源页菜单 | 详情 / YAML / 进入容器 / 查看日志 / 编辑 / 调度·驱逐 / 扩缩容·重启 / 查看 Secret / 删除 | 平铺按钮，无 YAML、无批量 | 全量菜单 + 勾选列 + 批量删除/批量重启 + 操作结果表 |
| 详情弹窗 | 资源类型/命名空间/状态/创建时间四宫格 + Labels/Annotations/Conditions/关联事件/运行详情/YAML 摘要 | Drawer 里三块 JSON | `K8sDetailModal` 分节复刻 |
| 查看日志 | 行数 / 容器 / 关键词 / 上次运行日志 + 查询 / 刷新日志 | 只有纯文本 Modal | `PodLogModal` 全筛选控件 |
| 进入 Pod | 确认弹窗（写审计）→ 容器选择 → 终端 | 直接弹终端 | `PodExecDialog`：确认 → 前置检查 → 容器选择 + 终端 |
| 新增资源 | 分资源类型表单 + 键值编辑器（数据/Labels/Annotations） | JSON 文本域 | 结构化表单覆盖 Namespace/ConfigMap/Secret/Service/Ingress/PVC/StorageClass，其他类型仍支持 JSON |
| Helm 管理 | 详情 / 编辑 / 删除子菜单 + Chart 引用/复用 Values/Values YAML 表单 | 更新/卸载平铺按钮 | 子菜单 + 详情弹窗 + 参照字段表单 |
| 集群/机器页 | 更多操作子菜单（含 SSH 登录、连接测试、检测历史等） | 混合平铺按钮 | 统一图标子菜单，按钮主色/圆角/高度对齐参照站 |

新增公共组件：`components/k8s/{K8sActionMenu,KeyValueEditor,K8sDetailModal,PodLogModal,PodExecDialog}.tsx`；
样式 `styles/k8s-ux.css`（仅作用于带 `.k8s-ux` 的页面，避免污染工作台其他模块）。

### 后端配合修复

- Pod exec 原挂在 `authed` 组，浏览器 WebSocket 无法携带 Authorization 头；
  改由 `RegisterTerminalRoutes` 注册并挂 `WSQueryToken()`，支持 `?token=` 注入。
- 新增 `GET /k8s/pods/exec/preflight`：打开终端前返回节点/密码是否具备及具体原因，
  避免 WebSocket 握手 400 只在控制台报笼统错误。
- `PodExecTarget` 的 SQL 去掉 `$1` 占位符（GORM Raw 在 `::jsonb` 转换旁误判占位符，
  报 `expected 1 arguments, got 0`），改为已解析 int64 内联。

### 现网验证

- 镜像：后端 `opic-k8smanager:69a463f-ux4`、前端 `opic-k8smanager-frontend:69a463f-ux2`，
  均推送私有仓库并切换现网；迁移版本仍为 17。
- 浏览器复核（`/tmp/browser-compare/verify-ux.js`）：
  Pod 菜单 `["详情","YAML","进入容器","查看日志","编辑","删除"]`；
  日志弹窗含四项筛选且读到 34.5k 字符日志；
  进入容器经前置检查后在确认弹窗明确提示「集群节点未托管 SSH 密码，无法打开 Pod 终端」；
  配置/Helm/集群/机器菜单项与参照站一致；`ERRORS []`。
- 已知限制：集群 cic3fs 的机器台账未托管 SSH 密码，Pod exec 终端在当前环境无法真正连入；
  补齐凭据后即可使用（参照站同样依赖节点可达性）。

## 八、部署基线模块交互对齐（2026-12-02 15:30）

参照站 `/k8s/config`（菜单名「部署基线」，源码 `K8sConfigPage.vue` + `config/{api,types}`）是
「左侧配置分类 + 右侧配置列表」的主从结构，不是简单的 Tabs + 表格。原移植页用 Tabs 平铺两张表，
编辑弹窗只有一个操作系统的 ID 输入框，缺少分类计数、上下文说明、搜索分页、状态徽标与分组复选。

### 结构与交互逐项对齐

| 维度 | 参照站 | 补齐前 | 补齐后 |
|---|---|---|---|
| 页面骨架 | 左侧 224px 分类栏（可折叠至 56px）+ 右侧治理卡片 | Tabs 两个页签 | 同左：分类栏 + 卡片，折叠按钮带 Tooltip |
| 分类栏 | 「配置分类 / 共 2 类」，当前项高亮并显示条数 | 无 | 计数徽标 + 左侧蓝色指示条 + hover 底色 |
| 上下文头 | Wrench 图标 + 分类名 + 描述 + 「共 N 项 / 本页启用 N 项」 | 无 | 图标 + 标题 + 描述 + 两个统计胶囊 |
| 工具栏 | 新增配置 / 搜索框（回车查询）/ 查询 / 刷新 / 1.6s 反馈文案 | 单一「新增」按钮 | 同左；中文按钮关闭 antd 自动插空格 |
| 表格 | 序号 / 主副标题两列 / 排序 / 状态徽标 / 更新时间 / 编辑·删除 | ID / 版本 / 支持系统 / 排序 / 启用开关 | 同左；主标题加粗、副标题为 kubeasz 版本或系统版本号 |
| 行操作 | 编辑（浅蓝描边）+ 删除（红底白字） | 默认 small 按钮 + Popconfirm | 同左；删除走二次确认弹窗，文案带配置名 |
| 分页 | 「每页 10 条，显示 1-4 / 共 4 条」+ 翻页/跳转 | 无分页，一次拉 200 条 | 同左；antd Pagination + showQuickJumper |
| 版本编辑 | 两列字段 + 支持的操作系统分组卡片（按 os_type 分组、多选、全选可用/清空、停用项禁用） | 「支持系统 ID」逗号分隔输入框 | 同左：12 个系统分组、24 个版本芯片、已选 n/24 |
| 系统编辑 | 类型 / 版本 / 说明链接 + 状态 / 排序 / 备注 | 只有类型、版本、链接 | 同左，状态与排序、备注整行 |
| 校验反馈 | 缺字段时顶部反馈文案，不静默 | 无 | 同左：`请填写 Kubernetes 版本和 kubeasz 版本` |

新增 `styles/k8s-baseline.css`（仅作用于 `.k8s-baseline`），页面重写为
`pages/k8s/BaselineList.tsx`，沿用 `styles/k8s-ux.css` 的按钮与表格基线。

### 后端补齐

- `VersionList/OSList` 新增 `q` 关键字：分别匹配 Kubernetes 版本 + kubeasz 版本 + 备注、
  操作系统类型 + 版本 + 备注；`PageOf` 兼容参照站的 `page_size` 参数写法。
- 列表补 `created_at` / `updated_at`，表格可展示更新时间。
- 修复派生字段类型：pgx 对 `bigint[]` 返回 PG 文本形式（`{2,3}`）、对 `jsonb` 返回 JSON 字符串，
  导致 `supported_system_ids` / `supported_systems` 被序列化成字符串，前端拿不到数组。
  新增 `int64SliceOf` / `jsonArrayOf` / `normalizeVersionRow` 统一归一化，
  并修正 `BuildDeployOptions` 用字符串数组解析（此前部署向导的版本兼容系统被整体清空）。
  回归测试：`TestInt64SliceOfPGTextForm`、`TestNormalizeVersionRowDecodesJSONText`。
- 新增迁移 `000018_k8s_baseline_seed.sql`：按参照站 fixtures 灌入 24 个操作系统与
  4 组版本映射（1.33/3.6.7、1.34/3.6.8、1.35/3.6.10、1.36/3.7.0）及兼容关系
  （1.33-1.35 各 10 个系统，1.36 为 13 个），幂等写入。此前 techbase 基线表为空，
  部署向导无任何可选版本。

### 现网验证（`/tmp/browser-compare/verify-baseline.js`、`verify-baseline-flow.js`）

- 列表：4 条版本映射，表头 `序号 / Kubernetes 版本 / kubeasz 版本 / 排序 / 状态 / 更新时间 / 操作`，
  行操作样式 `编辑 rgb(29,78,216)/rgb(239,246,255)`、`删除 #fff/#dc2626`，与参照站一致。
- 弹窗：12 个系统分组、24 个版本芯片、「已选择 0 / 24」；全选可用后 24/24；
  编辑 1.36 回填 13/24 与参照站一致。
- 系统分类：24 条、3 页；搜索 `Debian` 命中 2 条并回到第 1 页。
- 写闭环：新增 1.99/9.9.9（选 2 个系统）→ 统计 5 项 → 编辑为停用 + 排序 99（徽标转灰）
  → 删除确认 → 恢复 4 项；必填校验提示文案正确；折叠后分类栏 56px；`ERRORS []`。
- 镜像：后端 `opic-k8smanager:69a463f-baseline3`、前端
  `opic-k8smanager-frontend:69a463f-baseline3`，迁移版本 18。

## 九、Pod exec 直连化（2026-12-03 15:50）：修复「集群节点未托管 SSH 密码」

### 问题与定性

现网 `/k8s/pods` 点「进入容器」报「集群节点未托管 SSH 密码，无法打开 Pod 终端」。
这不是随机故障，而是 P07 遗留的实现路径缺陷：Go 侧经 SSH 跳板（在机器台账选节点 →
SSH 登录 → `kubectl exec -it`）强依赖节点托管密码；参照站用 kubeconfig 直连 exec
子资源（`connect_get_namespaced_pod_exec`），不依赖节点密码。现网 6 台台账节点
`encrypted_password` 全空、`cluster_name` 全空，且 cic3fs 集群 slug 为空串，
JOIN `c.slug = m.cluster_name AND c.id=3` 的 `''=''` 命中无密码节点触发报错。

### 修复方案（方案 A：kubeconfig 直连）

- 新增 `internal/service/k8s/exec_client.go`：自研最小 RFC6455 **客户端**（握手、掩码帧、
  分片重组、ping/pong、关闭帧），用 kubeconfig 的 CA/客户端证书/`tls-server-name` 建 mTLS，
  直连 API Server 的 `exec` 子资源，子协议 `v4.channel.k8s.io`。
  channel 语义：0=stdin、1=stdout、2=stderr、3=status(JSON `status:Success` 正常结束)、4=resize。
  复用 `newK8sConnInfo` 统一 REST/WS 两条路径的 server/token/TLS 口径（从 `newK8sRESTForCluster`
  抽出）。
- `internal/api/k8s/terminal.go` 的 `PodExec` 改为：先 `DialPodExec` 握手（失败用普通 JSON 返回
  具体原因），成功后升级浏览器 WS，双向桥接 stdout/stderr/status 与 stdin/resize；
  `PodExecPreflight` 改为校验集群启用 + kubeconfig 有效，不再查机器密码。
- 单元测试 `exec_client_test.go` 9 项：客户端帧掩码、服务端帧解掩码、ping→pong、
  分片重组、握手 Accept/子协议校验（含失败分支）、status 判定、stdin/resize 帧。
  `go build ./...` 与 `go test ./...` 全通过。

### 可行性探针（HA-INFRA 节点，不回显凭据）

- 集群 3 cic3fs 已托管 kubeconfig（凭据表 8312 字符，mTLS 客户端证书），
  API Server `https://55.122.12.79:6443` TCP 可达，`/version` 返回 K8s **v1.35.4**。
- 对 `exec` 子资源发 WebSocket 升级请求：`HTTP/1.1 101 Switching Protocols` +
  `Sec-WebSocket-Protocol: v4.channel.k8s.io`，并收到 exec 通道首帧——协议可用。

### 方案 B（机器管理 SSH 登录）

机器台账 SSH 登录保持 SSH 直连路径（`MachineSSH` → `SSHCredentialsForMachine`），
补齐台账节点的加密 SSH 密码即可使用，与方案 A 的 Pod exec 路径相互独立。

## 十、终端交互真终端化（2026-12-03 16:40）：从日志框改为 xterm.js

### 问题定性
"进入容器/SSH 登录"此前是 `div 累加字符串 + <Input> 整行发送`，不是终端模拟器：
PTY 的 ANSI/光标/`\r` 覆盖不被解释；按键不逐字节进 PTY，bash readline 的方向键、
退格、Tab、Ctrl、历史全失效；输入回显重复；尺寸不协商。参照站两个终端组件
（`K8sPodTerminal.vue`、`MachineSshTerminal.vue`）本来就用 `@xterm/xterm` +
`@xterm/addon-fit`，属移植时的实现降级，不是技术限制。

### 实现
- 前端新增 `components/k8s/useXtermTerminal.ts` 共享 hook + `styles/k8s-terminal.css`：
  - 输出攒到 requestAnimationFrame 一次性 `term.write(Uint8Array)`，攒够 64KiB 立即写；
  - 等 `document.fonts.ready` 再建终端并 fit；只用默认 DOM 渲染器，不挂 WebGL；
  - `fitAddon.proposeDimensions()` 只在行列真变化时 `term.resize` 并上报，节流 250ms；
  - `term.onData` 原字节转发，不做本地回显/按键翻译；宿主 0×0 时不 fit。
- `PodTerminal.tsx`、`MachineTerminal.tsx` 改为真终端（保留弹窗、容器选择与断开按钮），
  `package.json` 加 `@xterm/xterm@^6.0.0`、`@xterm/addon-fit@^0.11.0`，lockfile 已更新。
- 后端 `terminal.go`：`writeTerminal` 统一发二进制帧（0x2），避免 PTY 非 UTF-8 字节
  被浏览器按 UTF-8 替换；`MachineSSH` 从 query 读 `cols/rows` 建 PTY，输入循环识别
  `{"type":"resize","cols":N,"rows":M}` → `session.WindowChange(rows, cols)`；
  PodExec 的 resize 分支同步加 `type` 判别，避免终端里输入 JSON 被误判为控制消息。
- 测试：`internal/api/k8s/terminal_test.go` 2 项（二进制帧 opcode/长度编码、非 UTF-8
  字节原样透传）；`go build ./...` 与 `go test ./...` 全通过；`npm run build` 通过。

## 十一、Pod 终端上箭头历史修复（2026-12-03 17:00）：交互式 shell 口径

### 问题定性
真终端化后 SSH 正常、Pod 不按上箭头调历史。浏览器实测：输入命令后 `clear`，
按 ArrowUp 屏幕出现字面量 `^[[A`，即按键字节已到对端但没有行编辑程序解释。
根因在 `dialPodExec` 启动的是裸 `/bin/sh`（该 Pod 中 `/bin/sh -> dash`，
`/bin/bash` 存在），dash 无 readline/history；SSH 走 `session.Shell()` 登录 shell，
天然交互，故表现正常。此前回归脚本用 `echo HISTORY_MARK` 后直接查屏幕文本，
命令输出本身就在屏幕上，造成假阳性。

### 修复
- `exec_client.go` 按参照站口径把 shell 候选改为
  `/bin/bash -i` → `/bin/sh -i` → `sh -i` → `/bin/sh`（末位兜底极端精简镜像）；
  `command` 以重复 query 参数逐元素传参。
- 握手后新增 `probeStartup(400ms)`：命令不存在时 K8s 虽返回 101，但 status 通道会
  立即给 Failure，预读一帧才能回退到下一个候选；正常首屏输出（提示符/警告）缓存进
  `ExecConn.pending`，由 `ReadMessage` 先消费，避免丢首屏。
- 补 2 项单测（候选顺序、pending 消费）；`go test ./...` 与 `go build ./...` 通过。
- 现网镜像 `opic-k8smanager:405e447-history1`（digest `sha256:9c4e89d2`），
  app/mcp healthy；严格回归：命令后 `clear` 再按两次 ArrowUp 能召回
  `echo HIST_MARK_ZQ77`，提示符变为 `argocd@...:~$`，`ERRORS []`；
  `verify-xterm-pod/ssh/resize`、`verify-ux`、`verify-baseline-flow` 全绿。
