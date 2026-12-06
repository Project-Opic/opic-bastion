# 参照物锁定与口径（阶段 1）

- 项目：**next-terminal v3.10.3 → opic-bastion「用户工作台·堡垒机管理」**
- 方向：`React 19 / TypeScript / Vite 8（next-terminal v3.10.3 前端，后端闭源）` → `Go 1.27 + React 19（opic-techbase 底座）`
- 建立日期：2026-12-05（老板拍板）
- 移植路径：**行为等价重写**（技能默认，老板确认）；非逐文件翻译、非推翻重写

## 1. 四个角色，不要混用

| 角色 | 仓库 @ commit | 指纹 | 用途 | 不可用于 |
|---|---|---|---|---|
| **唯一行为参照** | `https://github.com/next-terminal/next-terminal` @ `a43c7d83519bd9af3a80e3769f96e178aff9d29c`（tag v3.10.3，2026-10-18） | `reference-lock.json`（tree `52fea8dd…`，550 文件，dirty 0） | 18 个页面模块 / 511 个 src 文件 / 65 个 API 客户端 / 256 条端点 / 56 条中文错误码 / 10 组菜单所定义的可观察行为 | 不把闭源后端的实现细节当规格（不可得） |
| **目标底座** | `Project-Opic/opic-bastion` @ `59ce0deac40a805453cf4a614155684c685053c2` | 本地工作副本 | Go 1.27 + Gin + GORM + React 19 既有分层；A 层回归等价判据 | 不改写其 `returnInfo` 响应包络与 204 个既有端点 |
| **辅助对照（非参照）** | 本地 `http://192.168.3.200:8088/`（admin/admin） | 运行时实测：bundle 内写死 `"version":"1.3.9"` | 运维面交叉观察（129 个菜单权限点、`code:1` 包络、`X-Auth-Token`） | **不参与任何对标断言**：与 v3.10.3 是两个大版本，见 E004 |
| **服务端行为参照（2026-12-06 新增）** | 官方 v3.10.3 镜像 `dushixiang/next-terminal:latest-pg18` @ `sha256:334527005a9e…`（2026-10-19 构建） | `/api/branding` 与启动日志均回报 `"version":"v3.10.3"`，与锁定前端 tag 同版；隔离部署于 `/opt/next-terminal-v3`、端口 18088 | 导出真实 DB schema（68 表 / 788 列 / 237 索引 / 169 约束）；第二轮录制 22 条端点响应，第三轮补录 13 个静态端点 + create/session 语料 | 不反编译闭源二进制；不把运行时指标/产品文案当规格；不与 8088 的 v1.3.9 混用 |

> **老板决策（2026-12-05）**：参照物选 GitHub v3.10.3 前端（而非 8088 的 v1.3.9）；路径选行为等价重写；验收打到生产 192.168.3.200。
> 因此 8088 的 `code:1` / `X-Auth-Token` 语义一律不进入本实现。

## 2. 等价性口径：三层分账

| 层 | 对象 | 判据 | 验收方式 |
|---|---|---|---|
| A | 底座既有能力（204 端点 / 认证 / RBAC / 审计 / 工作流 / K8s 域） | 保持行为等价，不得回归 | `go build ./...`、既有测试、生产 `/health/live` |
| B | next-terminal v3.10.3 前端契约 | 裸数据成功响应；HTTP 非 2xx + `{message,code}` 失败响应；`PageData{items,total}`；204 无响应体；256 条端点全部可达；56 条错误码文案 | `bastion_test.go` 6 个用例 + `bastion-parity.py` 全量端点探测 |
| C | 集成胶水层（独立通道 / 独立 Vite 子应用 / SSO） | 无参照物，先写规格再实现 | `bastion-apply-seams.py`、`nginx.conf`、差异台账 C/T 系列 |

**录制纪律（2026-12-06 更新）**：参照后端自 **v2.0.0** 起闭源（上游 README 原文 `Note: Starting with v2.0.0, the backend code for this project is no longer open source.`）。为取得同版本服务端行为，按官方文档 `https://www.next-terminal.com/docs/install/` 在 192.168.3.200 **隔离部署**官方 v3.10.3 实例：`/opt/next-terminal-v3`、端口 **18088**、独立 compose 项目 `ntv3`、独立 PG18 数据卷；不覆盖 8088 的 v1.3.9 原生进程、80/443 的 Traefik 与 `/opt/next-terminal` 旧部署。此实例用于 ① `pg_dump --schema-only` 导出真实 DB schema（C013），② 完成 `/setup` 后录制 22 条端点响应作参照侧语料（C014）。**8088 仍不参与任何对标断言**（E004）。不反编译闭源二进制、不伪造 `.expected.json`；运行时指标模板递归零值化，不伪装真实数据。

## 3. 已确认决策

| 编号 | 决策 | 缘由 |
|---|---|---|
| D-01 | 参照物锁 `a43c7d8`（v3.10.3），不采用 8088 的 v1.3.9 语义 | 老板指定；两版响应包络不兼容 |
| D-02 | 前端源码级零改写集成，独立 Vite 子项目 + `basename=/bastion` | 依赖冲突（xterm 5.5 vs 6.0）与 React Router 单根限制；见 T001 |
| D-03 | 新建 `/api/bastion` 独立通道承载裸数据契约 | 底座 `returnInfo` 包络为 A 层回归硬约束；见 C001 |
| D-04 | 后端用 `bastion_entities` JSONB 通用表实现 `Api<T>` 六方法 | 参照后端闭源、多表结构不可得；见 C003 |
| D-05 | **SSH/Telnet 真实协议网关已按官方语料接入**；图形协议网关/录像与外部身份服务仍声明为真实缺口，不伪装成功 | E002 由 gap 收口，剩余缺口重划为 E005 + E003 |
| D-06 | 隔离部署官方 v3.10.3 实例取得真实 schema 与行为语料，不覆盖现有部署 | 8088 / 80 / 443 / 5432 均已被占用；见 C013 / C014 |
| D-07 | 真实表落独立 `bastion` schema；39/52 资源组路由真实表，13 组保留 JSONB 兜底 | 避免与底座 `otechbase` 表冲突；C003 升级，迁移 `000020` |
| D-08 | 所有实体响应按真实 schema **补齐全部列**（缺值取类型零值 / DB 默认 / 官方语料语义默认），NULL 不得从 JSON 中消失 | 官方 create/get 实测返回完整对象；`defaults_gen.go` 为读写共同基准，C017 |
| D-09 | 凭据只在 HTTP 响应层脱敏，DB 保留真实值供 SSH 网关；编辑表单的 `******` 占位符不得回写 | 官方 `/admin/assets` 返回 `password:"******"`；E002 网关需要明文私钥 |

## 4. 保守假设（未明确项，按此执行，需改则回写本文件）

- **持续同步**：一次性移植；但 `reference_lock.py check` 与端点契约生成脚本保留，日后跟进上游时先跑 check 再决策。
- **凭据**：子应用 `/login` 接受 admin/admin（老板给定的参照实例凭据）；生产建议改由工作台 SSO Bearer 直达，弱口令风险写入验收账。
- **数据面**：生产 PG16 schema 沿用 `otechbase`；新增迁移从 `000019` 起，不改历史迁移。
- **许可证**：参照前端 `frontend/bastion/LICENSE` 经核对为**标准 Apache-2.0**（`Copyright 2025 dushixiang`，无附加限制条款；2026-12-06 复核更正，此前误记为「自定义条款/非标准开源许可」）。上游 README 另要求使用前阅读并同意 LICENSE，且后端自 v2.0.0 起闭源；本移植保留原始 LICENSE，法务确认前仍不对外分发该子目录（保守策略，非许可禁止）。

## 5. 编号体系

沿用技能默认前缀：`C` 核心语义 / API 契约；`T` 前端与集成形态；`E` 环境、进程、外部依赖。

## 6. 纪律

> **每次动工前先跑 `reference_lock.py check`。漂移了先决策，再动手。**

```bash
python3 ~/.workbuddy/skills/cross-lang-porting/scripts/reference_lock.py check \
  --repo ../next-terminal-ref --dest porting-bastion/reference-lock.json
```

漂移后必须完成三件事：① 明确跟进到哪个 commit；② 列出受影响语义范围；③ 逐项回审实现，统一混用之处。

## 7. 漂移记录

| 日期 | 从 | 到 | 影响范围 | 处置 |
|---|---|---|---|---|
| 2026-12-05 | — | `a43c7d8` | 首次锁定 | check 通过（dirty 0） |

**第三轮录制补充（2026-12-06）**：逐页自测又从同一官方实例录得 13 个静态端点（access-logs 统计 7、部门/资产树、操作日志选项、portal 数据库资产/db-proxy、MFA 检查），以及 `POST /admin/assets`（含缺字段场景）与 `POST/GET /portal/sessions` 的真实响应。它们分别成为 `defaults_gen.go`、`static_shapes_gen.go` 与 `gateway.go` 的形状依据；取 schema/HTTP 语料，**不反编译闭源二进制**的纪律不变。
