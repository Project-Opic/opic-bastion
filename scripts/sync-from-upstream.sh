#!/usr/bin/env bash
# 从 opic-techbase-demo 追补「管理控制台增量」到 fork(如 opic-ign)
#
# 适用场景:fork 已经长出大量自己的业务代码,不能简单 merge,需要把控制台补全
# (五大模块 + 租户 + 安全加固)按"路径清单"搬过去。
#
# 用法:
#   scripts/sync-from-upstream.sh [--upstream <url|remote>] [--ref <ref>]
#                                [--dry-run|--apply|--merge]
#
#   --upstream  上游地址或已配置的 remote 名(默认 https://github.com/opic-infra/opic-techbase-demo.git)
#   --ref       上游分支/commit(默认 main)
#   --dry-run   只打印将要同步的清单与差异统计(默认)
#   --apply     用 `git checkout <ref> -- <paths>` 覆盖本地这些路径(谨慎:会丢弃 fork 在这些路径上的改动)
#   --merge     走 `git merge --no-commit --no-ff`,保留三方合并与冲突标记(推荐)
#
# 合并点(脚本不会自动处理,需人工确认):
#   1. migrations 序号:若 fork 已占用 000005-000007,需重命名后再合
#   2. 权限码:增量全部挂 system:manage;fork 权限前缀不同时要改 routes.go
#   3. 菜单种子:migration 内按 code 幂等插入,需确认 fork 的 sys_resource 有对应父节点
#   4. AdminLayout.tsx / router/index.tsx 是高冲突文件,合并后必须人工核对菜单与路由
#   5. schema:fork 的 database.schema 可不同,goose 迁移跟随 schema,无需改动
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

UPSTREAM_URL="https://github.com/opic-infra/opic-techbase-demo.git"
REF="main"
MODE="dry-run"
while [[ $# -gt 0 ]]; do
  case "$1" in
    --upstream) UPSTREAM_URL="$2"; shift 2 ;;
    --ref) REF="$2"; shift 2 ;;
    --dry-run) MODE="dry-run"; shift ;;
    --apply) MODE="apply"; shift ;;
    --merge) MODE="merge"; shift ;;
    -h|--help) sed -n '2,20p' "$0"; exit 0 ;;
    *) echo "未知参数: $1" >&2; exit 2 ;;
  esac
done

# ---- 控制台增量路径清单(fork 侧同名路径将被同步)----
PATHS=(
  # 后端:新增 handler/service/middleware
  internal/api/adminconsole/org.go
  internal/api/adminconsole/resp.go
  internal/api/adminconsole/monitor.go
  internal/api/adminconsole/cs.go
  internal/api/adminconsole/aicenter.go
  internal/api/adminconsole/tenant.go
  internal/service/org.go
  internal/service/monitor.go
  internal/service/monitor_job.go
  internal/service/cs.go
  internal/service/aicenter.go
  internal/service/tenant.go
  internal/middleware/body_limit.go
  internal/middleware/trace.go
  # 迁移
  migrations/000005_console_completion.sql
  migrations/000006_monitor_metric_retention.sql
  migrations/000007_tenant.sql
  # 前端:API 层 / 页面 / 组件 / 布局 / 路由
  frontend/src/api/org.ts
  frontend/src/api/monitor.ts
  frontend/src/api/cs.ts
  frontend/src/api/ai.ts
  frontend/src/api/tenant.ts
  frontend/src/admin/pages/system
  frontend/src/admin/pages/msg
  frontend/src/admin/pages/monitor
  frontend/src/admin/pages/cs
  frontend/src/admin/pages/ai
  frontend/src/admin/components/CrudPage.tsx
  frontend/src/admin/components/TrendChart.tsx
  frontend/src/admin/layout/AdminLayout.tsx
  frontend/src/router/index.tsx
  frontend/nginx.conf
)
# 需要人工三方合并的高冲突文件(apply 模式会跳过并向确认)
CONFLICT_PRONE=(
  internal/middleware/operation_audit.go
  internal/api/routes.go
  cmd/techbase/main.go
  internal/service/seed.go
  frontend/src/admin/pages/Dashboard.tsx
  pkg/token/token.go
  pkg/redisx/redis.go
)

REMOTE_ALIAS="upstream-techbase"
echo "==> 0. 准备上游"
if git remote get-url "$UPSTREAM_URL" >/dev/null 2>&1; then
  REMOTE_ALIAS="$UPSTREAM_URL"     # 传入的是已存在的 remote 名
else
  if ! git remote get-url "$REMOTE_ALIAS" >/dev/null 2>&1; then
    git remote add "$REMOTE_ALIAS" "$UPSTREAM_URL"
  fi
fi
git fetch -q "$REMOTE_ALIAS" "$REF"
UP="$REMOTE_ALIAS/$REF"
echo "    上游: $UP"

echo "==> 1. 迁移序号冲突检测"
for m in migrations/000005_console_completion.sql migrations/000006_monitor_metric_retention.sql migrations/000007_tenant.sql; do
  if [[ -f "$m" ]] && git cat-file -e "$UP:$m" 2>/dev/null; then
    if ! git diff --quiet "$UP" -- "$m" 2>/dev/null; then
      echo "    ⚠ $m 本地与上游不一致 → 需重命名迁移序号后再合并"
    fi
  fi
done

echo "==> 2. 路径清单(${#PATHS[@]} 项)+ 冲突高发(${#CONFLICT_PRONE[@]} 项)"
existing=(); missing=()
for p in "${PATHS[@]}"; do
  if git cat-file -e "$UP:$p" 2>/dev/null; then existing+=("$p"); else missing+=("$p"); fi
done
echo "    上游存在: ${#existing[@]} 项"
[[ ${#missing[@]} -gt 0 ]] && printf '    上游没有(跳过): %s\n' "${missing[@]}"

echo "==> 3. 差异统计"
git diff --stat "$UP" -- "${existing[@]}" 2>/dev/null | tail -5 || true

case "$MODE" in
  dry-run)
    echo "==> dry-run 结束(未改动任何文件)。确认后使用 --merge(推荐)或 --apply"
    ;;
  apply)
    echo "==> 覆盖同步(apply)"
    git checkout "$UP" -- "${existing[@]}"
    echo "    已用上游版本覆盖上述路径;请执行 go build ./... && (cd frontend && npm run build)"
    echo "    以及数据库 goose up,再跑 E2E"
    ;;
  merge)
    echo "==> 三方合并(merge)"
    git merge --no-commit --no-ff "$UP" || {
      echo ""
      echo "合并有冲突,常见处理:"
      echo "  - AdminLayout.tsx / router/index.tsx:以我们这边菜单结构为准,逐个保留双方新增项"
      echo "  - routes.go:把 <SECRET_715112da> (g .*=...) 挂进同一个 g 子组"
      echo "  - operation_audit.go:必须采用上游的 MultiReader 版本(修复 4KB 截断)"
      echo "  - migrations:序号冲突时改名(000007 → 000008)并同步 goose_db_version"
      echo "解决后: git add -A && git commit"
      exit 3
    }
    echo "    合并干净;请人工核对菜单/路由后提交"
    ;;
esac

cat <<NEXT

==> 合并后必做检查清单
  1. go build ./... && go vet ./...
  2. cd frontend && npm run build
  3. 启动服务确认 goose 迁移版本递增到目标值(/health/ready = ready)
  4. 跑控制台 E2E(api_key: 登录后逐个 GET /api/admin/{depts,tenants,monitor/server,cs/stats,ai/agents})
  5. 检查权限:非管理员访问 /api/admin/tenants 必须 403
NEXT
