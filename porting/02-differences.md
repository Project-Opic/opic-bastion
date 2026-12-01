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
| `C005` | YAML 解析器错误文案不同（PyYAML vs yaml.v3） | validate_rendered 对非法 config.yml 抛 PyYAML 的 YAMLError，原话形如 while parsing a block mapping / in <unicode string>, line 2, column 3 / expected <block end>, but found ...；Go 用 gopkg.in/yaml.v3，原话是 yaml: line 2: did not find expected key。两者对同一份坏文本给出的行号、列号、提示词都不同，无法逐字对齐 | PyYAML 与 yaml.v3 是两套独立实现的解析器，诊断信息的生成逻辑不共享；要做到逐字一致只能重写解析器的报错层，代价远大于收益 | 已接受。只锁可观察行为的下半段：非法 YAML 必须被拒、必须包成 CompileError（可直展示的中文）、文案前缀固定为「生成的 config.yml 不是合法 YAML：」；解析器原话附在前缀之后供排查。前端只展示前缀与是否失败，从不比对原话。因此这条差异不录跨实现语料（录了必然 FAIL 且无意义），只用 Go 侧测试锁前缀 | internal/service/k8s/compiler_test.go TestValidateRendered/非法_YAML_被拒（只断言前缀，不断言解析器原话） | 已接受 |
| `C006` | 行切分口径必须复刻 str.splitlines，不能用 strings.Split("\n") | 参照实现通篇用 Python str.splitlines() 切行，它把 \r、\r\n、\v、\f、\x1c、\x1d、\x1e 都当行边界，且尾部换行不产生空行；Go 的 strings.Split(text, "\n") 只认 \n，CRLF 模板会留下尾随 \r，于是渲染出的 hosts 每一行都多一个字符、config_hash 随之改变，而肉眼与 diff 都极难发现 | 两种运行时的标准库对 text line boundary 的定义不同：Python 遵循 Unicode 行边界惯例，Go 的 strings 包只按字节分隔符切 | 已解决。在 compiler.go 内自建 splitLines 复刻 splitlines 口径，全部 12 处切行点统一走它，不直接调 strings.Split。语料里的模板都是纯 \n，覆盖不到这条路径，因此额外用 15 个边界字符用例单独钉死，防止后人以「等价简化」为由换回 strings.Split | internal/service/k8s/compiler_test.go TestSplitLines（15 个边界用例：CRLF/单 CR/CR+CRLF/\v/\f/\x1c-\x1e/NEL 非边界/空串/仅一个换行） | 已解决 |
| `E001` | SQLite 到 PostgreSQL 的语义差异 | 空串比较、JSONField、本地时间格式化、证书 days_left 向下取整在 SQLite 与 PG/Go 下口径不同 | 数据库与 Go 类型系统差异；Django ORM 的隐式转换消失 | PG 显式 SQL（CASE/ILIKE/JSONB），时间统一 UTC 并在展示层本地化，days_left 用 math.Floor 保守少报 | corpus/cert-status-neg6, corpus/cert-status-0, internal/service/k8s/certificate_test.go | 已解决 |
| `E002` | 两个进程并发跑 goose 迁移导致唯一键冲突 | HA-INFRA 首次拉起新镜像时，opic-techbase-app 与 opic-techbase-mcp 同时启动，两者都在 main 里调用 store.Open()→goose.Up()。新增迁移 000012 执行 CREATE TABLE IF NOT EXISTS biz_k8s_version_mapping 时，app 抛 duplicate key value violates unique constraint "pg_type_typname_nsp_index" (SQLSTATE 23505) 并 fatal 退出；mcp 同刻迁移成功，app 靠 restart:always 重启后才就绪。若没有 restart 策略就会起不来 | 底座注释称迁移幂等，但 IF NOT EXISTS 只保证重复执行幂等，不保证并发执行幂等：两个 goose 实例同时写 goose_db_version 并建同类型名会撞 pg_type 唯一索引 | 已解决。compose 的 mcpserver 增加 depends_on.techbase.condition=service_healthy，由 app 独占首轮迁移，mcp 只在已迁移完成的库上做幂等校验；仓库与现网 compose 已同步修正 | HA-INFRA 2026-12-01 部署实测：修正前 app fatal 一次，修正后重建 mcp 无 fatal，goose 版本 13；docker compose config --quiet 通过 | 已解决 |
<!-- RENDER:END -->
