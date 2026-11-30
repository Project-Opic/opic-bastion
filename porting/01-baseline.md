# 行为基线账（第一本账）

参照物：`k8smanager@1b6a1d82`（B 层行为规格源） + `opic-k8s@main 4be68a8`（A 层底座回归）。三份指纹见 `00-reference.md`。

## 0. 基线前置验证（已完成，记录实际结果）

| 项 | 结果 | 证据 |
|---|---|---|
| 底座 `go build ./...` | 通过，0 错误 | 2026-11-30 本机实测 |
| 底座 `go test ./...` | 5 个有测试包全绿；其余 24 包 `[no test files]` | 2026-11-30 本机实测，耗时 34s |
| 底座前端 `npm run build` | 通过；3417 modules；仅 1 条既有 chunk >500 kB 警告 | 2026-11-30 本机实测 |
| 参照侧 Python 3.12 venv | Python 3.12.12 / Django 4.2.30 / DRF 3.17.2 | 2026-11-30 本机实测 |
| 参照侧全量测试 | **1,935 个测试 / 531.8s；20 failures + 2 errors** | 两轮输出一致。22 个失败全部集中在 M1 的 Licence / OTP / 平台安全测试：19 条 `LICENSE_UNAVAILABLE`（本机无 Licence）、3 条 Licence 实例 ID/UUID 与用户额度边界（夹具假设）。**K8s 域 27 + 8 个测试全部通过**，可作为行为规格使用 |

> 底座基线先跑通再改造——这条纪律已满足，后续任何失败都可归因到新增的 K8s 域代码。

## 1. 测试移植

| 上游测试所在 app | 测试方法数 | 映射目标（Go 包） | 状态 |
|---|---:|---|---|
| `k8s_deployment` | 1,607 | `internal/service/k8s`（任务编排） | 待移植 |
| `ops` | 190 | 平台设置 / 权限 | 待移植 |
| `k8s_machine` | 49 | 机器台账 | 待移植 |
| `k8s_resource` | 30 | K8s API 客户端 | 待移植 |
| `k8s_cluster` | 27 | `internal/service/k8s/{cluster,crypto,kubeconfig,certificate,probe}.go` | **15 个 Go 测试已锁定** |
| `k8s_config` | 8 | `internal/service/k8s/baseline.go` | **5 个 Go 测试已锁定** |
| `k8s_observability` | 7 | 事件/统计 | 待移植 |
| `k8s_platform` | 1 | Helm | 待移植 |

统计：上游 64 个测试文件 / 1,919 个测试方法；已用 Go 测试锁定 20 个行为点（基线 5 + 集群 15），改写 0，未覆盖约 1,899。另建 17 条差分语料直接对齐参照实现输出。

**移植优先级**（按行为密度而非数量）：部署状态机 → 预检 → 编译/注册镜像 → 机器探测 → 资源视图 → 平台与审计。

## 2. 差分语料（17 条，参照侧录制 → Go 实现比对全过）

命令：

```bash
S=~/.workbuddy/skills/cross-lang-porting/scripts
python3 $S/diff_corpus.py record --cmd "<venv>/bin/python corpus/reference_cmd.py" --corpus corpus
python3 $S/diff_corpus.py verify --cmd "go run ./var/e2e/k8s-corpus" --corpus corpus --json-canonical
# 结果：17 条语料，17 通过，0 失败
```

| 语料组 | 条数 | 守护行为 |
|---|---:|---|
| `fernet-current-key` / `fernet-legacy-key` / `fernet-invalid-empty` | 3 | 参照实现生成的 Fernet token 由 Go 解密；旧 key 回退；坏密文静默空串（C001） |
| `kubeconfig-hardwrap` / `kubeconfig-normalize` / `kubeconfig-missing-server` | 3 | 硬折行 base64 拼回、规范化结果、缺 server 的中文错误文案 |
| `cert-status-*` | 6 | −6 / 0 / 30 / 31 / 90 / 91 天四档边界 |
| `k8s-error-*` | 5 | 401 / 403 / 连接拒绝 / TLS 证书 / 超时错误分类文案 |

`corpus/reference_cmd.py` 是**语料侧 harness，不是产品代码**：它调用参照仓库的真实 `crypto`/`services`/`errors` 函数，把异常在 harness 边界归一成 `{"value":{"error":...}}`（守文案，不守 traceback 路径）。`var/e2e/k8s-corpus/main.go` 是新实现侧同契约 harness。

> 录制纪律：**`record` 用参照实现，`verify` 用新实现**。语料升级先重录再看差异，不批量 `--update` 掩盖回归。

## 3. 线路形状测试

| 协议 | 锁定内容 | 状态 |
|---|---|---|
| K8s REST `/version` + `/api/v1/nodes` | 路径、Bearer 头、返回 JSON 字段、节点 Ready 汇总 | `probe_test.go` 用 `httptest` 锁定 1 条 |
| 底座 `/api/v1` 包络 | `returnInfo` + `SUC0000`；新增 24 端点由 API 层统一装配 | 已由底座包络函数保证，逐端点断言待补 |
| WebSocket SSH / Pod exec | 帧类型、顺序、关闭语义、取消路径 | 待 M4/M8 |
| SSE 任务日志 | 事件序列、游标、重放语义 | 待 M5 |
| SIGV4 OSS | 头部字段、签名串、预签名 TTL | 待 D-04 组件到位 |

## 4. 示例入编译

| 示例 | 是否在构建内 | 覆盖的接缝 |
|---|---|---|
| 底座 `frontend/` | 是（`npm run build` 已通过） | `/api` 与 `/api/v1` 前端契约 |
| `var/e2e/k8s-corpus` | 是（`go build ./...` 覆盖） | 语料 harness |
| C 的 `tools/{archcheck,sqlcheck,schemacheck,reportcheck}` | 否（仅借设计，不继承实现） | 架构/DDL/模型一致性 |

## 覆盖缺口

| 未覆盖部分 | 原因 | 风险 | 计划 |
|---|---|---|---|
| 约 1,899 个 B 层测试行为点 | 分期推进中 | 高 | 按优先级逐模块锁定 |
| 参照侧 20 failures + 2 errors | 全部在 M1 Licence/OTP/平台安全；环境无 Licence 与夹具假设 | 中 | 已逐条归因，不作为 K8s 行为规格；M1 实现时需先补齐 Licence 夹具 |
| PostgreSQL 16 真实迁移 | 本机未起 PG | 中 | 端到端阶段补 |
| C 的 SRS/DLD 原文 | 在仓库外 `../yaml/`，本机不可得 | 中 | 请老板提供路径；否则按 B 行为反推并登记 |
