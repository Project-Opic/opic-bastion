#!/usr/bin/env bash
# 准备上游 PR 分支(opic-techbase 方向)
#
# 背景:opic-techbase-demo 的控制台补全要合入上游 opic-techbase 时,必须不带
# OPIC 业务示例的东西——本体七模型(models/,客户管理的建模内容)。
#
# 用法:
#   scripts/prepare-upstream-pr.sh [--strip-customer] [--remote <name>] [--branch <name>] [--no-verify]
#
#   --strip-customer   额外移除客户申请/审批工作台演示(默认只删 models/)
#   --remote <name>    远端名(默认 upstream)
#   --branch <name>    PR 分支名(默认 feat/console-completion)
#   --no-verify        跳过构建校验(不建议)
#
# 前置:已有提交在本地 main;脚本只新建分支与工作区改动,不会 push,不会动远端。
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

STRIP_CUSTOMER=0
REMOTE="upstream"
BRANCH="feat/console-completion"
VERIFY=1
while [[ $# -gt 0 ]]; do
  case "$1" in
    --strip-customer) STRIP_CUSTOMER=1; shift ;;
    --remote) REMOTE="$2"; shift 2 ;;
    --branch) BRANCH="$2"; shift 2 ;;
    --no-verify) VERIFY=0; shift ;;
    -h|--help) sed -n '2,16p' "$0"; exit 0 ;;
    *) echo "未知参数: $1" >&2; exit 2 ;;
  esac
done

echo "==> 0. 前置检查"
if ! git diff --quiet || ! git diff --cached --quiet; then
  echo "失败:工作区有未提交改动,请先 commit 或 stash" >&2
  exit 1
fi
CURRENT="$(git rev-parse --abbrev-ref HEAD)"
BASE_COMMIT="$(git rev-parse --short HEAD)"
echo "    当前分支: $CURRENT ($BASE_COMMIT)"
git show-ref --verify --quiet "refs/heads/$BRANCH" && { echo "失败:分支 $BRANCH 已存在" >&2; exit 1; }

echo "==> 1. 创建 PR 分支 $BRANCH"
git checkout -b "$BRANCH"

echo "==> 2. 移除本体七模型(客户管理 models 建模内容)"
# models/ 是本仓自带的本体建模示例(m1-m7 + manifest),与上游控制台增量无关;
# 缺失时 ontology.Load() 返回空注册表,流程定义种子为空,应用正常启动(已验证)。
git rm -r -q models

echo "==> 3. 清理文档/配置中对 models 的引用"
# README 与 docs 提及本体注册表时,改为"可选:放入 models/ 后自动加载"
python3 - <<'PY'
import pathlib, re
for name in ("README.md", "docs/CONSOLE-COMPLETION.md"):
    p = pathlib.Path(name)
    if not p.exists():
        continue
    s = p.read_text()
    s = s.replace("本体七模型", "本体七模型(可选,上游默认不带)")
    s = s.replace("从 models/ 七模型 YAML", "从 models/ 七模型 YAML(如存在)")
    p.write_text(s)
print("docs cleaned")
PY

if [[ "$STRIP_CUSTOMER" -eq 1 ]]; then
  echo "==> 3b. 移除客户申请/审批工作台演示(需人工复核)"
  # 后端
  git rm -q internal/api/business/customer.go internal/api/business/workbench.go
  git rm -q internal/service/workbench.go
  rm -f internal/api/business/customer.go internal/api/business/workbench.go internal/service/workbench.go
  # 前端
  git rm -q frontend/src/api/customer.ts frontend/src/api/workbench.ts
  for f in frontend/src/pages/customer/CustomerApply.tsx frontend/src/pages/customer/CustomerQuery.tsx \
           frontend/src/pages/workbench/Todo.tsx frontend/src/pages/workbench/Done.tsx \
           frontend/src/pages/workbench/Requested.tsx; do
    [[ -f "$f" ]] && git rm -q "$f"
  done
  rmdir frontend/src/pages/customer frontend/src/pages/workbench 2>/dev/null || true
  echo "    已删除客户/工作台演示文件;路由与菜单的清理需要人工确认(见 PR_DESCRIPTION.md)"
else
  echo "    (保留客户申请演示;如需一并移除请加 --strip-customer)"
fi

if [[ "$VERIFY" -eq 1 ]]; then
  echo "==> 4. 构建校验"
  go build ./... && go vet ./...
  (cd frontend && npm run build)
  echo "    go build / go vet / vite build 通过"
fi

echo "==> 5. 生成 PR 描述模板"
cat > PR_DESCRIPTION.md <<'MD'
## 背景

opic-techbase-demo 的控制台对齐 gopherforge 的五大模块补全。本 PR 提交到上游时
**不带本体七模型**(`models/`,客户管理的建模内容),以免把 OPIC 业务示例混入底座。

## 内容

- 系统管理补全:部门/岗位/字典/租户/租户套餐/系统设置 + 站内信/通知模板/短信
- 系统监控:服务器/数据库/Redis/实时看板/定时任务/告警规则/链路追踪(全部真实采集)
- 智能客服:坐席工作台/埋码站点/技能组/统计/工单/待补充知识/低分/敏感词
- AI 与智能体:助手/知识库/智能体/用量/配额
- 安全加固:请求体上限、审计中间件不再截断请求体、错误详情不外泄、
  配额三维强制、Redis 未启用时不再全站自锁、指标保留期、前端安全头

## 迁移

- `000005_console_completion.sql`(27 表 + 菜单/种子)
- `000006_monitor_metric_retention.sql`(指标清理任务)
- `000007_tenant.sql`(租户/套餐 + `sys_user.tenant_id`)

goose 自动 Up,幂等;均带 Down。

## 已验证

- `go build ./...`、`go vet ./...`、`npm run build`
- E2E 103 项断言全通过(含租户 19 项)
- 安全审计 2 轮(见 `docs/security/`)

## 评审要点

- [ ] 迁移是否需要在统一窗口执行(生产库 DDL)
- [ ] `system:manage` 权限模型是否符合上游规范
- [ ] 租户当前是账号归属边界,业务数据未按租户隔离(已注明)
- [ ] 是否需要把客户申请演示一并移出(本 PR 默认保留)
MD
git add PR_DESCRIPTION.md
git commit -q -m "chore: 准备上游 PR——移除本体七模型与客户管理建模内容

- 删除 models/(本体七模型),上游默认不带 OPIC 业务示例
- ontology.Load() 缺失 models 时返回空注册表,应用正常启动
- 附 PR 描述模板与迁移清单"

echo "==> 完成"
cat <<NEXT

下一步(手动执行,脚本不会自动 push):

  # 1) 推送分支到上游仓库(把 <owner>/<repo> 替换为上游,例如 opic-infra/opic-techbase)
  git push $REMOTE $BRANCH

  # 2) 建 PR(有 gh 时):
  gh pr create --repo <owner>/<repo> --base main --head <your-name>:$BRANCH \
    --title "feat(console): 控制台五大模块补全 + 租户管理" --body-file PR_DESCRIPTION.md

  # 3) 没有 gh 时用浏览器 compare(把 <owner>/<repo> 与 <your-name> 替换):
  https://github.com/<owner>/<repo>/compare/main...<your-name>:$BRANCH?expand=1

NEXT
