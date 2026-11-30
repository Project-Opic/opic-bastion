# 行为基线账（第一本账）

参照物：`k8smanager@1b6a1d82`（B 层行为规格源） + `opic-k8s@main 4be68a8`（A 层底座回归）。三份指纹见 `00-reference.md`。

## 0. 基线前置验证（已完成，记录实际结果）

| 项 | 结果 | 证据 |
|---|---|---|
| 底座 `go build ./...` | 通过，0 错误 | 2026-11-30 本机实测 |
| 底座 `go test ./...` | 5 个有测试包全绿：`api/auth`、`service/engine`、`pkg/eventbus`、`pkg/temporalflow`、`pkg/workflowx`；其余 24 包 `[no test files]` | 2026-11-30 本机实测，耗时 34s |
| 底座前端 `npm run build` | 通过；3417 modules；仅 1 条既有 chunk >500 kB 警告 | 2026-11-30 本机实测 |
| 参照侧 Python 3.12 venv | 已就绪：Python 3.12.12 / Django 4.2.30 / DRF 3.17.2，16 个依赖全装 | 2026-11-30 本机实测，耗时 2m33s |
| 参照侧全量测试 | 1,919 个测试运行中，尚未收口（>3m30s） | 后台任务，完成后回填数字 |

> 底座基线先跑通再改造——这条纪律已满足，后续任何失败都可归因到新增的 K8s 域代码。

## 1. 测试移植

B 层 1,919 个测试方法全部可离线运行（测试文件用 `FakeRunner` 打桩，不碰真实 OSS / 目标机 / kubeconfig）。按应用分布：

| 上游测试所在 app | 测试方法数 | 占比 | 映射目标（Go 包） | 状态 |
|---|---:|---:|---|---|
| `k8s_deployment` | 1,607 | 83.8% | `internal/domain/k8s/task`, `internal/service/k8s/engine`, `internal/infra/deploy` | 待移植 |
| `ops` | 190 | 9.9% | `internal/service/k8s/platform`, `internal/api/k8s` | 待移植 |
| `k8s_machine` | 49 | 2.6% | `internal/domain/k8s/machine`, `internal/pkg/hostprobe` | 待移植 |
| `k8s_resource` | 30 | 1.6% | `internal/pkg/k8sapi`, `internal/service/k8s/resource` | 待移植 |
| `k8s_cluster` | 27 | 1.4% | `internal/domain/k8s/cluster`, `internal/service/k8s/cluster` | 待移植 |
| `k8s_config` | 8 | 0.4% | `internal/service/k8s/baseline.go`（按底座三层形态，未新建 domain 目录） | 5 个 Go 测试已锁定（部分） |
| `k8s_observability` | 7 | 0.4% | `internal/service/k8s/report` | 待移植 |
| `k8s_platform` | 1 | 0.1% | `internal/service/k8s/helm` | 待移植 |

统计：上游 64 个测试文件 / 1,919 个测试方法；已锁定 5 个 Go 测试（`internal/service/k8s/baseline_test.go`：版本数值序、4 条中文空值文案、同类型多版本唯一性、deploy-options 停用过滤、版本重复文案），改写 0，未覆盖约 1,914。参照侧 venv 已就绪，1,919 个测试全量运行中。

**移植优先级**（按行为密度而非数量）：部署状态机 `test_state_machine.py` → 预检 `test_preflight_*.py` → 编译/注册镜像 `test_compiler.py` / `test_registry.py` → 集群连通 → 机器探测 → 资源视图 → 平台与审计。

## 2. 差分语料

语料只能由参照实现生成，不能手写。当前 **0 条**。

计划首批语料（均由 k8smanager 实跑生成）：

| 语料名 | 守护行为 | 计划来源 |
|---|---|---|
| `cluster-connectivity-errors` | 连通检测的各类失败文案与退出码 | `k8s_cluster` 服务方法 |
| `sm4-kubeconfig-roundtrip` | kubeconfig 国密加密密文向量 | `data_security` + `k8s_cluster` |
| `deploy-seven-stage-order` | 七阶段顺序与日志文案 | `test_state_machine.py` FakeRunner |
| `preflight-port-cidr` | 端口/CIDR 校验错误文案 | `test_preflight_ports.py` / `test_preflight_cidr.py` |
| `task-log-sequence` | 任务日志事件顺序（完成顺序 vs 源顺序） | `test_stage_feedback.py` |
| `permission-catalog` | 权限树序列化字段与顺序 | `ops` 权限策略 |

录制纪律：**`record` 用参照实现，`verify` 用新实现**；语料升级先重录再看差异，不批量 `--update`。

## 3. 线路形状测试

当前 0 条。关键待锁协议：

| 协议 | 锁定内容 | 计划测试位置 |
|---|---|---|
| K8s REST `/api/v1/*` | 字段名、字段顺序、类型、默认值、分页形状 | `internal/api/k8s/*_test.go` 的假响应断言 |
| 底座 `/api/*` 包络 | `returnInfo.returnCode = SUC0000`，错误码前缀不变 | A 层回归测试 |
| WebSocket SSH / Pod exec | 帧类型、顺序、关闭语义、取消路径 | `internal/infra/agentgw` 脚本化帧测试 |
| SSE 任务日志 | 事件序列、游标、重放语义 | `internal/service/k8s/engine` 事件测试 |
| SIGV4 OSS | 头部字段、签名串、预签名 TTL | `internal/infra/ossclient` 向量测试 |

## 4. 示例入编译

| 示例 | 是否在构建内 | 覆盖的接缝 |
|---|---|---|
| 底座 `frontend/` | 是（`npm run build` 已通过） | `/api` 与 `/api/v1` 前端契约 |
| C 的 `tools/{archcheck,sqlcheck,schemacheck,reportcheck}` | 否（仅借设计，不继承实现） | 架构/DDL/模型一致性 |

## 覆盖缺口

| 未覆盖部分 | 原因 | 风险 | 计划 |
|---|---|---|---|
| 1,919 个 B 层测试 | 阶段 3 起步，依赖安装中 | 高：无行为规格则实现无法验收 | 参照环境就绪后先跑通全量，再按优先级移植 |
| 差分语料 0 条 | 参照服务尚未启动 | 高：错误文案/排序无法逐条对齐 | 首批 6 组语料按上表录 |
| 线路形状 0 条 | 实现未开始 | 中 | 随每个 API 模块同步补 |
| C 的 SRS/DLD 原文 | 在仓库外 `../yaml/`，本机不可得 | 中：C 层规格只能靠 models/ 与 FORK-NOTES | 请老板提供路径；否则按 B 行为反推并登记 |
