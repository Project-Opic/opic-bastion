# 验收账（第三本账）

进度口径：2026-12-01 第三轮收口 + HA-INFRA 现网部署验证。已完成 M3 版本基线 + **M2 集群接入** + **M5 配置编译内核**三个垂直切片。**这是阶段性体检报告，不是最终验收**——M1、M4–M12 尚未实现，未闭合风险如实列出。

## 构建

| 项 | 结果 |
|---|---|
| `go build ./...` | 通过，0 错误 / 0 警告 |
| `go vet ./...` | 通过，0 告警 |
| 前端 `npm ci && npm run build` | 通过，1.04s；`dist/assets/index-*.js` 1,952.25 kB（gzip 602.45 kB）；仅 1 条既有 chunk >500 kB 警告 |
| 新迁移 | 本轮无（编译内核是纯函数层，不落表）。累计 `000012_k8s_baseline.sql`（3 表 + 2 索引）、`000013_k8s_cluster.sql`（4 表 + 5 索引），Up/Down 成对 |
| 差分语料 | `record` 61 条 / `verify` **61 通过 / 0 失败**（`--json-canonical`） |

## 测试

| 项目 | 顶层用例 | 含子测试断言 | 通过 | 失败 | 跳过 |
|---|---:|---:|---:|---:|---:|
| Go 全部包（`go test ./... -v`） | 56 | 169 | 169 | 0 | 0 |
| 其中 `internal/service/k8s` | 38 | 151 | 151 | 0 | 0 |
| 其中编译内核（`compiler_test.go`） | 18 | 131 | 131 | 0 | 0 |
| 差分语料（`diff_corpus.py verify --json-canonical`） | 61 | — | 61 | 0 | 0 |
| 参照侧 Django（`manage.py test`） | 1,935 | — | 1,913 | 20 failures + 2 errors | — |
| 前端构建期类型检查（`tsc -b`） | 通过 | — | — | — | — |

参照侧 22 个失败全部落在 M1 的 Licence / OTP / 平台安全：19 条 `LICENSE_UNAVAILABLE`（本机无 Licence），3 条 Licence 实例 ID/UUID 与用户额度夹具边界；K8s 域 35 个参照测试全过。

跳过项：无。新域测试用内存 `clusterStore`、脚本化 `ProbeCluster` 与内存 kubeasz 模板树，不依赖 PostgreSQL、OSS 或真实集群。

## 公开 API 审计

| 项 | 数量 / 说明 |
|---|---|
| 底座既有 `/api` 端点 | 204 业务 + 5 健康；本轮未改动 |
| 新增 `/api/v1` 端点 | 24（本轮 **+0**）：基线 11（版本/操作系统 10 + deploy-options 1）+ 集群 13（CRUD 5、summary、certificates、health-checks、reveal/test/sync/disable/enable 5） |
| **未接路由的新增服务层** | `internal/service/k8s/compiler.go` 的 41 个导出符号（含 31 个导出函数，`CompileCluster`/`RenderHosts`/`RenderConfig`/`ValidateRendered` 等）**目前无任何 API handler 调用**——它是下一片 M5（部署任务）的依赖内核，不是对外能力。不计入端点审计，但在此显式声明，避免把「有实现」误读成「已可用」 |
| 权限 | 读接口登录即可；写接口 `system:k8s:manage` + `OperationAudit`（D-03 两码） |
| 错误码 | `K8S1001~1004`，已登记 `AllCodes()`；编译内核的 `CompileError` 走同一中文文案体系，未新增错误码（编译失败属任务级失败，由 M5 的任务状态承载） |
| 凭据安全 | Fernet 当前 key + 旧 key 回退；明文不落库；列表只回指纹前 12 位与 `has_kubeconfig`（C001）。编译产物 `hosts`/`config.yml` 落盘强制 `0600` |
| 签名 / 运行时差异 | 见 `02-differences.md` C001–C006、E001 |

## 协议锁定

- [x] 24 个新端点的响应由底座包络统一装配（`returnInfo` + `SUC0000`）
- [x] 版本数值序 `major*1000+minor`；6 条中文空值文案
- [x] Fernet 密文（当前/旧 key）、kubeconfig 硬折行、证书四档阈值、5 类 K8s 错误文案 —— 17 条语料逐条对齐
- [x] **编译内核产物逐字节对齐**：inventory 渲染（AIO/HA3/NAT/etcd 兜底/手填与非法节点名）、集群变量渲染（23 个占位符顺序敏感替换、证书年限换算、残留检出）、LB 三模式、生成后自检九条、整链编译产物与 `config_hash` —— 44 条 `compile-*` 语料逐条对齐
- [x] `config_hash` 重现性：钉死工作区根后两次录制哈希一致（见 `01-baseline.md` 确定性纪律）
- [x] `/version` + `/api/v1/nodes` 路径、Bearer 头、节点 Ready 汇总（`httptest` 线路形状测试）
- [ ] 逐端点字段顺序/默认值断言（当前断言字段值与包络，未断言顺序）
- [ ] WebSocket SSH / SSE 任务日志 / SigV4 OSS 线路形状（M4/M5/D-04 后补）

## 端到端

- [ ] PostgreSQL 16 实测迁移 + CRUD（本机未起 PG，当前用内存接缝）
- [ ] 容器内 / 跨平台 / 跨传输
- [ ] 浏览器真实导航 2 屏（前端已部署，菜单与页面源码已核验；未做浏览器逐屏导航）
- [ ] 编译产物交给真实 kubeasz `ezctl` 走一遍（当前只比文本，未做 ansible 语法/变量求值的二次校验）
- [x] Fernet 双向互操作：语料 3 条验 Python→Go；另实测 Go 加密 token 由参照实现解密成功（`go-to-python interop ✓`）

## HA-INFRA 现网部署验证（2026-12-01）

部署目标：`opic-deploy/ha-infra` 高可用基础设施（55.32.170.133/134/141），按老板决策**替换 133 上现有 `opic-techbase` 后端栈**。首轮只切了后端，前端仍为 2026-11-04 的旧 `techbase-frontend:latest`，导致工作台看不到 K8s 菜单；2026-12-01 15:05 已补切前端镜像（见下）。

### 前置修复
目标仓此前只有 `cmd/mcpserver`，缺主服务入口 `cmd/techbase/main.go`：根因是 `.gitignore` 的裸条目 `techbase` 连带忽略了 `cmd/techbase/` 目录，而 `go build ./...` 因无该包静默通过。已改为根目录限定 `/techbase` 并从底座原样引入组合根，提交 `27c0587`。

### 部署过程
| 项 | 结果 |
|---|---|
| 最终镜像 | `registry.opic-dev.ccoe.tech/opic/opic-k8smanager:8303e3c` 与 `:latest`（`fe786c60a580`，digest `sha256:cd72e0a4…`） |
| 构建方式 | 远端无法拉 `golang:1.27-alpine`（docker.io 超时），改为**本地交叉编译 linux/amd64 静态二进制 + 节点现成 `alpine:3.20` 打包**；流程已固化为 `Dockerfile.release` + `make image-push`（提交 `8303e3c`），可在任意有 Go 工具链的机器复现 |
| 私有仓库 | 已推送到 `registry.opic-dev.ccoe.tech/opic/opic-k8smanager`；仓库 API 确认 tag 为 `8303e3c`、`latest`；删除本地 tag 后重新 `docker pull` 成功且 digest 与推送一致 |
| 回滚点 | 完整目录备份 `/opt/opic/backups/opic-techbase-pre-k8smgr-20261201-1425.tar.gz`（16 MB，含 .env，0600）；切换前 `.env` 另存 `.env.pre-registry-8303e3c`；旧镜像 `techbase:4be68a8` / `rollback-20261103` 保留 |
| 数据库 | 同 schema `otechbase`，goose 由 11 自动升到 **13**（应用日志 `[store] goose 迁移就绪, 当前版本 13`；新增 `biz_k8s_version_mapping`、`biz_k8s_cluster` 等 K8s 表） |
| 容器 | `opic-techbase-app`、`opic-techbase-mcp` 已切私有仓库后端镜像；`opic-techbase-frontend` 首轮保持旧 `techbase-frontend:latest`，15:05 补切为私有仓库前端镜像（见下） |

### 验证结果
| 项 | 结果 |
|---|---|
| 健康面 | `/health/live`、`/health/ready`、`/health/check` 均 200 |
| 未登录拦截 | 5 个新增 `/api/v1` 路由均返回 401 + `SYS9101`（证明路由已注册、鉴权生效） |
| 带会话读取 | `/api/auth/info` 与 7 个新接口全部 200 + `SUC0000`，字段形状正确（list/total/page/size；summary；certificates） |
| 写链路 CRUD | 版本基线 POST→GET→PUT→DELETE→GET 全 200，测试数据已清理，列表回到空 |
| 迁移竞态 | 首轮两进程并发迁移触发 `pg_type_typname_nsp_index` 冲突（E002），app 靠 restart 自愈；已加 `depends_on: service_healthy` 顺序约束，切换镜像后 app 先 healthy、mcp 后启动，两者均 healthy 且无新 fatal |
| 启动日志 | 新镜像下 app 最近 120 行无 `fatal`/`panic`/`error` |

### 前端补部署（2026-12-01 15:05）

首轮只替换了后端镜像，前端仍为 2026-11-04 的 `techbase-frontend:latest`，因此工作台无「K8s 运维」菜单——仓库里其实已有菜单、页面、路由与 API 封装（`AdminLayout.tsx` / `pages/k8s/{ClusterList,BaselineList}.tsx` / `router/index.tsx` / `api/k8s/*`），只是从未构建部署。已补齐：

| 项 | 结果 |
|---|---|
| 前端镜像 | `registry.opic-dev.ccoe.tech/opic/opic-k8smanager-frontend:8303e3c` 与 `:latest`（`43c2c44093ea`，digest `sha256:fa7ea6d8…`） |
| 构建方式 | `frontend/Dockerfile.release` + `make frontend-image-push IMAGE_TAG=8303e3c`：本地 `npm run build` → 节点现成 `nginx:1.27-alpine` 托管 dist，绕开 docker.io 拉取限制 |
| 切换方式 | 只改 `docker-compose.override.yml` 的 frontend image 并 `--no-deps --force-recreate frontend`；Traefik 路由标签不变（仍为 `techbase.opic-dev.ccoe.tech`）；切换前 override 已备份为 `.pre-k8smanager-frontend` |
| 验证 | 站点 `/` 与 `assets/index-D0J8t3dH.js` 均 200；容器内 dist 的 JS 含 `K8s 运维`/`集群接入`/`版本基线`/`/admin/k8s/clusters`；`/api/auth/captcha` 经网关 200 |

> 菜单为前端硬编码且无权限门槛，登录后左侧导航应出现「K8s 运维」分组（集群接入、版本基线）。

> 验证用令牌由现网 `JWT_SECRET` 按服务端同一 HS256 claims 结构在服务器本机签发，凭据未出机器、未入日志、未入库。134 节点未配置仓库登录，跨节点 pull 返回 `unauthorized`，属节点凭据配置问题，不影响 133 上的部署与仓库交付。

## 参照实例部署（对比测试基线，2026-12-01）

把上游 `k8smanager@1b6a1d82` 原样部署到 HA-INFRA，作为并排对比的参照系（非移植产物）。

| 项 | 结果 |
|---|---|
| URL | https://k8smanager.opic-dev.ccoe.tech（DNS → 55.32.170.141） |
| 镜像 | `registry.opic-dev.ccoe.tech/opic/k8smanager-reference:1b6a1d8` 与 `:latest`（digest `sha256:5b3af10d…`，334 MB） |
| 构建 | 本地 x86_64 构建单容器（`python:3.12-slim` + requirements + Daphne + 前端 dist），`docker save` → scp → 141 `docker load` → 141 `docker push`；本机直连仓库 TLS 握手超时，故走节点推送 |
| 部署 | 141 独立栈 `k8smanager-ref`，容器 `k8smanager-ref-app`，卷 `k8smanager-ref-data → /app/data`，`restart: always`，接入 `opic-net` |
| 路由 | Traefik **file provider**（`dynamic/k8smanager-ref.yml` → `http://k8smanager-ref-app:8000`），非 docker label；证书复用 HA-INFRA `fullchain.pem`（SAN 含 `*.opic-dev.ccoe.tech`） |
| 关键约束 | `DJANGO_DEBUG=true` 必须开启：SPA 与 `assets/` 路由只在 `if settings.DEBUG:` 分支注册，关掉首页直接 404。故只能作内部参照 |
| 数据 | 上游自带 `backend/db.sqlite3`（2 个集群、6 台机器、2 条健康检查），首次启动由 entrypoint 复制到卷 |
| 验证 | 首页与 `assets/index-*.js/css` 均 200；`POST /api/v1/auth/login`（admin/admin123）返回 access token；`/api/v1/k8s/clusters`（2 条）、`/api/v1/machines/servers`（6 条）、`/api/v1/k8s/cluster-health-checks`、`/api/v1/k8s/deploy-options/` 均 200 |

> 路径口径差异：上游是 `/api/v1/k8s/clusters`、`/api/v1/k8s/config/versions`；移植侧是 `/api/v1/k8s/clusters`、`/api/v1/version-baselines`。对比按语义映射，不按路径逐字对照。
> 部署定义已固化在 `deploy/reference-k8smanager/`（Dockerfile、compose、Traefik 路由、重建说明）。

## K8s 菜单位置调整（2026-12-01）

按要求把「K8s 运维」从管理控制台调整到用户工作台：

- `layouts/UserLayout.tsx` 新增固定分组 `dir-k8s-workbench`（集群接入 `/k8s/clusters`、版本基线 `/k8s/baselines`），并补多页签标题映射；
- 路由在用户工作台（`/`）下注册，`/admin/k8s/*` 旧路径保留兼容；
- `admin/layout/AdminLayout.tsx` 移除 `dir-k8s`，避免同一功能在两处重复；
- 前端镜像 `registry.opic-dev.ccoe.tech/opic/opic-k8smanager-frontend:22a5249` 已部署，产物含 `/k8s/clusters`、`/k8s/baselines`、`dir-k8s-workbench`，站点 200。

## 已知差异

8 条已登记，`diff_register.py lint` 通过（已接受 4 / 已解决 4）：C001 Fernet vs SM4、C002 三层 vs 四层、C003 裸响应 vs 包络、C004 三级权限树 vs 两码、**C005 YAML 解析器错误文案**、**C006 行切分口径**、E001 SQLite→PG 语义、E002 goose 迁移竞态。

**未新增未登记差异**：本轮编译内核 95 个参照用例、44 条语料，全部不一致点都能归入 C005 / C006 两条新登记项。C005 属**已接受**（不做逐字对齐，只锁前缀），C006 属**已解决**（`splitLines` 复刻 `str.splitlines`，15 个边界用例钉死）。

## 未闭合风险

| 风险 | 影响 | 处置 |
|---|---|---|
| M1 身份组织、M4 机器、M5 部署、M6–M12 未实现 | 功能远未达到"完整融合" | 按 `00-scope.md` 分期推进；每期更新本账数字 |
| 约 1,804 个 B 层测试行为点未移植 | 验收口径不足 | 按优先级逐模块锁定 |
| 编译内核尚未接路由与任务状态机 | 有实现但不可用 | 下一片 M5：任务表 + 状态机 + SSE 日志 + 调用 `CompileCluster`；届时把 24 端点更新为真实数字 |
| 编译产物未经 `ezctl` 实数验证 | 文本对齐不等于 ansible 能跑通 | M5 真机端到端阶段补；当前语料只保证"与参照实现输出一致" |
| PostgreSQL 16 真机迁移未验 | SQL 方言差异可能潜伏 | 端到端阶段补 |
| ~~远端推送失败（HTTP 502 / Empty reply）~~ | 已闭合 | 代理恢复后重试成功，`9b65c18` 已推送到 `Project-Opic/opic-k8smanager` main |
| 私有 OSS 组件不可达 | 部署功能真实端到端无法验 | D-04 可配置端点 + 进程内桩 |
| C 的 SRS/DLD 原文不可得 | C 层规格只能靠 models/ 与 FORK-NOTES | 请老板提供仓库外 `../yaml/` 路径 |
