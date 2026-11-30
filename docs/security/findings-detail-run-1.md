# 发现详情(结构化记录)

> 机器可读记录见 `findings.json`(已通过 `validate-findings.cjs`)。本文件为人工阅读版,按级别排序。

## F1 [高] techbase/audit-body-truncation

- **现象**:管理写请求体 >4KB 时 handler 收到被截断的 JSON
- **根因**:`internal/middleware/operation_audit.go` 用 `bytes.NewBuffer(raw)` 覆盖请求体
- **影响**:知识库长文档、批量设置等写入直接失败;静默丢弃内容
- **证据**:`agents/hunter-main/artifacts/check-01-audit-body-truncation.txt`
- **修复**:`io.MultiReader` 拼接前缀与剩余字节
- **回归**:6KB 文档 `SUC0000`;E2E「新建知识文档并切块」通过

## F2 [高] techbase/redis-disabled-lockout

- **现象**:`REDIS_ENABLED=false` 时登录后所有接口 `SYS9101`
- **根因**:`pkg/token/token.go#Revoked` 在未启用 Redis 时无条件返回"已吊销"
- **影响**:按文档关闭 Redis 即全站不可用(可用性事故)
- **证据**:`check-04-redis-availability.txt`
- **修复**:区分 `Configured()` 与 `Enabled()`;未配置走本地黑名单 + `session_epoch`
- **回归**:未配置 → `SUC0000`;配置但故障 → 401(失败闭合)

## F3 [中] techbase/error-detail-disclosure

- **现象**:响应体含 `SQLSTATE 22001` 与列长度
- **根因**:`errcode.Error(ErrDB, "%s", err.Error())`
- **证据**:`check-02-error-disclosure.txt`
- **修复**:统一 `fail()`,细节进日志

## F4 [中] techbase/role-quota-unenforced

- **现象**:role 维度配额不生效、不记账
- **根因**:`checkQuota` 缺 role 分支
- **证据**:`check-03-role-quota.txt`
- **修复**:查询/记账加入角色子查询
- **回归**:第二次运行 `SYS1004`,used_tokens 同步

## F5 [中] techbase/no-body-limit

- **现象**:无请求体上限
- **证据**:`check-05-body-limit.txt`
- **修复**:`BodyLimit(8MB)`

## F6 [低] techbase/missing-security-headers

- **现象**:无 CSP / X-Frame-Options / nosniff / Referrer-Policy
- **证据**:`check-06-nginx-headers.txt`
- **修复**:nginx `add_header` 统一注入

## F7 [低] techbase/metric-retention-missing

- **现象**:`monitor_metric` 只增不减
- **修复**:`purge_metrics` 处理器 + 迁移 `000006`

## 已排除

- `techbase/sqli-candidate`:动态 SQL 片段均来自常量/整数,用户输入全部占位符绑定
- `techbase/idor-conversation`:会话端点位于 `system:manage` 管理组,按设计仅管理员可见
