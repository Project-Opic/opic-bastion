# 上游 PR 与 Fork 追补指引

本文说明三件事:①如何把控制台补全提到上游 `opic-techbase`;②Fork(如 `opic-ign`)如何追补这些功能;
③两类操作的检查清单与常见合并点。

对应脚本:

| 脚本 | 作用 |
|---|---|
| `scripts/prepare-upstream-pr.sh` | 生成上游 PR 分支(默认剥离本体七模型 `models/`) |
| `scripts/sync-from-upstream.sh` | Fork 按路径清单追补控制台增量(dry-run / merge / apply) |

---

## 一、提 PR 到上游 opic-techbase

### 1. 为什么必须先删 `models/`

`models/`(m1 对象/m2 行为/m5 主体/m6 流程/mu 屏幕 + `manifest.json`)是本仓携带的
**客户管理本体建模内容**,由 `ontology.Load()` 读取,用于种子里的流程定义与 meta 接口。
控制台补全(五大模块 + 租户)与它没有依赖关系,提到上游时应剥离,避免把 OPIC 业务示例混进底座。
已验证:删除 `models/` 后 `ontology.Load()` 返回空注册表,流程定义种子为空,应用正常启动。

### 2. 一条命令

```bash
scripts/prepare-upstream-pr.sh            # 默认:只删 models/
scripts/prepare-upstream-pr.sh --strip-customer   # 额外删客户申请/审批工作台演示(需人工复核)
scripts/prepare-upstream-pr.sh --branch feat/console-completion --remote origin
```

脚本依次:前置检查(工作区干净)→ 建分支 → `git rm -r models` → 清理文档表述 →
构建校验(`go build` / `go vet` / `npm run build`)→ 生成 `PR_DESCRIPTION.md` 并提交。
脚本**不会 push、不会动远端**。

### 3. 推送与建 PR

```bash
git push <remote> feat/console-completion
gh pr create --repo <owner>/<repo> --base main --head <you>:feat/console-completion \
  --title "feat(console): 控制台五大模块补全 + 租户管理" --body-file PR_DESCRIPTION.md
```

没有 `gh` 就用浏览器:
`https://github.com/<owner>/<repo>/compare/main...<you>:feat/console-completion?expand=1`

### 4. PR 自检清单

- [ ] 迁移 `000005`/`000006`/`000007` 是否需要在统一 DDL 窗口执行(生产库)
- [ ] 全部新端点挂 `system:manage`,与上游权限模型是否一致
- [ ] 菜单种子是否与上游 `sys_resource` 的父节点匹配
- [ ] 租户仅账号归属边界、业务数据未隔离(已在 `docs/CONSOLE-COMPLETION.md` 注明)
- [ ] 是否保留客户申请演示(默认保留)

---

## 二、Fork(opic-ign)追补

### 1. 思路

Fork 会长出自己的业务代码(客户/流程/审批种子都变了),**直接 merge 会把你自己的改动覆盖**。
因此用「按路径清单搬增量」:新增文件原样取;高冲突文件(布局/路由/中间件)走三方合并人工核对。

### 2. 一条命令

```bash
# 只看差异(不改文件)
scripts/sync-from-upstream.sh --upstream https://github.com/opic-infra/opic-techbase-demo.git --ref main --dry-run

# 推荐:三方合并(保留本地改动、有冲突会停下)
scripts/sync-from-upstream.sh --upstream git@github.com:opic-infra/opic-techbase-demo.git --merge

# 危险:覆盖本地这些路径上的改动(几乎不用)
scripts/sync-from-upstream.sh --upstream ... --apply
```

### 3. 六个合并点(脚本已检测/提示,需人工确认)

| # | 合并点 | 处理 |
|---|---|---|
| 1 | 迁移序号占用 | 若 fork 已用了 000005-000007,把我们的迁移改名(000007→000008)并同步 `goose_db_version` |
| 2 | 权限码 | 增量全部要求 `system:manage`;fork 权限前缀不同则改 `internal/api/routes.go` 的挂载 |
| 3 | 菜单种子 | 迁移按 `code` 幂等插入,需确认 fork 的 `sys_resource` 有 `menu-system` 等父节点 |
| 4 | `AdminLayout.tsx` / `router/index.tsx` | 高冲突:以 fork 现有菜单结构为准,逐个合并双方新增项 |
| 5 | `operation_audit.go` | 必须采用 `io.MultiReader` 版本(修复 4KB 请求体截断),否则长文档写不进去 |
| 6 | schema | fork 的 `database.schema` 可不同,goose 跟随 schema,无需改迁移 |

### 4. 追补后必做

1. `go build ./... && go vet ./...`
2. `cd frontend && npm run build`
3. 启动确认 goose 版本递增、`/health/ready` = ready
4. 逐个 GET `/api/admin/depts`、`/tenants`、`/monitor/server`、`/cs/stats`、`/ai/agents` 验证数据
5. 用非管理员账号确认 `/api/admin/tenants` 返回 403(权限未被放宽)

> 提示:增量只依赖 PostgreSQL,不引入 Redis/NATS/Temporal 新依赖;未启用 Redis 时也能正常使用
> (但 Redis 已配置却故障时会失败闭合,这是预期行为)。
