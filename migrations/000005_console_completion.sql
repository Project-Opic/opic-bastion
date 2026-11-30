-- opic-techbase 管理控制台功能补全(gopherforge 基准)
-- 覆盖:系统管理(组织/岗位/字典/设置/通知模板/站内信/短信)、系统监控(告警/定时任务/指标/链路)、
--       智能客服(技能组/埋码站点/会话/消息/敏感词/待补充知识/低分/工单)、AI 与智能体(知识库/智能体/用量/配额)
-- 时间列沿用 TEXT 口径(to_char(now(),'YYYY-MM-DD HH24:MI:SS')),与既有表一致。
-- +goose Up

-- ============ 系统管理:组织与岗位 ============

CREATE TABLE IF NOT EXISTS sys_dept (
    id BIGSERIAL PRIMARY KEY,
    parent_id BIGINT DEFAULT 0,
    name VARCHAR(80) NOT NULL,
    code VARCHAR(64) UNIQUE NOT NULL,
    leader VARCHAR(50),
    phone VARCHAR(30),
    sort_order INTEGER DEFAULT 0,
    status SMALLINT DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS sys_post (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) UNIQUE NOT NULL,
    name VARCHAR(80) NOT NULL,
    sort_order INTEGER DEFAULT 0,
    status SMALLINT DEFAULT 1,
    remark VARCHAR(255),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

-- ============ 系统管理:字典 ============

CREATE TABLE IF NOT EXISTS sys_dict_type (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) UNIQUE NOT NULL,
    name VARCHAR(80) NOT NULL,
    status SMALLINT DEFAULT 1,
    remark VARCHAR(255),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS sys_dict_item (
    id BIGSERIAL PRIMARY KEY,
    type_code VARCHAR(64) NOT NULL,
    label VARCHAR(80) NOT NULL,
    value VARCHAR(80) NOT NULL,
    tag_color VARCHAR(20),
    sort_order INTEGER DEFAULT 0,
    status SMALLINT DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS idx_dict_item_type ON sys_dict_item (type_code);

-- ============ 系统管理:系统设置 / 通知模板 / 站内信 / 短信 ============

CREATE TABLE IF NOT EXISTS sys_setting (
    key VARCHAR(80) PRIMARY KEY,
    value TEXT,
    group_name VARCHAR(40) DEFAULT 'general',
    label VARCHAR(120),
    updated_by VARCHAR(50),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS sys_notify_template (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) UNIQUE NOT NULL,
    name VARCHAR(80) NOT NULL,
    channel VARCHAR(20) DEFAULT 'station',
    title_tpl VARCHAR(200),
    content_tpl TEXT,
    status SMALLINT DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS sys_inbox (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(200) NOT NULL,
    content TEXT,
    sender VARCHAR(50),
    read_at TEXT,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS idx_inbox_user ON sys_inbox (user_id);

CREATE TABLE IF NOT EXISTS sys_sms_log (
    id BIGSERIAL PRIMARY KEY,
    phone VARCHAR(30) NOT NULL,
    template_code VARCHAR(64),
    content TEXT,
    status VARCHAR(20) DEFAULT 'pending',
    provider_msg VARCHAR(255),
    created_by VARCHAR(50),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

-- ============ 系统监控:指标采样 / 告警 / 定时任务 / 链路 ============

CREATE TABLE IF NOT EXISTS monitor_metric (
    id BIGSERIAL PRIMARY KEY,
    metric VARCHAR(64) NOT NULL,
    value DOUBLE PRECISION NOT NULL,
    recorded_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS idx_metric_name_time ON monitor_metric (metric, id DESC);

CREATE TABLE IF NOT EXISTS monitor_alert_rule (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(80) NOT NULL,
    metric VARCHAR(64) NOT NULL,
    operator VARCHAR(4) DEFAULT 'gt',
    threshold DOUBLE PRECISION NOT NULL,
    duration_sec INTEGER DEFAULT 0,
    severity VARCHAR(20) DEFAULT 'warning',
    channel VARCHAR(20) DEFAULT 'station',
    enabled SMALLINT DEFAULT 1,
    last_state VARCHAR(20) DEFAULT 'ok',
    last_value DOUBLE PRECISION,
    last_evaluated_at TEXT,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS monitor_alert_event (
    id BIGSERIAL PRIMARY KEY,
    rule_id BIGINT,
    rule_name VARCHAR(80),
    metric VARCHAR(64),
    value DOUBLE PRECISION,
    threshold DOUBLE PRECISION,
    severity VARCHAR(20),
    status VARCHAR(20) DEFAULT 'firing',
    message VARCHAR(500),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    resolved_at TEXT
);

CREATE TABLE IF NOT EXISTS monitor_job (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(80) NOT NULL,
    cron VARCHAR(64) NOT NULL,
    handler VARCHAR(64) NOT NULL,
    params TEXT,
    enabled SMALLINT DEFAULT 1,
    last_run_at TEXT,
    last_status VARCHAR(20),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS monitor_job_run (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT,
    job_name VARCHAR(80),
    status VARCHAR(20) DEFAULT 'running',
    started_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    finished_at TEXT,
    duration_ms BIGINT,
    output VARCHAR(500),
    error VARCHAR(500)
);

CREATE TABLE IF NOT EXISTS monitor_trace (
    id BIGSERIAL PRIMARY KEY,
    trace_id VARCHAR(40) NOT NULL,
    method VARCHAR(10),
    path VARCHAR(200),
    status_code INTEGER,
    duration_ms INTEGER,
    username VARCHAR(50),
    client_ip VARCHAR(64),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS idx_trace_time ON monitor_trace (id DESC);

-- ============ 智能客服 ============

CREATE TABLE IF NOT EXISTS im_skill_group (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) UNIQUE NOT NULL,
    name VARCHAR(80) NOT NULL,
    strategy VARCHAR(20) DEFAULT 'round_robin',
    members TEXT,
    status SMALLINT DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS im_site (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(80) NOT NULL,
    site_key VARCHAR(64) UNIQUE NOT NULL,
    domain VARCHAR(120),
    channel VARCHAR(20) DEFAULT 'web',
    welcome VARCHAR(255),
    status SMALLINT DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS im_conversation (
    id BIGSERIAL PRIMARY KEY,
    public_id VARCHAR(40) NOT NULL,
    visitor_name VARCHAR(80),
    channel VARCHAR(20) DEFAULT 'web',
    site_id BIGINT,
    skill_group_id BIGINT,
    agent_user_id BIGINT,
    status VARCHAR(20) DEFAULT 'waiting',
    priority VARCHAR(10) DEFAULT 'normal',
    last_message_preview VARCHAR(200),
    last_message_at TEXT,
    unread_count INTEGER DEFAULT 0,
    rating_score INTEGER,
    rating_comment VARCHAR(255),
    rated_at TEXT,
    close_reason VARCHAR(120),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    closed_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_conv_status ON im_conversation (status);

CREATE TABLE IF NOT EXISTS im_message (
    id BIGSERIAL PRIMARY KEY,
    conversation_id BIGINT NOT NULL,
    sender_type VARCHAR(20) NOT NULL,
    sender_name VARCHAR(80),
    content TEXT,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS idx_im_msg_conv ON im_message (conversation_id, id);

CREATE TABLE IF NOT EXISTS im_sensitive_word (
    id BIGSERIAL PRIMARY KEY,
    word VARCHAR(80) NOT NULL,
    category VARCHAR(40),
    level VARCHAR(20) DEFAULT 'warn',
    action VARCHAR(20) DEFAULT 'replace',
    status SMALLINT DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS im_kb_miss (
    id BIGSERIAL PRIMARY KEY,
    question VARCHAR(500) NOT NULL,
    hit_count INTEGER DEFAULT 1,
    last_asked_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    status VARCHAR(20) DEFAULT 'pending',
    answer TEXT,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS ticket (
    id BIGSERIAL PRIMARY KEY,
    ticket_no VARCHAR(40) UNIQUE NOT NULL,
    title VARCHAR(200) NOT NULL,
    content TEXT,
    category VARCHAR(40),
    priority VARCHAR(10) DEFAULT 'normal',
    status VARCHAR(20) DEFAULT 'open',
    requester VARCHAR(80),
    assignee VARCHAR(80),
    source VARCHAR(20) DEFAULT 'console',
    conversation_id BIGINT,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

-- ============ AI 与智能体 ============

CREATE TABLE IF NOT EXISTS ai_kb_doc (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    source VARCHAR(120),
    content TEXT,
    chunk_count INTEGER DEFAULT 0,
    status VARCHAR(20) DEFAULT 'ready',
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS ai_kb_chunk (
    id BIGSERIAL PRIMARY KEY,
    doc_id BIGINT NOT NULL,
    seq INTEGER DEFAULT 0,
    content TEXT,
    tokens INTEGER DEFAULT 0,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS idx_kb_chunk_doc ON ai_kb_chunk (doc_id, seq);

CREATE TABLE IF NOT EXISTS ai_agent (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(64) UNIQUE NOT NULL,
    name VARCHAR(80) NOT NULL,
    description VARCHAR(255),
    model VARCHAR(80),
    system_prompt TEXT,
    tools VARCHAR(500),
    temperature DOUBLE PRECISION DEFAULT 0.7,
    status SMALLINT DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS ai_agent_run (
    id BIGSERIAL PRIMARY KEY,
    agent_id BIGINT,
    agent_name VARCHAR(80),
    input TEXT,
    output TEXT,
    status VARCHAR(20) DEFAULT 'succeeded',
    tokens INTEGER DEFAULT 0,
    duration_ms BIGINT DEFAULT 0,
    created_by VARCHAR(50),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

CREATE TABLE IF NOT EXISTS ai_usage_log (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT,
    model VARCHAR(80),
    scene VARCHAR(40),
    prompt_tokens INTEGER DEFAULT 0,
    completion_tokens INTEGER DEFAULT 0,
    total_tokens INTEGER DEFAULT 0,
    cost DOUBLE PRECISION DEFAULT 0,
    username VARCHAR(50),
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS idx_usage_time ON ai_usage_log (id DESC);

CREATE TABLE IF NOT EXISTS ai_quota (
    id BIGSERIAL PRIMARY KEY,
    scope VARCHAR(20) NOT NULL,
    scope_value VARCHAR(80) NOT NULL,
    period VARCHAR(20) DEFAULT 'monthly',
    limit_tokens BIGINT DEFAULT 0,
    used_tokens BIGINT DEFAULT 0,
    enabled SMALLINT DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);

-- ============ 管理菜单资源(幂等;与 AdminLayout 菜单项一一对应) ============

INSERT INTO sys_resource (parent_id, name, code, permission_code, type, path, component, icon, sort_order, status)
SELECT 0, '系统监控', 'menu-monitor', 'system:manage', 'DIRECTORY', '', NULL, 'CloudServer', 48, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_resource WHERE code = 'menu-monitor');
INSERT INTO sys_resource (parent_id, name, code, permission_code, type, path, component, icon, sort_order, status)
SELECT r.id, x.name, x.code, 'system:manage', 'MENU', x.path, NULL, x.icon, x.sort, 1
FROM sys_resource r
CROSS JOIN (VALUES
  ('服务器监控', 'menu-monitor-server', '/admin/monitor/server', 'CloudServerOutlined', 1),
  ('数据库监控', 'menu-monitor-db', '/admin/monitor/database', 'DatabaseOutlined', 2),
  ('Redis 监控', 'menu-monitor-redis', '/admin/monitor/redis', 'BarsOutlined', 3),
  ('实时看板', 'menu-monitor-board', '/admin/monitor/board', 'DashboardOutlined', 4),
  ('定时任务', 'menu-monitor-job', '/admin/monitor/job', 'ScheduleOutlined', 5),
  ('告警规则', 'menu-monitor-alert', '/admin/monitor/alerts', 'BellOutlined', 6),
  ('链路追踪', 'menu-monitor-trace', '/admin/monitor/trace', 'AimOutlined', 7)
) AS x(name, code, path, icon, sort)
WHERE r.code = 'menu-monitor' AND NOT EXISTS (SELECT 1 FROM sys_resource WHERE code = x.code);

INSERT INTO sys_resource (parent_id, name, code, permission_code, type, path, component, icon, sort_order, status)
SELECT 0, '智能客服', 'menu-cs', 'system:manage', 'DIRECTORY', '', NULL, 'Message', 49, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_resource WHERE code = 'menu-cs');
INSERT INTO sys_resource (parent_id, name, code, permission_code, type, path, component, icon, sort_order, status)
SELECT r.id, x.name, x.code, 'system:manage', 'MENU', x.path, NULL, x.icon, x.sort, 1
FROM sys_resource r
CROSS JOIN (VALUES
  ('坐席工作台', 'menu-cs-desk', '/admin/cs/desk', 'MessageOutlined', 1),
  ('埋码站点', 'menu-cs-sites', '/admin/cs/sites', 'GlobalOutlined', 2),
  ('技能组', 'menu-cs-skills', '/admin/cs/skills', 'TeamOutlined', 3),
  ('客服统计', 'menu-cs-stats', '/admin/cs/stats', 'BarsOutlined', 4),
  ('工单中心', 'menu-cs-tickets', '/admin/cs/tickets', 'FileTextOutlined', 5),
  ('待补充知识', 'menu-cs-kbmiss', '/admin/cs/kb-misses', 'BookOutlined', 6),
  ('低分会话', 'menu-cs-lowrating', '/admin/cs/low-ratings', 'MessageOutlined', 7),
  ('敏感词', 'menu-cs-sensitive', '/admin/cs/sensitive', 'SafetyOutlined', 8)
) AS x(name, code, path, icon, sort)
WHERE r.code = 'menu-cs' AND NOT EXISTS (SELECT 1 FROM sys_resource WHERE code = x.code);

INSERT INTO sys_resource (parent_id, name, code, permission_code, type, path, component, icon, sort_order, status)
SELECT 0, 'AI 与智能体', 'menu-ai', 'system:manage', 'DIRECTORY', '', NULL, 'Robot', 50, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_resource WHERE code = 'menu-ai');
INSERT INTO sys_resource (parent_id, name, code, permission_code, type, path, component, icon, sort_order, status)
SELECT r.id, x.name, x.code, 'system:manage', 'MENU', x.path, NULL, x.icon, x.sort, 1
FROM sys_resource r
CROSS JOIN (VALUES
  ('AI 助手', 'menu-ai-assistant', '/admin/ai/assistant', 'RobotOutlined', 1),
  ('AI 知识库', 'menu-ai-knowledge', '/admin/ai/knowledge', 'BookOutlined', 2),
  ('智能体', 'menu-ai-agents', '/admin/ai/agents', 'ApartmentOutlined', 3),
  ('AI 模型配置', 'menu-ai-models', '/admin/ai-model-config', 'ControlOutlined', 4),
  ('AI 用量报表', 'menu-ai-usage', '/admin/ai/usage', 'BarChartOutlined', 5),
  ('AI 配额管理', 'menu-ai-quota', '/admin/ai/quotas', 'FundOutlined', 6)
) AS x(name, code, path, icon, sort)
WHERE r.code = 'menu-ai' AND NOT EXISTS (SELECT 1 FROM sys_resource WHERE code = x.code);

-- 系统管理补全:部门/岗位/字典/设置/通知模板/站内信/短信
INSERT INTO sys_resource (parent_id, name, code, permission_code, type, path, component, icon, sort_order, status)
SELECT r.id, x.name, x.code, 'system:manage', 'MENU', x.path, NULL, x.icon, x.sort, 1
FROM sys_resource r
CROSS JOIN (VALUES
  ('部门管理', 'menu-system-dept', '/admin/system/depts', 'ApartmentOutlined', 5),
  ('岗位管理', 'menu-system-post', '/admin/system/posts', 'IdcardOutlined', 6),
  ('字典管理', 'menu-system-dict', '/admin/system/dicts', 'DatabaseOutlined', 7),
  ('系统设置', 'menu-system-setting', '/admin/system/settings', 'SettingOutlined', 8)
) AS x(name, code, path, icon, sort)
WHERE r.code = 'menu-system' AND NOT EXISTS (SELECT 1 FROM sys_resource WHERE code = x.code);
INSERT INTO sys_resource (parent_id, name, code, permission_code, type, path, component, icon, sort_order, status)
SELECT r.id, x.name, x.code, 'system:manage', 'MENU', x.path, NULL, x.icon, x.sort, 1
FROM sys_resource r
CROSS JOIN (VALUES
  ('站内信', 'menu-msg-inbox', '/admin/msg/inbox', 'MailOutlined', 2),
  ('通知模板', 'menu-msg-template', '/admin/msg/templates', 'NotificationOutlined', 3),
  ('短信管理', 'menu-msg-sms', '/admin/msg/sms', 'MailOutlined', 4)
) AS x(name, code, path, icon, sort)
WHERE r.code = 'menu-msg' AND NOT EXISTS (SELECT 1 FROM sys_resource WHERE code = x.code);

-- ============ 种子数据(幂等;code/name 为业务键) ============

INSERT INTO sys_dept (parent_id, name, code, leader, sort_order)
SELECT 0, 'OPIC 技术底座', 'root', '管理员', 1
WHERE NOT EXISTS (SELECT 1 FROM sys_dept WHERE code = 'root');
INSERT INTO sys_dept (parent_id, name, code, leader, sort_order)
SELECT p.id, x.name, x.code, x.leader, x.sort
FROM sys_dept p
CROSS JOIN (VALUES
  ('技术研发部', 'rd', '张经理', 1),
  ('业务运营部', 'ops', '李总', 2)
) AS x(name, code, leader, sort)
WHERE p.code = 'root' AND NOT EXISTS (SELECT 1 FROM sys_dept WHERE code = x.code);

INSERT INTO sys_post (code, name, sort_order, remark)
SELECT x.code, x.name, x.sort, x.remark FROM (VALUES
  ('p-manager', '部门经理', 1, '负责部门审批与人员管理'),
  ('p-staff', '业务专员', 2, '客户申请与查询'),
  ('p-agent', '客服坐席', 3, '在线客服接待')
) AS x(code, name, sort, remark)
WHERE NOT EXISTS (SELECT 1 FROM sys_post WHERE code = x.code);

INSERT INTO sys_dict_type (code, name, remark)
SELECT x.code, x.name, x.remark FROM (VALUES
  ('customer_status', '客户状态', '客户申请流转状态'),
  ('ticket_status', '工单状态', '客服工单生命周期'),
  ('alert_severity', '告警级别', '监控告警严重程度')
) AS x(code, name, remark)
WHERE NOT EXISTS (SELECT 1 FROM sys_dict_type WHERE code = x.code);

INSERT INTO sys_dict_item (type_code, label, value, tag_color, sort_order)
SELECT x.type_code, x.label, x.value, x.color, x.sort FROM (VALUES
  ('customer_status', '草稿', 'DRAFT', 'default', 1),
  ('customer_status', '审批中', 'APPROVING', 'processing', 2),
  ('customer_status', '已通过', 'APPROVED', 'success', 3),
  ('customer_status', '已驳回', 'REJECTED', 'error', 4),
  ('ticket_status', '待处理', 'open', 'processing', 1),
  ('ticket_status', '处理中', 'processing', 'warning', 2),
  ('ticket_status', '已解决', 'resolved', 'success', 3),
  ('ticket_status', '已关闭', 'closed', 'default', 4),
  ('alert_severity', '提示', 'info', 'blue', 1),
  ('alert_severity', '警告', 'warning', 'orange', 2),
  ('alert_severity', '严重', 'critical', 'red', 3)
) AS x(type_code, label, value, color, sort)
WHERE NOT EXISTS (
  SELECT 1 FROM sys_dict_item i WHERE i.type_code = x.type_code AND i.value = x.value
);

INSERT INTO sys_setting (key, value, group_name, label)
SELECT x.key, x.value, x.group_name, x.label FROM (VALUES
  ('site.name', 'OPIC 技术底座', 'general', '系统名称'),
  ('site.notice', '欢迎使用 OPIC 技术底座管理控制台', 'general', '登录页公告'),
  ('security.login_captcha', 'true', 'security', '登录图形验证码'),
  ('security.session_minutes', '120', 'security', '会话有效期(分钟)'),
  ('monitor.metric_retention_hours', '72', 'monitor', '指标保留时长(小时)'),
  ('ai.default_scene', 'assistant', 'ai', '默认 AI 场景')
) AS x(key, value, group_name, label)
WHERE NOT EXISTS (SELECT 1 FROM sys_setting s WHERE s.key = x.key);

INSERT INTO sys_notify_template (code, name, channel, title_tpl, content_tpl)
SELECT x.code, x.name, x.channel, x.title, x.content FROM (VALUES
  ('TKT_ASSIGNED', '工单指派通知', 'station', '工单 {ticket_no} 已指派给你', '工单「{title}」由 {operator} 指派，请及时处理。'),
  ('ALERT_FIRING', '告警触发通知', 'station', '【{severity}】{rule_name} 告警', '{metric} 当前值 {value} 超过阈值 {threshold}，请关注。'),
  ('CUSTOMER_APPROVED', '客户审批通过', 'station', '客户申请已通过', '客户「{customer_name}」的申请已由 {operator} 审批通过。')
) AS x(code, name, channel, title, content)
WHERE NOT EXISTS (SELECT 1 FROM sys_notify_template t WHERE t.code = x.code);

INSERT INTO im_skill_group (code, name, strategy, members)
SELECT x.code, x.name, x.strategy, x.members FROM (VALUES
  ('default', '默认技能组', 'round_robin', 'admin'),
  ('tech', '技术支持组', 'least_busy', 'admin')
) AS x(code, name, strategy, members)
WHERE NOT EXISTS (SELECT 1 FROM im_skill_group g WHERE g.code = x.code);

INSERT INTO im_site (name, site_key, domain, channel, welcome)
SELECT x.name, x.site_key, x.domain, x.channel, x.welcome FROM (VALUES
  ('官网在线咨询', 'site-opic-web', 'opic-ai.ccoe.tech', 'web', '您好，这里是 OPIC 在线客服，请问有什么可以帮您？')
) AS x(name, site_key, domain, channel, welcome)
WHERE NOT EXISTS (SELECT 1 FROM im_site s WHERE s.site_key = x.site_key);

INSERT INTO im_sensitive_word (word, category, level, action)
SELECT x.word, x.category, x.level, x.action FROM (VALUES
  ('违规词示例', '合规', 'block', 'block'),
  ('辱骂词示例', '文明', 'warn', 'replace')
) AS x(word, category, level, action)
WHERE NOT EXISTS (SELECT 1 FROM im_sensitive_word w WHERE w.word = x.word);

INSERT INTO monitor_job (name, cron, handler, params, enabled)
SELECT x.name, x.cron, x.handler, x.params, 1 FROM (VALUES
  ('指标采样', '*/1 * * * *', 'collect_metrics', '{}'),
  ('告警评估', '*/2 * * * *', 'evaluate_alerts', '{}'),
  ('链路清理', '0 3 * * *', 'purge_traces', '{"keep_hours":72}')
) AS x(name, cron, handler, params)
WHERE NOT EXISTS (SELECT 1 FROM monitor_job j WHERE j.handler = x.handler);

INSERT INTO monitor_alert_rule (name, metric, operator, threshold, duration_sec, severity, channel)
SELECT x.name, x.metric, x.op, x.threshold, x.duration, x.severity, x.channel FROM (VALUES
  ('堆内存过高', 'heap_mb', 'gt', 512::double precision, 60, 'warning', 'station'),
  ('Goroutine 激增', 'goroutines', 'gt', 500::double precision, 120, 'warning', 'station'),
  ('慢请求比例', 'slow_ratio', 'gt', 0.2::double precision, 60, 'critical', 'station')
) AS x(name, metric, op, threshold, duration, severity, channel)
WHERE NOT EXISTS (SELECT 1 FROM monitor_alert_rule r WHERE r.name = x.name);

INSERT INTO ai_agent (code, name, description, model, system_prompt, tools, temperature)
SELECT x.code, x.name, x.description, x.model, x.prompt, x.tools, 0.7 FROM (VALUES
  ('assistant', '底座助手', '面向工作台的问答与操作指引', '', '你是 OPIC 技术底座助手，只回答系统相关问题。', '[]'),
  ('ticket-triager', '工单分诊', '按工单内容给出分类与优先级建议', '', '你是工单分诊助手，输出分类与优先级建议。', '["ticket_read"]')
) AS x(code, name, description, model, prompt, tools)
WHERE NOT EXISTS (SELECT 1 FROM ai_agent a WHERE a.code = x.code);

INSERT INTO ai_quota (scope, scope_value, period, limit_tokens, used_tokens)
SELECT x.scope, x.val, 'monthly', x.lim, 0 FROM (VALUES
  ('global', 'all', 10000000::bigint),
  ('role', 'admin', 5000000::bigint)
) AS x(scope, val, lim)
WHERE NOT EXISTS (SELECT 1 FROM ai_quota q WHERE q.scope = x.scope AND q.scope_value = x.val);

INSERT INTO ai_kb_doc (title, source, content, chunk_count, status)
SELECT 'OPIC 技术底座使用手册', 'docs/ONBOARDING.md', '技术底座面向 OPIC 平台各中心提供系统管理、流程引擎与 AI 能力。管理控制台包含仪表盘、系统管理、系统监控、智能客服与 AI 与智能体五大模块。', 1, 'ready'
WHERE NOT EXISTS (SELECT 1 FROM ai_kb_doc d WHERE d.title = 'OPIC 技术底座使用手册');
INSERT INTO ai_kb_chunk (doc_id, seq, content, tokens)
SELECT d.id, 1, d.content, 64 FROM ai_kb_doc d
WHERE d.title = 'OPIC 技术底座使用手册'
  AND NOT EXISTS (SELECT 1 FROM ai_kb_chunk c WHERE c.doc_id = d.id);

-- 示例会话(仅用于演示坐席工作台/客服统计的完整链路;public_id 为幂等键)
INSERT INTO im_conversation (public_id, visitor_name, channel, site_id, skill_group_id, status, priority,
    last_message_preview, last_message_at, unread_count, rating_score, rating_comment, rated_at, created_at)
SELECT x.public_id, x.visitor, 'web', s.id, g.id, x.status, 'normal', x.preview,
       to_char(now(), 'YYYY-MM-DD HH24:MI:SS'), x.unread, x.rating, x.comment,
       CASE WHEN x.rating IS NULL THEN NULL ELSE to_char(now(), 'YYYY-MM-DD HH24:MI:SS') END,
       to_char(now() - interval '2 hours', 'YYYY-MM-DD HH24:MI:SS')
FROM (VALUES
  ('demo-conv-0001', '示例访客A', 'waiting', '您好,想咨询客户申请怎么提交?', 2, NULL::int, NULL::varchar),
  ('demo-conv-0002', '示例访客B', 'active',  '审批流可以配置几个节点?', 0, NULL::int, NULL::varchar),
  ('demo-conv-0003', '示例访客C', 'closed',  '问题已解决,谢谢。', 0, 2, '等待时间较长')
) AS x(public_id, visitor, status, preview, unread, rating, comment)
CROSS JOIN LATERAL (SELECT id FROM im_site ORDER BY id LIMIT 1) s
CROSS JOIN LATERAL (SELECT id FROM im_skill_group WHERE code = 'default') g
WHERE NOT EXISTS (SELECT 1 FROM im_conversation c WHERE c.public_id = x.public_id);

INSERT INTO im_message (conversation_id, sender_type, sender_name, content)
SELECT c.id, 'visitor', c.visitor_name, '您好,想咨询客户申请怎么提交?'
FROM im_conversation c WHERE c.public_id = 'demo-conv-0001'
  AND NOT EXISTS (SELECT 1 FROM im_message m WHERE m.conversation_id = c.id);
INSERT INTO im_message (conversation_id, sender_type, sender_name, content)
SELECT c.id, 'agent', '管理员', '在「客户申请」页填写表单后暂存,确认无误后提交即可进入审批流。'
FROM im_conversation c WHERE c.public_id = 'demo-conv-0002'
  AND NOT EXISTS (SELECT 1 FROM im_message m WHERE m.conversation_id = c.id);

INSERT INTO im_kb_miss (question, hit_count, status)
SELECT '客户申请被驳回后如何重新提交?', 3, 'pending'
WHERE NOT EXISTS (SELECT 1 FROM im_kb_miss k WHERE k.question = '客户申请被驳回后如何重新提交?');

INSERT INTO ticket (ticket_no, title, content, category, priority, status, requester, source)
SELECT 'TK-DEMO-0001', '登录页验证码看不清', '希望增大验证码字号', '产品咨询', 'normal', 'open', '示例访客A', 'console'
WHERE NOT EXISTS (SELECT 1 FROM ticket t WHERE t.ticket_no = 'TK-DEMO-0001');

-- 旧的「系统工具-系统监控」菜单已拆分为独立分组,清理避免重复入口
DELETE FROM sys_resource WHERE code = 'menu-tools-monitor';

-- +goose Down
DELETE FROM sys_resource WHERE code LIKE 'menu-monitor%' OR code LIKE 'menu-cs%' OR code LIKE 'menu-ai%'
  OR code IN ('menu-system-dept','menu-system-post','menu-system-dict','menu-system-setting',
              'menu-msg-inbox','menu-msg-template','menu-msg-sms');
DROP TABLE IF EXISTS ai_quota, ai_usage_log, ai_agent_run, ai_agent, ai_kb_chunk, ai_kb_doc;
DROP TABLE IF EXISTS ticket, im_kb_miss, im_sensitive_word, im_message, im_conversation, im_site, im_skill_group;
DROP TABLE IF EXISTS monitor_trace, monitor_job_run, monitor_job, monitor_alert_event, monitor_alert_rule, monitor_metric;
DROP TABLE IF EXISTS sys_sms_log, sys_inbox, sys_notify_template, sys_setting, sys_dict_item, sys_dict_type, sys_post, sys_dept;
