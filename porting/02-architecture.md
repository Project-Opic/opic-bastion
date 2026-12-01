# 阶段 2：边界、接缝与写入口

阶段目标：把"变化"关在接缝外面，让测试不需要真实集群、真实 PG、真实 OSS 凭据就能跑完整条主流程。

## 1. 分层与依赖方向

```
frontend/React 19          ← 产品层：只认 /api 与 /api/v1，不认数据库与 K8s SDK
cmd/techbase, cmd/worker   ← 组合根：装配配置、数据库、各接缝实现
internal/api/k8s           ← 协议层：解析/鉴权/响应装配，禁止 import store 与 k8s SDK
internal/service/k8s       ← 业务层：包级函数 + 可注入假实现，唯一写入口，禁止 HTTP
internal/domain/k8s        ← 领域层：纯规则与状态机，禁止 IO、禁止 import infra（新增层）
internal/store/k8s         ← 数据访问：底座 store 包函数 + 本域 SQL，DB 唯一入口
internal/infra/*           ← 基础设施：K8s API / SSH / OSS / 部署执行器（新增）
底座 internal/api|service|store|pkg   ← A 层既有能力，不改行为
```

**与底座实际形态对齐（2026-11-30 修正）**：底座 main 并没有 `internal/repo` / 四层目录，数据访问是 `internal/store/db.go` 的包级函数（`List/One/Count/Exec/LastID`）加全局 `store.DB`，业务层也是包级函数。因此本工程按底座真实形态落地为 `store/service/api` 三层 + 新增 `domain` 纯规则层；不照搬 `feat/k8s-domain` 的 `repo/domain/service/api` 四层目录。可测试性靠函数变量注入（仿底座 `service/engine.Engine` 的 `New(db)`）解决，不靠引入 DI 框架。

**每层不该知道什么**：

| 层 | 不该知道 |
|---|---|
| frontend | 数据库表、kubeconfig 原文、OSS 凭据、Worker 内部阶段 |
| api/k8s | SQL、K8s SDK 类型、SSH 连接、kubeasz 命令 |
| service/k8s | HTTP 状态码、Gin context、前端字段命名 |
| domain/k8s | 时间来源、ID 生成、数据库、网络 |
| store/infra | 业务规则与状态机 |

依赖方向违反即视为架构缺陷，用 `make arch-check` 类工具在 CI 拦截（C 分支已有 `tools/archcheck` 可借设计，不借实现）。

## 2. 接缝清单（签名表达语义，不表达实现）

| 接缝 | 语义签名（Go 草案） | 关住什么变化 | 无凭据脚本化实现 | conformance 判据 |
|---|---|---|---|---|
| K8s 集群调用 | `type ClusterClient interface { Get(ctx, kind, ns, name) (Resource, *BizError); List(...); Apply(...); Delete(...); Logs(...); Exec(...) }` | client-go 版本、kubeconfig 来源、集群方言 | `k8sapi/fake`（内存资源表，按 B 层语料回放） | 换实现后资源字段、错误文案、事件序列一致 |
| 持久化 | 底座 `store.List/One/Count/Exec/LastID(db, sql, args...)` + 本域函数变量（如 `var taskStore taskStoreFn = storeTaskStore`），测试可替换 | PG vs SQLite vs 内存、迁移版本 | 内存仓储（领域/服务测试） | 同一用例在 PG 与内存下返回相同行为 |
| 传输层 | `type StreamTransport interface { Open(ctx, target) (Stream, *BizError) }` | WebSocket vs SSE vs 进程内 | 脚本化帧序列 | 帧顺序、关闭语义、取消路径一致 |
| 部署执行器 | `type DeploymentRunner interface { Run(ctx, plan) <-chan StageEvent }` | kubeasz/Ansible 命令、组件下载地址、SSH 拓扑 | `dryRun` + 脚本化阶段事件 | 七阶段顺序、失败点、日志文案与 B 层一致 |
| 对象存储 | `type ObjectStore interface { Put(ctx, key, r) (etag, *BizError); PresignGet(key, ttl) (url, *BizError); Delete(ctx, key) *BizError }` | 私有 OSS endpoint、SigV4、厂商差异 | 进程内 S3 桩（D-04） | 篡改签名必拒、404 删除幂等、字节摘要一致 |
| 凭据加解密 | `type SecretCipher interface { Seal(plain []byte) ([]byte, *BizError); Open(sealed []byte) ([]byte, *BizError) }` | SM4 实现、密钥托管 | 恒等桩（测试） | B 层密文向量逐字节对齐 |
| 审计 | `type AuditSink interface { Emit(ctx, actor, action, target, result) *BizError }` | 底座审计表 vs K8s 审计表 | 内存 sink | 每条写操作恰好一条审计记录 |
| 环境 | `Clock Now()`, `IDGen New()`, `FS Read/Write` | 系统时间、随机源、文件系统 | 固定时钟 / 单调 ID / 内存 FS | 依赖时间的状态机可重放 |

**判断标准**：任一条接缝能否在零凭据下跑完整条主流程？不能就切错位置了。

## 3. 错误、状态与写入口（硬纪律）

- **错误是数据**：服务层返回 `(result, *BizError)`，不用 panic / 异常跨层传递；API 层统一装配成底座 `returnInfo` 包络（`SUC0000` 成功），A 层硬约束不改。
- **失败要可诊断**：用户取消、超时、权限不足、集群不可达必须是不同错误码，不得都变成"操作失败"。
- **唯一写入口**：
  - 部署任务状态只经 `TaskService.Transition(ctx, id, event)` 修改；日志/SSE 事件是状态投影，不 reverse write。
  - 审计只经 `AuditSink.Emit` 写入，API/service 不得直接写审计表。
  - 敏感字段只经 `SecretCipher` 加解密，不得散落在 handler 里。
- **派生视图不存第二份真相**：仪表盘计数、资源统计实时从权威表派生，不落冗余表。
- **三幕剧并行**：部署预检串行（权限/前置钩子）→ 节点操作并行（事件按完成顺序发出）→ 结果按节点源顺序合成写回上下文。
- **不确定比错误更保守**：任务输出被截断 / 阶段反馈不完整时，一律不标记成功，返回显式错误让重试接手；半截的成功比失败危险。

## 4. 双体系的融合方式

| 冲突点 | A 层（底座） | B 层（k8smanager） | 本工程取舍 | 差异编号 |
|---|---|---|---|---|
| 响应包络 | `returnInfo` + `SUC0000`，HTTP 200 | DRF 自带 JSON，HTTP 语义码 | 保持 A 包络；B 的错误文案进 `errorMsg` | C003 |
| 路由前缀 | `/api` | `/api/v1` | `/api/v1` 并存挂 K8s 域，底座 `/api` 不动 | C003 |
| 权限 | 底座 RBAC 权限码 | 菜单/页面/按钮三级树 | 两码 `system:k8s:query/manage`（D-03） | C004 |
| 数据库 | PostgreSQL 16 | SQLite 3（WAL） | PostgreSQL，SQLite 语义差异逐条入账 | E001 |
| 时间 | 底座本地时区（C 分支 ADR-03 改 UTC） | Django 本地时区 | 统一 UTC，B 层展示层按浏览器时区格式化 | E001 |
| 加密 | 底座 JWT / 敏感字段通用处理 | **kubeconfig 凭据实为 Fernet**（SECRET_KEY + LEGACY 回退，解密失败静默空串）；SM4-CBC+SM3-HMAC 只用于 ops 敏感字段与机器密码 | 两套并存、不混用；Fernet 旧 key 解密链与静默空串行为原样保留 | C001 |
| 审计 | `audit_logs` 平台操作 | `k8s_audit` 集群运维操作 | 两张表并存，各自口径不变，报表层合并 | M10 落地时登记 |
| 命令执行 | 底座无 | paramiko SSH + kubeasz/Ansible | `DeploymentRunner` + `StreamTransport` 接缝 | M5 通道层落地时登记 |

## 5. 待验证事项（进入阶段 3 前必须关闭）

- [x] 底座 `go build ./...` 与 `go test ./...` 通过（2026-11-30 实测；本轮 2026-12-01 复跑仍全绿）
- [x] 底座前端 `npm run build` 通过（2026-11-30 实测；本轮复跑 1.04s）
- [x] DRF router 注册的真实端点数盘点：120 条 `path()` + 22 个 DRF router 注册 + 37 个 `@action`
- [ ] 1919 个测试方法的分层归类：领域规则 / API 契约 / 外部依赖（已按 app 分档，见 `01-baseline.md` §1；逐个方法的归类未做）
- [x] 参照侧可离线跑：不跑 `django.setup()`，只 `settings.configure()` 三个部署路径，无需数据库/Redis 即可录差分语料

## 6. 编译内核的接缝取舍（2026-12-01 补记）

`internal/service/k8s/compiler.go` 是本工程第一个**纯函数业务层**，它的接缝处理与上表有出入，理由如下：

| 事项 | 一般规则 | 编译内核的做法 | 理由 |
|---|---|---|---|
| 文件系统 | 环境接缝 `FS Read/Write`，测试注入内存 FS | 直接 `os.ReadFile`/`os.WriteFile`/`os.Stat`；仅 `ValidateRendered` 的「解释器是否存在」一项做成 `exists func(string) bool` 入参 | 真实 FS 在 `t.TempDir()` 下已是隔离且廉价的，再套一层内存 FS 只会让「落盘权限 0600」「目录是否真被创建」这两条本该被测的东西变成测桩。唯一需要脚本化的是「远端有没有 python」——它本来就是外部世界的判断，所以做成入参 |
| 错误 | 服务层返回 `(result, *BizError)` | 返回 `error`，实际值是 `*CompileError`（携带可直接展示的中文文案），用 `AsCompileError` 判别 | 编译失败不是「业务错误码」，是「任务级失败的原因文本」，最终由 M5 的任务状态承载；硬套 `BizError` 会让 100+ 条本要逐字对齐的中文文案被错误码压缩成一条 |
| 依赖方向 | service 不得 import infra | 零 import：只依赖 stdlib + `gopkg.in/yaml.v3` | 它不知道 K8s、不知道 SSH、不知道 OSS、不知道数据库，因此可以整段在内存里跑完 |
| 路由 | 新增能力必须挂 `/api/v1` | **暂不挂**，无 handler 调用 | 先钉语义内核，再接通道层；见 `00-scope.md` 的完成度说明 |

