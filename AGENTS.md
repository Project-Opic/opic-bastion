# AGENTS.md — OPIC Bastion 工作记忆索引（Agent 开工先读本文件）

> 本文件是工作记忆的**索引层**（第二层）。原始记录见 `docs/sessions/`（编年体，只增不改）。
> 维护规则见站点 [工作记忆规范](https://project-opic.github.io/opic-bastion/contribute/session-log/)。

## 项目一句话

opic-bastion 是 OPIC 技术底座的堡垒机分支：零改写集成 next-terminal v3.10.3 前端，以独立 `/api/bastion` 裸数据契约承载 256 条端点，SSH/Telnet 走真实协议网关，身份与审计复用底座。

## 必读顺序（新会话开工前）

1. 本文件（索引）
2. 相关 ADR：`site/content/design/adr-00*/`
3. 相关 SPEC/DESIGN：`docs/specs/`
4. 手册：`site/content/docs/`（架构、快速开始、部署、运维、参考）

## 当前状态（2026-12-11 更新）

- ✅ 文档站上线（OINK 主题，GitHub Pages）：https://project-opic.github.io/opic-bastion/
- ✅ 浏览器回归 17/17 通过（含卡片点击与全站链接巡检）：`docs/test-reports/2026-12-11-site/report.md`
- ✅ SDD 流程生效：SPEC 模板、active 队列、Session Log、AGENTS.md 索引
- ✅ 511 个前端源文件、256 条端点、56 条错误码、SSH/Telnet 网关与 bastion schema 可用

## 关键取舍速查

| 主题 | 结论 | 出处 |
|---|---|---|
| 契约隔离 | 新建 `/api/bastion` 独立通道承载裸数据契约 | ADR-001 |
| 前端集成 | 源码级零改写 + 独立 Vite 子应用 + basename `/bastion` | ADR-002 |
| 持久化 | 真实表落 `bastion` schema，JSONB 兜底未建模资源 | ADR-003 |

## 已否决方案（勿重复提议）

- 把 next-terminal 裸数据契约塞进底座 `returnInfo` 信封（破坏 A 层回归）
- 改写 511 个参照前端源文件以适配底座（失去上游可对比性）
- 把堡垒机表并入 `otechbase` schema（迁移与权限边界混乱）
- 把闭源后端当规格反编译（不可得且不可维护）
- 对 RDP/VNC/录像等未实现能力伪造成功（验收必须诚实）

## 下一步方向（按优先级）

1. RDP/VNC/Guacamole 图形协议网关与录像回放
2. OIDC/LDAP/WebAuthn 等外部身份服务接入
3. 命令过滤、密码策略等逐字段领域规则补齐

## 会话索引

| 日期 | 主题 | 记录 |
|---|---|---|
| 2026-12-11 | 文档站上线 + SDD 流程建立 | `docs/sessions/2026-12-11-docs-bootstrap.md` |
| 2026-12-11 | 栏目卡片链接 404 排查与修复（OINK v1.7.0 尾斜杠根路径） | `docs/sessions/2026-12-11-card-links-fix.md` |
