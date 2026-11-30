# 差异登记账（第二本账）

机器可读源：`differences.jsonl`。本文件由 `diff_register.py render` 生成，不要手改。

## 编号体系

| 前缀 | 范围 |
|---|---|
| `C` | 核心语义 / 通用行为 |
| `T` | 终端 / UI / 渲染 |
| `E` | 环境、进程、远程执行 |

新前缀必须先在上一张表登记，不允许事后追加含义。

## 每条差异的五要素

编号、现象、原因、决策（已解决 / 已接受 / 真实缺口）、对应测试。

## 登记表

<!-- RENDER:START -->
| 编号 | 标题 | 现象 | 原因 | 决策 | 测试 | 状态 |
|---|---|---|---|---|---|---|
| `C001` | kubeconfig 加密是 Fernet 不是 SM4 | README 概括为国密 SM4，但 k8s_cluster/crypto.py:8-49 对 encrypted_kubeconfig 等 5 字段用 Fernet（SECRET_KEY/LEGACY_SECRET_KEY 回退），解密全失败静默返回空串；SM4-CBC+SM3-HMAC 只用于 ops 敏感字段与机器密码 | 源码两套加密机制并存，文档概括失真；历史库里有旧 key 加密的数据 | 两套 SecretCipher 并存不混用：kubeconfig 保留 Fernet 与旧 key 解密链、静默空串行为；SM4 保留 sm4:v1: 前缀与 HMAC 校验 | corpus/fernet-current-key, corpus/fernet-legacy-key, corpus/fernet-invalid-empty, internal/service/k8s/crypto_test.go | 已解决 |
| `C002` | 底座三层结构与四层架构假设不符 | main 底座无 internal/repo 与 domain 四层，实际是 store/service/api 包级函数；照搬 feat/k8s-domain 的四层会与基线不一致 | feat 分支是 main 之后的架构演进，不是老板选定的 main 基线 | 按 main 真实形态落地 store/service/api，新增 domain 纯规则层；可测试性用函数变量注入（仿 service/engine.Engine），不引入 DI 框架 | go build ./..., internal/service/k8s/baseline_test.go, internal/service/k8s/cluster_test.go | 已接受 |
| `C003` | DRF 裸响应与统一包络冲突 | k8smanager 返回裸 JSON + HTTP 201/204，底座统一 returnInfo + SUC0000 + HTTP 200 | 两个框架的响应约定不同；A 层底座包络是不可改的回归硬约束 | 保持底座包络，B 层字段名、中文错误文案与状态语义原样放进 data/errorMsg；前端按底座拦截器解包 | internal/api/k8s/baseline.go, internal/api/k8s/cluster.go, go build ./... | 已接受 |
| `C004` | 三级权限树收敛为两码 | k8smanager 用 menu.k8s + page.k8s.clusters.view + .reveal/.test/.backup 等动作码三级授权；目标为 system:k8s:query/manage 两码 | D-03 决策：避免破坏底座 RBAC、路由与前端权限钩子 | 保持两码；reveal-kubeconfig 等精细动作的二次校验改为服务端数据范围收敛，三级树登记为已接受差异 | internal/api/k8s/routes.go 权限分组, internal/service/k8s/cluster.go RevealKubeconfig | 已接受 |
| `E001` | SQLite 到 PostgreSQL 的语义差异 | 空串比较、JSONField、本地时间格式化、证书 days_left 向下取整在 SQLite 与 PG/Go 下口径不同 | 数据库与 Go 类型系统差异；Django ORM 的隐式转换消失 | PG 显式 SQL（CASE/ILIKE/JSONB），时间统一 UTC 并在展示层本地化，days_left 用 math.Floor 保守少报 | corpus/cert-status-neg6, corpus/cert-status-0, internal/service/k8s/certificate_test.go | 已解决 |
<!-- RENDER:END -->
