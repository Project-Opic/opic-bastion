# 验收账（第三本账）

进度口径：2026-11-30 第二轮收口。已完成 M3 版本基线 + **M2 集群接入**两个垂直切片。**这是阶段性体检报告，不是最终验收**——M1、M4–M12 尚未实现，未闭合风险如实列出。

## 构建

| 项 | 结果 |
|---|---|
| `go build ./...` | 通过，0 错误 / 0 警告 |
| `go vet ./...` | 通过，0 告警 |
| 前端 `npm run build` | 通过；3,421 modules；仅 1 条既有 chunk >500 kB 警告；新增 2 条管理路由 |
| 新迁移 | `000012_k8s_baseline.sql`（3 表 + 2 索引）、`000013_k8s_cluster.sql`（4 表 + 5 索引），Up/Down 成对 |
| 差分语料 | `record` 17 条 / `verify` 17 通过 / 0 失败 |

## 测试

| 项目 | 总数 | 通过 | 失败 | 跳过 |
|---|---:|---:|---:|---:|
| Go 全部包（`go test ./... -v`，含子测试） | 38 | 38 | 0 | 0 |
| 其中 `internal/service/k8s` | 20 | 20 | 0 | 0 |
| 差分语料（`diff_corpus.py verify --json-canonical`） | 17 | 17 | 0 | 0 |
| 参照侧 Django（`manage.py test`） | 1,935 | 1,913 | 20 failures + 2 errors | — |
| 前端构建期类型检查（`tsc -b`） | 通过 | — | — | — |

参照侧 22 个失败全部落在 M1 的 Licence / OTP / 平台安全：19 条 `LICENSE_UNAVAILABLE`（本机无 Licence），3 条 Licence 实例 ID/UUID 与用户额度夹具边界；K8s 域 35 个参照测试全过。

跳过项：无。新域测试用内存 `clusterStore` 与脚本化 `ProbeCluster`，不依赖 PostgreSQL、OSS 或真实集群。

## 公开 API 审计

| 项 | 数量 / 说明 |
|---|---|
| 底座既有 `/api` 端点 | 204 业务 + 5 健康；本轮未改动 |
| 新增 `/api/v1` 端点 | 24：基线 11（版本/操作系统 10 + deploy-options 1）+ 集群 13（CRUD 5、summary、certificates、health-checks、reveal/test/sync/disable/enable 5） |
| 权限 | 读接口登录即可；写接口 `system:k8s:manage` + `OperationAudit`（D-03 两码） |
| 错误码 | `K8S1001~1004`，已登记 `AllCodes()`；中文文案逐字沿用 B 层 |
| 凭据安全 | Fernet 当前 key + 旧 key 回退；明文不落库；列表只回指纹前 12 位与 `has_kubeconfig`（C001） |
| 签名 / 运行时差异 | 见 `02-differences.md` C001–C004、E001/E001 |

## 协议锁定

- [x] 24 个新端点的响应由底座包络统一装配（`returnInfo` + `SUC0000`）
- [x] 版本数值序 `major*1000+minor`；6 条中文空值文案
- [x] Fernet 密文（当前/旧 key）、kubeconfig 硬折行、证书四档阈值、5 类 K8s 错误文案 —— 17 条差分语料逐条对齐
- [x] `/version` + `/api/v1/nodes` 路径、Bearer 头、节点 Ready 汇总（`httptest` 线路形状测试）
- [ ] 逐端点字段顺序/默认值断言（当前断言字段值与包络，未断言顺序）
- [ ] WebSocket SSH / SSE 任务日志 / SigV4 OSS 线路形状（M4/M5/D-04 后补）

## 端到端

- [ ] PostgreSQL 16 实测迁移 + CRUD（本机未起 PG，当前用内存接缝）
- [ ] 容器内 / 跨平台 / 跨传输
- [ ] 浏览器真实导航 2 屏（前端已构建，未做导航验证）
- [x] Fernet 双向互操作：语料 3 条验 Python→Go；另实测 Go 加密 token 由参照实现解密成功（`go-to-python interop ✓`）

## 已知差异

5 条已登记，`diff_register.py lint` 通过：C001 Fernet vs SM4、C002 三层 vs 四层、C003 裸响应 vs 包络、C004 三级权限树 vs 两码、E001/E001 SQLite→PG 语义。**未新增未登记差异**：M2 所有不一致都能归入已有条目。

## 未闭合风险

| 风险 | 影响 | 处置 |
|---|---|---|
| M1 身份组织、M4 机器、M5 部署、M6–M12 未实现 | 功能远未达到"完整融合" | 按 `00-scope.md` 分期推进；每期更新本账数字 |
| 约 1,899 个 B 层测试行为点未移植 | 验收口径不足 | 按优先级逐模块锁定 |
| PostgreSQL 16 真机迁移未验 | SQL 方言差异可能潜伏 | 端到端阶段补 |
| ~~远端推送失败（HTTP 502 / Empty reply）~~ | 已闭合 | 代理恢复后重试成功，`9b65c18` 已推送到 `Project-Opic/opic-k8smanager` main |
| 私有 OSS 组件不可达 | 部署功能真实端到端无法验 | D-04 可配置端点 + 进程内桩 |
| C 的 SRS/DLD 原文不可得 | C 层规格只能靠 models/ 与 FORK-NOTES | 请老板提供仓库外 `../yaml/` 路径 |
