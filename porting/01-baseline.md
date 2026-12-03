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
| `k8s_deployment` | 1,607 | `internal/service/k8s`（任务编排） | **95 个已锁定**（`test_compiler.py`，见下）／1,512 待移植 |
| `ops` | 190 | 平台设置 / 权限 | 待移植 |
| `k8s_machine` | 49 | 机器台账 | 待移植 |
| `k8s_resource` | 30 | K8s API 客户端 | 待移植 |
| `k8s_cluster` | 27 | `internal/service/k8s/{cluster,crypto,kubeconfig,certificate,probe}.go` | **15 个 Go 测试已锁定** |
| `k8s_config` | 8 | `internal/service/k8s/baseline.go` | **5 个 Go 测试已锁定** |
| `k8s_observability` | 7 | 事件/统计 | 待移植 |
| `k8s_platform` | 1 | Helm | 待移植 |

统计：上游 64 个测试文件 / 1,919 个测试方法；已用 Go 测试锁定 **115 个行为点**（基线 5 + 集群 15 + 编译内核 95），改写 0，未覆盖约 1,804。另建 **61 条差分语料**直接对齐参照实现输出。

**移植优先级**（按行为密度而非数量）：部署状态机 → 预检 → 编译/注册镜像 → 机器探测 → 资源视图 → 平台与审计。

### 1.1 编译内核切片（本轮新增）

对象：`backend/k8s_deployment/services/compiler.py`（1,421 行 / `test_compiler.py` 95 个测试，15 个测试类）。
选择理由：整条 M5 部署链里唯一**纯函数**的一段——不碰 SSH、不碰 OSS、不碰数据库，输入是模板文本 + 集群规格 + 节点表，输出是 `hosts`/`config.yml` 文本与 `config_hash`，可用内存夹具把 15 个测试类全部覆盖，是投入产出比最高的切入点。

| 参照测试类 | 用例数 | Go 侧对应 | 断言数 |
|---|---:|---|---:|
| `SensitiveFieldScanTest` | 4 | `TestSensitiveFieldScan` | 4 |
| `ClusterAddressRenderingTest` | 9 | `TestClusterAddressRendering` | 8 |
| `NodeNameMapTest` | 7 | `TestNodeNameMap` | 11 |
| `ParseInventorySectionsTest` | 2 | `TestParseInventorySections` | 2 |
| `ValidateRenderedTest` | 9 | `TestValidateRendered` | 12 |
| `PythonInterpreterCheckTest` | 5 | `TestPythonInterpreterCheck` | 5 |
| `RenderConfigOverridesTest` | 5 | `TestRenderConfigOverrides` | 7 |
| `BinDirTest` | 3 | `TestBinDir` | 3 |
| `CertificateHostsTest` | 4 | `TestCertificateHosts` | 5 |
| `MasterCertHostsRenderingTest` | 9 | `TestMasterCertHostsRendering` | 9 |
| `RenderConfigPlaceholderScopeTest` | 4 | `TestPlaceholderScope` | 5 |
| `ExternalLbInventoryTest` | 14 | `TestExternalLBInventory` | 17 |
| `ExternalLbSectionValidationTest` | 4 | `TestExternalLBSectionValidation` | 5 |
| `ExternalLbCertHostsTest` | 4 | `TestExternalLBCertHosts` | 4 |
| `CloudLbInventoryTest` | 9 | `TestCloudLBInventory` | 10 |
| `CloudLbCertHostsTest` | 2 | `TestCloudLBCertHosts` | 3 |
| （参照无，Go 侧补） | — | `TestSplitLines`（C006） | 15 |
| （参照无，Go 侧补） | — | `TestCompileCluster` 整链 | 16 |
| **合计** | **95** | **18 个顶层测试** | **131** |

> 断言数多于参照用例数，是因为 Go 侧把参照里靠 `assertEqual` 一把梭的长用例拆成多条 `t.Run`（例：`NodeNameMapTest` 7 → 11），并补了两组参照未覆盖的锁：`TestCompileCluster` 打整条编译链（落盘路径、文件权限、`config_hash` 重现性），`TestSplitLines` 锁 C006 的行切分口径。


## 2. 差分语料（61 条，参照侧录制 → Go 实现比对全过）

命令：

```bash
S=~/.workbuddy/skills/cross-lang-porting/scripts
python3 $S/diff_corpus.py record --cmd "<venv>/bin/python corpus/reference_compile.py" --corpus corpus
python3 $S/diff_corpus.py record --cmd "<venv>/bin/python corpus/reference_cmd.py"     --corpus corpus
python3 $S/diff_corpus.py verify --cmd "go run ./var/e2e/k8s-corpus" --corpus corpus --json-canonical
# 结果：61 条语料，61 通过，0 失败
```

| 语料组 | 条数 | 守护行为 |
|---|---:|---|
| `fernet-current-key` / `fernet-legacy-key` / `fernet-invalid-empty` | 3 | 参照实现生成的 Fernet token 由 Go 解密；旧 key 回退；坏密文静默空串（C001） |
| `kubeconfig-hardwrap` / `kubeconfig-normalize` / `kubeconfig-missing-server` | 3 | 硬折行 base64 拼回、规范化结果、缺 server 的中文错误文案 |
| `cert-status-*` | 6 | −6 / 0 / 30 / 31 / 90 / 91 天四档边界 |
| `k8s-error-*` | 5 | 401 / 403 / 连接拒绝 / TLS 证书 / 超时错误分类文案 |
| `compile-hosts-*` | 9 | inventory 渲染：AIO、HA3、NAT（`ansible_host` 双写）、etcd 空则 master 兜底、手填节点名、非法节点名、worker 序号、SSH 凭据只写 user/port 不写密码 |
| `compile-lb-*` | 12 | LB 三模式：`none`/`self`/`cloud`；同机监听地址收窄到 VIP；VIP 落回环/与主机地址撞车/缺 VIP/单节点/未知模式的逐字中文报错；cloud 模式 VIP 只进证书 SAN 不进 inventory；cloud VIP 落在 Pod CIDR 内的告警 |
| `compile-config-*` | 6 | 集群变量渲染：占位符替换（23 项，顺序敏感）、`cert_validity` 换算成年、`data_dir` 开关、残留占位符检出、缺变量逐项列出、cloud VIP 写进 `MASTER_CERT_HOSTS` |
| `compile-validate-*` | 10 | 生成后自检九条：段缺失、角色与段不符、重名、敏感字段泄漏、未知地址、`bin_dir` 相对路径、`base_dir` 不一致、清单条目缺失、正常通过 |
| `compile-cert-hosts-dedup` / `compile-hash` / `compile-version-warning` / `compile-node-names-cross-section` | 4 | 证书地址去重保序、`config_hash` 重现性、版本不一致告警、跨段节点名不冲突 |
| `compile-full-ha` / `compile-layout-missing` / `compile-no-nodes` | 3 | 整链编译产物逐字节、模板树缺文件、零节点 |
| **合计** | **44** | |

`corpus/reference_cmd.py` 与 `corpus/reference_compile.py` 都是**语料侧 harness，不是产品代码**：它们调用参照仓库的真实 `crypto`/`services`/`errors`/`compiler` 函数，把异常在 harness 边界归一成 `{"value":{"error":...}}`（守文案，不守 traceback 路径）。`var/e2e/k8s-corpus/{main,compile}.go` 是新实现侧同契约 harness。

**参照侧 harness 不跑 `django.setup()`**：只 `settings.configure(K8S_DEPLOY_STATE_ROOT=..., K8S_DEPLOY_RUN_ROOT=..., K8S_DEPLOY_KUBEASZ_ROOT=...)`，绕开整个 app 注册链（连带 daphne/channels），因此录制语料无需数据库、无需 Redis。

> **确定性纪律**：两侧 harness 的工作区根都钉死到 `/tmp/kubeasz-corpus-root`。`config_hash` 把 `base_dir`（工作区绝对路径）算进摘要，若用 `tempfile.TemporaryDirectory()` 每跑一次随机一次，语料永远录不稳——这一条踩过，`compile-full-ha` 与 `compile-version-warning` 曾双双假失败。

> **hash 同口径纪律（2026-12-03 修订）**：`config_hash = sha256(hosts + \x00 + config)`。harness 最后会把工作区路径整体归一成哨兵 `<kubeasz_root>`，但摘要串里不含路径、不会被字符串替换命中。因此两侧 `compile` 分支都要**先把 hosts/config 归一成哨兵再算 hash**，让摘要与输出文本同口径；不能直接用 `CompileCluster`/`compile_cluster` 基于真实路径算出的 hash，否则语料摘要绑定录制机器的工作区根。修订前 `compile-full-ha` 产出 `ebc6da4f…`（真实路径）、expected 为 `da933618…`（哨兵），`compile-version-warning` 同理；修订后两侧都产出哨兵 hash，61/61 通过。产品代码 `CompileCluster` 仍按真实路径算 hash（平台内需反映真实配置变化），**不受此纪律影响**。

> **harness 入库纪律**：`var/e2e/k8s-corpus/main.go` 直接调用 `compile.go` 的 `runCompile`/`isCompileOp`，两份源码必须同时入库。此前 `.gitignore` 的裸规则 `k8s-corpus` 把整个 `var/e2e/k8s-corpus/` 目录挡在版本库外，`compile.go` 从未被追踪——远端克隆后 `go build` 失败、语料无法复跑，这正是「重建 harness」提交只改了 expected 却没带 harness 代码的原因。现已把忽略规则收窄为只忽略 go build 产出的二进制 `/var/e2e/k8s-corpus/k8s-corpus`，源码目录恢复入库。

> 录制纪律：**`record` 用参照实现，`verify` 用新实现**。语料升级先重录再看差异，不批量 `--update` 掩盖回归。

## 3. 线路形状测试

| 协议 | 锁定内容 | 状态 |
|---|---|---|
| K8s REST `/version` + `/api/v1/nodes` | 路径、Bearer 头、返回 JSON 字段、节点 Ready 汇总 | `probe_test.go` 用 `httptest` 锁定 1 条 |
| 底座 `/api/v1` 包络 | `returnInfo` + `SUC0000`；新增 24 端点由 API 层统一装配 | 已由底座包络函数保证，逐端点断言待补 |
| WebSocket SSH / Pod exec | 帧类型、顺序、关闭语义、取消路径 | 待 M4/M8 |
| SSE 任务日志 | 事件序列、游标、重放语义 | 待 M5 |
| SIGV4 OSS | 头部字段、签名串、预签名 TTL | 待 D-04 组件到位 |

> 编译内核切片**零线路形状**——它不发一个字节的网络请求，全部可观察行为都落在「渲染出的文本」与「错误文案」上。因此这一段的守护全靠第 2 节的 41 条 `compile-*` 语料 + 131 条 Go 断言，第 3 节对它不适用。这是有意选择的切片边界：先用纯函数把 M5 的语义内核钉死，再往上接 SSH/SSE，失败时能一眼分清是语义错还是通道错。

## 4. 示例入编译

| 示例 | 是否在构建内 | 覆盖的接缝 |
|---|---|---|
| 底座 `frontend/` | 是（`npm run build` 已通过，本次复跑 1.04s） | `/api` 与 `/api/v1` 前端契约 |
| `var/e2e/k8s-corpus` | 是（`go build ./...` 覆盖） | 两侧语料 harness |
| `corpus/fixtures/kubeasz/` | 是（Go 测试 `fixtureRoot` 拷进 `t.TempDir()`） | kubeasz 模板树：`example/hosts.multi-node`、`example/hosts.allinone`、`example/config.yml`、`ezdown` |
| C 的 `tools/{archcheck,sqlcheck,schemacheck,reportcheck}` | 否（仅借设计，不继承实现） | 架构/DDL/模型一致性 |

`corpus/fixtures/kubeasz/` 由参照仓库的 `k8s_deployment/kubeasz_fixtures.write_kubeasz_tree()` 生成，**不是手写**：两侧 harness 与 Go 单元测试共用同一份，确保「模板输入」这个前提本身没有被人为美化。`ezdown` 里的 23 个 `__xxx__` 占位符与变量名是 `ParseKubeaszVariables` 的唯一事实源。

## 覆盖缺口

| 未覆盖部分 | 原因 | 风险 | 计划 |
|---|---|---|---|
| 约 1,804 个 B 层测试行为点 | 分期推进中（本轮吃掉 `k8s_deployment` 的 95 个纯函数用例） | 高 | 按优先级逐模块锁定 |
| `compiler.py` 里依赖文件的旁路 | 参照的 `compile_cluster` 会调 `kubeasz_manager` 拉取/解压组件包、写 `cluster_dir` 之外的路径；Go 侧只复刻 `kubeasz_root` 已就绪后的纯渲染段 | 中 | M5 接 OSS（D-04）时补「组件包拉取 → 校验 → 落盘」的语料，与本轮渲染语料分开记 |
| 参照侧 20 failures + 2 errors | 全部在 M1 Licence/OTP/平台安全；环境无 Licence 与夹具假设 | 中 | 已逐条归因，不作为 K8s 行为规格；M1 实现时需先补齐 Licence 夹具 |
| PostgreSQL 16 真实迁移 | 本机未起 PG | 中 | 端到端阶段补 |
| C 的 SRS/DLD 原文 | 在仓库外 `../yaml/`，本机不可得 | 中 | 请老板提供路径；否则按 B 行为反推并登记 |
