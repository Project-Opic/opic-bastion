# 参照物锁定与融合口径

- 项目：**opic-k8smanager**
- 方向：`Python 3.12 / Django 4.2 + Vue 3 (k8smanager)` → `Go 1.27 + React 19 (opic-techbase 底座)`
- 建立日期：2026-11-30（老板拍板）/ 台账生成 2026-12-01
- 目标仓：`https://github.com/Project-Opic/opic-k8smanager`（私有，尚未创建；本地工作目录已就位）

## 1. 三个角色，不要混用

融合工程没有单一参照物，因此把"参照"拆成三个**角色不同**的来源。角色混用是本工程最大的风险。

| 角色 | 仓库 @ commit | 指纹文件 | 用途 | 不可用于 |
|---|---|---|---|---|
| **A 行为参照基线** | `Project-Opic/opic-k8s@main` `4be68a83d322c7dfbbe9d1451851517c9e49c363` | `reference-lock.json` | 底座既有行为的回归等价判据：204 业务端点、JWT+RBAC、审计、监控、Temporal、MCP 20 工具、49 表 / 11 迁移 | 不作为 K8s 域功能的行为来源（main 是干净底座，无 K8s 域代码） |
| **B 行为规格源** | `liuhaixiao837-collab/k8smanager@main` `1b6a1d82ac46b07e71137f18172ec3dfa6ef50c8` | `reference-lock-k8smanager.json` | 94 个路由声明、1919 个测试方法、62 个 Vue 页面、88,465 行 Python 所定义的可观察行为；B 层等价判据 | 不把 Python/Vue 源码结构当目标架构（目标是 Go/React 分层） |
| **C 规格参考资料** | `Project-Opic/opic-k8s@feat/k8s-domain` `9fc0a1e34732271663b4d4ccb43919923b250623` | `reference-lock-spec.json` | 本机实际可得：`models/` 七模型 YAML、`FORK-NOTES.md` 的 `IF-*` / `DEV-*` 编号与差异先例、代码注释、`scripts/e2e/` 脚本 | **不作为行为参照**，其 56 个端点/11 页面/9 迁移的代码不继承；不复制其实现到本仓 |

> 老板决策（2026-11-30）：**基线选 main 干净底座，不选 feat/k8s-domain**。因此 K8s 域代码全部自建；C 只提供规格文档与先例。若日后发现 C 的设计资产与 B 的可观察行为冲突，**以 B 为准**并在差异台账登记。
>
> **可得性核查（2026-11-30）**：C 的 SRS/DLD 原文在其仓库外的 `../yaml/` 目录，本机 worktree 中**不可得**；本工程不凭记忆补写规格，只用上表列出的仓内资产。需要 SRS/DLD 原文时请老板提供该文件路径。

## 2. 等价性口径：三层分账（老板确认）

| 层 | 对象 | 判据 | 验收方式 |
|---|---|---|---|
| A | opic-k8s 底座既有能力 | 保持行为等价，不得回归 | 既有测试 + 线路形状测试 + `/api` 与 `/health` 契约 |
| B | k8smanager 的 K8s 域功能 | 在 Go/React 栈上行为等价：API 语义、状态机、错误文案、数据字段、审计口径 | 1919 个测试方法按行为级移植 / 改写；差分语料由 k8smanager 实测录制 |
| C | 融合胶水层 | 无参照物，先写规格再实现 | 规格来自 C 的 SRS/DLD + 本台账 `00-scope.md`；每条设计取舍登记差异 |

**B 层录制纪律**：语料必须由 k8smanager 参照实现实际运行生成；`diff_corpus.py record` 用参照实现，`verify` 用新实现。SKILL.md 阶段 3 那句"运行新实现录 expected"是笔误，脚本 `diff_corpus.py:115` 自带警告。

## 3. 已确认决策

| 编号 | 决策 | 缘由 | 影响 |
|---|---|---|---|
| D-01 | 基线用 main `4be68a8`，不继承 feat 分支代码 | 老板指定 | K8s 域自建；C 仅作规格资料 |
| D-02 | 三层分账等价口径 | 老板确认 | 验收分 A/B/C 三组，分别出数字 |
| D-03 | 保持两码权限 `system:k8s:query/manage`，三级权限树登记为已接受差异 | 老板确认；避免破坏底座 RBAC 与前端 | k8smanager 菜单/页面/按钮三级授权不实现，差异入账 |
| D-04 | kubeasz 组件走可配置 OSS 端点 + 进程内 S3 桩 | 老板确认；组件在作者私有阿里云 OSS | 部署功能不因组件不可达而阻塞，端到端用桩验证 |

## 4. 保守假设（老板未明确项，按此执行，需改则回写本文件）

- **持续同步**：跟随 `opic-k8s@main` 做周期性漂移检查（每次动工前 `check`）；`k8smanager` 冻结为一次性规格源，不跟上游；`feat/k8s-domain` 只锁 commit 取规格，不跟分支。
- **仓库可见性**：私有。两个来源仓均明确私有（C 的 FORK-NOTES §9 写"禁止改为公开"）。
- **许可证**：底座 Mulan PSL v2 与源码 Apache-2.0 的融合归属，按底座 Mulan PSL v2 发布，Apache-2.0 部分保留原始版权与许可声明（`NOTICE` 中逐项列明）。此项为保守假设如需法律确认请老板指定。
- **目标栈版本**：Go 1.27.4（`feat` 分支已修 GO-2026-6859）、React 19 / Ant Design 6、PostgreSQL 16、Redis 8、NATS 2.14.7、Temporal 1.29.0。沿用底座 Dockerfile 锁定版本，不擅自升级。
- **范围**：按老板"功能完整融合"执行全量，不裁剪功能；分期交付但目标不缩水。

## 5. 编号体系

沿用技能默认前缀，首页登记，不事后追加含义：

| 前缀 | 范围 |
|---|---|
| `C` | 核心语义 / 数据模型 / API 行为差异（含融合胶水层） |
| `T` | 终端 / UI / 渲染差异（四套主题、终端交互、页面布局） |
| `E` | 环境 / 进程 / 远程执行差异（SQLite→PG、私有 OSS、Worker、SSH） |

## 6. 纪律

> **每次动工前先跑 `reference_lock.py check`，三份都要跑。漂移了先决策，再动手。**

```bash
S=/Users/ccoe/.workbuddy/skills/cross-lang-porting/scripts
B=/Users/ccoe/Documents/opic-ai
T=$B/opic-k8smanager
python3 $S/reference_lock.py check --repo $B/opic-k8s-src   --dest $T/porting/reference-lock.json
python3 $S/reference_lock.py check --repo $B/k8smanager-src --dest $T/porting/reference-lock-k8smanager.json
python3 $S/reference_lock.py check --repo $B/opic-k8s-spec  --dest $T/porting/reference-lock-spec.json
```

漂移后必须完成三件事：
1. 明确本次跟进到哪个 commit
2. 列出受影响的语义范围（分别按 A/B/C 层）
3. 逐项回审受影响的实现，统一混用之处，更新本文件并记录下表

## 7. 漂移记录

| 日期 | 角色 | 从 | 到 | 影响范围 | 处置 |
|---|---|---|---|---|---|
| 2026-11-30 | 全部 | — | 4be68a8 / 1b6a1d82 / 9fc0a1e | 初始锁定 | 三份 `check` 全绿 |

## 8. 目标仓历史处理（不可忽略的可追溯性说明）

直接推送底座浅克隆历史时，GitHub 报 `remote: fatal: did not receive expected object 7c988424` / `remote unpack failed: index-pack failed`——与 C 的 `FORK-NOTES.md` §10.1 记录的不可达对象事故完全一致。

处置：目标仓 `Project-Opic/opic-k8smanager` 以**单个干净 root commit** `a7f4c50` 起始（2026-11-30 推送成功，私有），**不继承底座历史**。底座来源的可追溯性由 `reference-lock.json` 的完整 commit hash `4be68a83d322c7dfbbe9d1451851517c9e49c363` + tree hash 承担，不依赖 git 历史链。旧 `.git` 备份留在 `/tmp/opic-k8smanager-git-backup-*`，仅供本机回溯，不入仓。
