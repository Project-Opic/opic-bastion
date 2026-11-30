# 管理控制台功能补全说明

本文件记录 2026-10 管理控制台对齐 gopherforge 的补全范围、数据模型与验证方式。

## 1. 模块与页面

| 模块 | 页面(路由) | 后端 |
|---|---|---|
| 仪表盘 | `/admin/dashboard` | 既有统计接口 + 客服/监控/AI/公告聚合 |
| 系统管理 | 用户/角色/权限/资源、**部门**、**岗位**、**字典**、**租户管理**、**租户套餐**、**系统设置** | `/api/admin/depts`、`/posts`、`/dicts`、`/tenants`、`/tenant-packages`、`/settings` |
| 消息中心 | 公告、**站内信**、**通知模板**、**短信** | `/api/admin/inbox`、`/notify-templates`、`/sms` |
| 日志审计 | 操作/登录/审计/在线用户 | 既有 |
| 系统监控 | **服务器**、**数据库**、**Redis**、**实时看板**、**定时任务**、**告警规则**、**链路追踪** | `/api/admin/monitor/*`、`/alerts/*`、`/jobs/*`、`/traces` |
| 智能客服 | **坐席工作台**、**埋码站点**、**技能组**、**客服统计**、**工单中心**、**待补充知识**、**低分会话**、**敏感词** | `/api/admin/cs/*` |
| AI 与智能体 | **AI 助手**、**AI 知识库**、**智能体**、AI 模型配置、**AI 用量报表**、**AI 配额管理** | `/api/admin/ai/*` |

加粗为本次新增。所有新增端点位于 `/api/admin` 组,要求 `system:manage`(admin 角色持 `*`),
写操作经 `OperationAudit` 落 `audit_logs`。

## 2. 数据模型

迁移 `000005_console_completion.sql` 新增 27 张表,`000007_tenant.sql` 再增 2 张(合计 29 张):

- 系统管理:`sys_dept`、`sys_post`、`sys_dict_type`、`sys_dict_item`、`sys_setting`、
  `sys_notify_template`、`sys_inbox`、`sys_sms_log`、`sys_tenant`、`sys_tenant_package`(另:`sys_user.tenant_id`)
- 系统监控:`monitor_metric`、`monitor_alert_rule`、`monitor_alert_event`、
  `monitor_job`、`monitor_job_run`、`monitor_trace`
- 智能客服:`im_skill_group`、`im_site`、`im_conversation`、`im_message`、
  `im_sensitive_word`、`im_kb_miss`、`ticket`
- AI 与智能体:`ai_kb_doc`、`ai_kb_chunk`、`ai_agent`、`ai_agent_run`、`ai_usage_log`、`ai_quota`

`000006_monitor_metric_retention.sql` 补充指标清理任务。

## 3. 关键实现口径

- **敏感词**:坐席回复落库前脱敏(替换为等长 `*`),命中词回传前端提示;规则在「敏感词」页维护。
- **知识库**:文档按 400 字切块;检索为词面二元组打分(无向量库时的零依赖方案)。
- **智能体运行**:配置模型账号时走 LLM 并注入知识库上下文;未配置时返回知识库检索结果并显式标注,
  不伪造模型输出;token 为估算值。
- **配额**:global / role / user 三维校验 + 记账,超限拒绝运行。
- **定时任务**:进程内调度器(20 秒对齐,粒度 1 分钟);处理器为白名单
  (`collect_metrics`/`evaluate_alerts`/`purge_traces`/`purge_metrics`),不执行任意命令。
- **链路追踪**:中间件异步采样(缓冲 1024,满则丢弃),进程内保留 500 条 + 异步落库。
- **监控数据**:全部真实采集(Go runtime、`/proc`、`pg_stat_*`、Redis INFO);采集不到返回"不可用"而非填 0。
- **租户与套餐**:
  - 套餐 = 权限码范围 + 用户上限 + 存储配额 + 月费;权限码为空表示不限。
  - 租户有效用户上限 = `min(租户 max_users, 套餐 user_limit)`,0 视为不限(列表回传 `effective_user_limit`)。
  - 成员迁入在事务内对租户行 `FOR UPDATE` 后校验上限,超限整批拒绝,不做部分迁移。
  - 删除约束:套餐被租户引用时不可删;租户下仍有用户时不可删;`default` 租户不可删。
  - ⚠ **当前边界**:租户是账号归属与配额边界,**业务数据(客户/流程/会话)尚未按租户做行级隔离**;
    控制台仅平台管理员可用(`system:manage`),因此不构成越权,但若未来开放租户自助,必须先补数据隔离。

## 4. 验证

- 后端:`go build ./...`、`go vet ./...` 通过
- 前端:`tsc -b`、`vite build` 通过
- 接口回归:83 项断言(登录/鉴权、系统管理 CRUD、监控采集与告警、客服会话与脱敏、知识库/智能体/配额)全部通过
- 安全审计:见 `security-audit` run-1 报告(7 条已确认问题均已修复并复验)
