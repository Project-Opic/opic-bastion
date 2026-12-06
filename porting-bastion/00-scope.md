# 范围裁剪清单（阶段 0）

老板要求「全部功能完整移植」，因此**不做功能裁剪**，只声明实现深度与分期。

## 规模事实（2026-12-05 实测，非估算）

| 来源 | 可观察行为资产 | 数量 |
|---|---|---|
| 参照前端 `src/` | TS/TSX 源文件 | 511（已 511/511 复制进 `frontend/bastion/src`） |
| 参照前端 | 页面模块 | 18（access / accessrequest / account / agent / ai / assets / audit / authorised / dashboard / dbproxy / facade / gateway / identity / networkpolicy / sysconf / sysops 等） |
| 参照前端 | API 客户端 | 65（`src/api/*.ts`） |
| 参照前端 | REST 端点 | 256（`porting-bastion/endpoint-inventory.json`） |
| 参照前端 | Gin 可分发路径形状 | 245 |
| 参照前端 | 菜单分组 / 菜单键 | 10 组 / 49 键（工作台入口 10 组全量复刻） |
| 参照前端 | 中文业务错误码 | 56（`locales/zh-CN.json` → `errcodes_gen.go`） |
| 参照前端 | 行为级测试 | 9 个文件（8 × `.test.mjs` + 1 × `nt_api_test.py`），已随源码复制 |
| 目标底座 | 既有 `/api` 端点 | 204（A 层回归基线，零改动） |
| 目标底座 | 既有迁移 | 18（新增 `000019`） |

## 一、必须有（全量，按实现深度分档）

| 档 | 模块 | 行为来源 | 验收判据 | 状态 |
|---|---|---|---|---|
| B1 | 前端 511 个源文件、18 个页面模块、10 组菜单 | 参照前端源码 | 源码集合 511/511、Vite 构建产物含 `/bastion/assets/` 前缀 | 已落地 |
| B2 | 256 条端点全部可达（含 245 条路径形状） | `src/api/*.ts` | `TestEndpointCoverage` + `bastion-parity.py` 无 40400 / 无 5xx | 已落地 |
| B3 | HTTP 契约：裸数据、204、分页、错误包络、56 错误码 | `src/api/core/*` + `zh-CN.json` | 6 个 Go 行为测试 + 在线精确断言 | 已落地 |
| B4 | 管理面 CRUD 真实持久化（资产/凭据/用户/角色/策略/存储/审计等通用实体） | `Api<T>` 基类六方法 | CRUD 往返测试 + 生产 PG16 JSONB 表 | 已落地 |
| B5 | 登录 / 账号 / 品牌 / 许可证 / 菜单 / 仪表盘 / 监控 / 设置等静态端点 | 各 API 客户端 TS 类型 | `TestSpecialEndpointsParity` | 已落地 |
| B6 | 用户工作台「堡垒机管理」菜单 + nginx 子路径 + 双 SPA 镜像构建 | 目标底座集成约束 | 主前端 `npm run build`、nginx `/bastion/` fallback、Dockerfile 双 builder | 已落地 |
| B7 | 编译、生产部署、在线对标自测试 | 老板指令 | `go build` / `go test` / 两个 `npm build` / `make deploy-prod` / parity 报告 | 已落地：部署 EXIT=0、goose v19、线上 11/11 断言 PASS（详见 `03-acceptance.md`） |

## 二、可以后补（不阻塞主链路，列入交付清单）

| 项 | 原因 | 计划 |
|---|---|---|
| 真实 SSH/RDP/VNC/Telnet/Guacamole 协议网关与录像回放 | 需 guacd 与协议栈，非参照前端可观察行为 | E002 单一接缝替换 |
| OIDC / WebAuthn / LDAP / 短信 / 邮件 / 企微 / AI 模型 / Agent 网关 | 需外部凭据与第三方服务 | E003 按端点表逐个替换 |
| 逐字段的领域校验与业务规则（密码策略、授权策略计算、命令过滤规则） | 参照后端闭源，规则不可观察 | 凭据与规格到位后按前端表单校验规则补齐 |
| 四套主题逐像素对齐、PWA 图标 | 优先级低于功能等价 | T 系列后续收敛 |

## 三、明确不做（已决策边界，不是遗漏）

| 项 | 决策依据 |
|---|---|
| 不采用 8088 的 `code:1` / `X-Auth-Token` 语义 | D-01 / E004：参照物是 v3.10.3 |
| 不改底座统一响应包络 `returnInfo` / `SUC0000` | A 层回归等价硬约束（C001） |
| 不把 511 个 TS 文件逐段翻译成 Go/React 等价代码 | 源码级集成保真度更高，且避免 80% 后崩塌（T001） |
| 不伪造参照侧 `.expected.json` 差分语料 | 参照后端闭源，无可运行实现可录制（C004，01-baseline 覆盖缺口） |
| 不把动作类端点伪装成「真实执行成功」 | 501 / 契约形状显式返回，失败可诊断 |

## 四、分期不等于缩水

每一期结束时 `01-baseline.md` 与 `03-acceptance.md` 都更新到当期数字；未闭合项在验收账「未闭合风险」里显式列出，不假装完成。
