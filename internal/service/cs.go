// Package service —— 智能客服(gopherforge /im 基准:坐席工作台/埋码站点/技能组/统计/工单/待补充知识/低分会话/敏感词)。
//
// 会话与消息为真实持久化;坐席回复经敏感词过滤后落库(命中即脱敏并返回命中词,便于前端提示)。
package service

import (
	"fmt"
	"strings"
	"time"

	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// ---------- 技能组 ----------

// SkillGroupList 技能组列表(含进行中会话数)。
func SkillGroupList() ([]map[string]any, error) {
	return qList(`SELECT g.id, g.code, g.name, g.strategy, g.members, g.status, g.created_at,
		(SELECT COUNT(*) FROM im_conversation c WHERE c.skill_group_id = g.id AND c.status IN ('waiting','active')) AS active_count
		FROM im_skill_group g ORDER BY g.id`)
}

// SkillGroupSave 新建/更新技能组。
func SkillGroupSave(id int64, code, name, strategy, members string, status int) (int64, error) {
	code = strings.TrimSpace(code)
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return 0, Fail(errcode.ErrParam, "技能组编码与名称必填")
	}
	switch strategy {
	case "round_robin", "least_busy", "manual":
	default:
		return 0, Fail(errcode.ErrParam, "分配策略仅支持 round_robin/least_busy/manual")
	}
	dup, err := qOne(`SELECT id FROM im_skill_group WHERE code = ? AND id <> ?`, code, id)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, Fail(errcode.ErrParam, "技能组编码已存在")
	}
	if id == 0 {
		return qExec(`INSERT INTO im_skill_group (code, name, strategy, members, status) VALUES (?, ?, ?, ?, ?)`,
			code, name, strategy, members, status)
	}
	return qExec(`UPDATE im_skill_group SET code = ?, name = ?, strategy = ?, members = ?, status = ? WHERE id = ?`,
		code, name, strategy, members, status, id)
}

// SkillGroupDelete 删除技能组(有会话引用时拒绝)。
func SkillGroupDelete(id int64) (int64, error) {
	n, err := qCount(`SELECT COUNT(*) FROM im_conversation WHERE skill_group_id = ?`, id)
	if err != nil {
		return 0, err
	}
	if n > 0 {
		return 0, Fail(errcode.ErrParam, "技能组已有会话记录,无法删除")
	}
	return qExec(`DELETE FROM im_skill_group WHERE id = ?`, id)
}

// ---------- 埋码站点 ----------

// SiteList 埋码站点列表(含会话数)。
func SiteList() ([]map[string]any, error) {
	return qList(`SELECT s.id, s.name, s.site_key, s.domain, s.channel, s.welcome, s.status, s.created_at,
		(SELECT COUNT(*) FROM im_conversation c WHERE c.site_id = s.id) AS conversation_count
		FROM im_site s ORDER BY s.id`)
}

// SiteSave 新建/更新站点(site_key 为空时自动生成)。
func SiteSave(id int64, name, siteKey, domain, channel, welcome string, status int) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, Fail(errcode.ErrParam, "站点名称必填")
	}
	if channel == "" {
		channel = "web"
	}
	switch channel {
	case "web", "h5", "miniprogram", "app":
	default:
		return 0, Fail(errcode.ErrParam, "渠道仅支持 web/h5/miniprogram/app")
	}
	if id == 0 {
		if strings.TrimSpace(siteKey) == "" {
			siteKey = "site-" + strings.ToLower(NewTraceID()[:10])
		}
		dup, err := qOne(`SELECT id FROM im_site WHERE site_key = ?`, siteKey)
		if err != nil {
			return 0, err
		}
		if dup != nil {
			return 0, Fail(errcode.ErrParam, "站点标识已存在")
		}
		return qExec(`INSERT INTO im_site (name, site_key, domain, channel, welcome, status) VALUES (?, ?, ?, ?, ?, ?)`,
			name, siteKey, domain, channel, welcome, status)
	}
	return qExec(`UPDATE im_site SET name = ?, domain = ?, channel = ?, welcome = ?, status = ? WHERE id = ?`,
		name, domain, channel, welcome, status, id)
}

// SiteDelete 删除站点(有会话引用时拒绝)。
func SiteDelete(id int64) (int64, error) {
	n, err := qCount(`SELECT COUNT(*) FROM im_conversation WHERE site_id = ?`, id)
	if err != nil {
		return 0, err
	}
	if n > 0 {
		return 0, Fail(errcode.ErrParam, "站点已有会话记录,无法删除")
	}
	return qExec(`DELETE FROM im_site WHERE id = ?`, id)
}

// ---------- 会话与消息 ----------

// ConversationList 会话分页(status/keyword 过滤;含坐席与技能组名称)。
func ConversationList(page, size int, status, keyword string) (*Page, error) {
	page, size = adminPage(page, size)
	cond, args := "1=1", []any{}
	switch status {
	case "waiting", "active", "closed":
		cond += " AND c.status = ?"
		args = append(args, status)
	}
	if k := strings.TrimSpace(keyword); k != "" {
		cond += " AND (c.visitor_name ILIKE ? OR c.last_message_preview ILIKE ?)"
		args = append(args, "%"+k+"%", "%"+k+"%")
	}
	total, err := qCount(`SELECT COUNT(*) FROM im_conversation c WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT c.id, c.public_id, c.visitor_name, c.channel, c.status, c.priority,
		c.last_message_preview, c.last_message_at, c.unread_count, c.rating_score, c.rating_comment,
		c.close_reason, c.created_at, c.closed_at,
		g.name AS skill_group_name, u.real_name AS agent_name
		FROM im_conversation c
		LEFT JOIN im_skill_group g ON g.id = c.skill_group_id
		LEFT JOIN sys_user u ON u.id = c.agent_user_id
		WHERE %s ORDER BY c.id DESC LIMIT %d OFFSET %d`, cond, size, (page-1)*size), args...)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// ConversationGet 会话详情 + 消息(按时间正序)。
func ConversationGet(id int64) (map[string]any, error) {
	conv, err := qOne(`SELECT c.*, g.name AS skill_group_name, u.real_name AS agent_name
		FROM im_conversation c
		LEFT JOIN im_skill_group g ON g.id = c.skill_group_id
		LEFT JOIN sys_user u ON u.id = c.agent_user_id
		WHERE c.id = ?`, id)
	if err != nil {
		return nil, err
	}
	if conv == nil {
		return nil, Fail(errcode.ErrNotFound, "会话不存在")
	}
	msgs, err := qList(`SELECT id, sender_type, sender_name, content, created_at
		FROM im_message WHERE conversation_id = ? ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	return map[string]any{"conversation": conv, "messages": msgs}, nil
}

// ConversationReply 坐席回复:敏感词脱敏后落库,并更新会话摘要/状态/未读。
func ConversationReply(id, agentID int64, agentName, content string) (map[string]any, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, Fail(errcode.ErrParam, "回复内容不能为空")
	}
	if len([]rune(content)) > 2000 {
		return nil, Fail(errcode.ErrParam, "回复内容过长(上限 2000 字)")
	}
	conv, err := qOne(`SELECT id, status FROM im_conversation WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	if conv == nil {
		return nil, Fail(errcode.ErrNotFound, "会话不存在")
	}
	if Str(conv["status"]) == "closed" {
		return nil, Fail(errcode.ErrState, "会话已结束,无法回复")
	}
	masked, hits := MaskSensitive(content)
	preview := []rune(masked)
	if len(preview) > 80 {
		preview = preview[:80]
	}
	if _, err := qExec(`INSERT INTO im_message (conversation_id, sender_type, sender_name, content)
		VALUES (?, 'agent', ?, ?)`, id, agentName, masked); err != nil {
		return nil, err
	}
	if _, err := qExec(`UPDATE im_conversation SET status = 'active', agent_user_id = COALESCE(agent_user_id, ?),
		last_message_preview = ?, last_message_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS'), unread_count = 0
		WHERE id = ?`, agentID, string(preview), id); err != nil {
		return nil, err
	}
	return map[string]any{"content": masked, "masked": len(hits) > 0, "hits": hits}, nil
}

// ConversationAssign 认领会话(置为进行中并绑定坐席)。
func ConversationAssign(id, agentID int64) (int64, error) {
	return qExec(`UPDATE im_conversation SET agent_user_id = ?, status = 'active'
		WHERE id = ? AND status <> 'closed'`, agentID, id)
}

// ConversationClose 结束会话。
func ConversationClose(id int64, reason string) (int64, error) {
	if strings.TrimSpace(reason) == "" {
		reason = "坐席结束会话"
	}
	return qExec(`UPDATE im_conversation SET status = 'closed', close_reason = ?,
		closed_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ? AND status <> 'closed'`, reason, id)
}

// ConversationRate 访客评分(1-5)。
func ConversationRate(id int64, score int, comment string) (int64, error) {
	if score < 1 || score > 5 {
		return 0, Fail(errcode.ErrParam, "评分范围 1-5")
	}
	return qExec(`UPDATE im_conversation SET rating_score = ?, rating_comment = ?, rated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
		WHERE id = ?`, score, comment, id)
}

// LowRatingList 低分会话(评分 <= 3)。
func LowRatingList(page, size int) (*Page, error) {
	page, size = adminPage(page, size)
	total, err := qCount(`SELECT COUNT(*) FROM im_conversation WHERE rating_score IS NOT NULL AND rating_score <= 3`)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT c.id, c.public_id, c.visitor_name, c.rating_score, c.rating_comment, c.rated_at,
		c.last_message_preview, u.real_name AS agent_name
		FROM im_conversation c LEFT JOIN sys_user u ON u.id = c.agent_user_id
		WHERE c.rating_score IS NOT NULL AND c.rating_score <= 3
		ORDER BY c.rating_score ASC, c.rated_at DESC LIMIT %d OFFSET %d`, size, (page-1)*size))
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// ---------- 敏感词 ----------

// SensitiveWordList 敏感词分页。
func SensitiveWordList(page, size int, keyword string) (*Page, error) {
	page, size = adminPage(page, size)
	cond, args := "1=1", []any{}
	if k := strings.TrimSpace(keyword); k != "" {
		cond += " AND word ILIKE ?"
		args = append(args, "%"+k+"%")
	}
	total, err := qCount(`SELECT COUNT(*) FROM im_sensitive_word WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, word, category, level, action, status, created_at
		FROM im_sensitive_word WHERE %s ORDER BY id DESC LIMIT %d OFFSET %d`, cond, size, (page-1)*size), args...)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// SensitiveWordSave 新建/更新敏感词。
func SensitiveWordSave(id int64, word, category, level, action string, status int) (int64, error) {
	word = strings.TrimSpace(word)
	if word == "" {
		return 0, Fail(errcode.ErrParam, "敏感词不能为空")
	}
	switch level {
	case "warn", "block":
	default:
		return 0, Fail(errcode.ErrParam, "级别仅支持 warn/block")
	}
	switch action {
	case "replace", "block", "review":
	default:
		return 0, Fail(errcode.ErrParam, "动作仅支持 replace/block/review")
	}
	dup, err := qOne(`SELECT id FROM im_sensitive_word WHERE word = ? AND id <> ?`, word, id)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, Fail(errcode.ErrParam, "敏感词已存在")
	}
	if id == 0 {
		return qExec(`INSERT INTO im_sensitive_word (word, category, level, action, status) VALUES (?, ?, ?, ?, ?)`,
			word, category, level, action, status)
	}
	return qExec(`UPDATE im_sensitive_word SET word = ?, category = ?, level = ?, action = ?, status = ? WHERE id = ?`,
		word, category, level, action, status, id)
}

// SensitiveWordDelete 删除敏感词。
func SensitiveWordDelete(id int64) (int64, error) { return qExec(`DELETE FROM im_sensitive_word WHERE id = ?`, id) }

// MaskSensitive 敏感词脱敏:命中词替换为等长 *;返回脱敏文本与命中词。
func MaskSensitive(text string) (string, []string) {
	rows, err := qList(`SELECT word FROM im_sensitive_word WHERE status = 1`)
	if err != nil || len(rows) == 0 {
		return text, nil
	}
	out := text
	var hits []string
	for _, r := range rows {
		w := Str(r["word"])
		if w == "" || !strings.Contains(out, w) {
			continue
		}
		hits = append(hits, w)
		out = strings.ReplaceAll(out, w, strings.Repeat("*", len([]rune(w))))
	}
	return out, hits
}

// ---------- 待补充知识 ----------

// KbMissList 待补充知识分页(status: pending/done/ignored)。
func KbMissList(page, size int, status string) (*Page, error) {
	page, size = adminPage(page, size)
	cond, args := "1=1", []any{}
	switch status {
	case "pending", "done", "ignored":
		cond = "status = ?"
		args = append(args, status)
	}
	total, err := qCount(`SELECT COUNT(*) FROM im_kb_miss WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, question, hit_count, last_asked_at, status, answer, created_at
		FROM im_kb_miss WHERE %s ORDER BY hit_count DESC, id DESC LIMIT %d OFFSET %d`, cond, size, (page-1)*size), args...)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// KbMissSave 补充知识/更新状态(有答案时状态置 done 并沉淀为知识库文档)。
func KbMissSave(id int64, answer, status string) (int64, error) {
	if id <= 0 {
		return 0, Fail(errcode.ErrParam, "缺少记录 id")
	}
	switch status {
	case "pending", "done", "ignored":
	default:
		return 0, Fail(errcode.ErrParam, "状态仅支持 pending/done/ignored")
	}
	row, err := qOne(`SELECT question FROM im_kb_miss WHERE id = ?`, id)
	if err != nil {
		return 0, err
	}
	if row == nil {
		return 0, Fail(errcode.ErrNotFound, "记录不存在")
	}
	if _, err := qExec(`UPDATE im_kb_miss SET answer = ?, status = ? WHERE id = ?`, answer, status, id); err != nil {
		return 0, err
	}
	if status == "done" && strings.TrimSpace(answer) != "" {
		if _, err := KbDocCreate(Str(row["question"]), "客服待补充知识", Str(row["question"])+"\n\n"+answer); err != nil {
			return 0, err
		}
	}
	return 1, nil
}

// KbMissDelete 删除待补充记录。
func KbMissDelete(id int64) (int64, error) { return qExec(`DELETE FROM im_kb_miss WHERE id = ?`, id) }

// ---------- 工单 ----------

// TicketList 工单分页。
func TicketList(page, size int, status, keyword string) (*Page, error) {
	page, size = adminPage(page, size)
	cond, args := "1=1", []any{}
	if status != "" {
		cond += " AND status = ?"
		args = append(args, status)
	}
	if k := strings.TrimSpace(keyword); k != "" {
		cond += " AND (title ILIKE ? OR ticket_no ILIKE ?)"
		args = append(args, "%"+k+"%", "%"+k+"%")
	}
	total, err := qCount(`SELECT COUNT(*) FROM ticket WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, ticket_no, title, content, category, priority, status, requester, assignee,
		source, conversation_id, created_at, updated_at FROM ticket WHERE %s
		ORDER BY id DESC LIMIT %d OFFSET %d`, cond, size, (page-1)*size), args...)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// TicketSave 新建/更新工单(新建自动生成单号)。
func TicketSave(id int64, title, content, category, priority, status, assignee string) (int64, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return 0, Fail(errcode.ErrParam, "工单标题必填")
	}
	switch priority {
	case "", "low", "normal", "high", "urgent":
	default:
		return 0, Fail(errcode.ErrParam, "优先级非法")
	}
	if priority == "" {
		priority = "normal"
	}
	switch status {
	case "", "open", "processing", "resolved", "closed":
	default:
		return 0, Fail(errcode.ErrParam, "状态非法")
	}
	if status == "" {
		status = "open"
	}
	if id == 0 {
		no := "TK" + time.Now().Format("20060102150405") + NewTraceID()[:4]
		n, err := qExec(`INSERT INTO ticket (ticket_no, title, content, category, priority, status, requester, assignee, source)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'console')`, no, title, content, category, priority, status, "admin", assignee)
		if err != nil {
			return 0, err
		}
		if assignee != "" {
			_, _ = InboxSend([]string{assignee}, "工单指派:"+title, "工单 "+no+" 已指派给你。", "工单中心")
		}
		return n, nil
	}
	return qExec(`UPDATE ticket SET title = ?, content = ?, category = ?, priority = ?, status = ?, assignee = ?,
		updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`,
		title, content, category, priority, status, assignee, id)
}

// TicketDelete 删除工单。
func TicketDelete(id int64) (int64, error) { return qExec(`DELETE FROM ticket WHERE id = ?`, id) }

// ---------- 客服统计 ----------

// CsStats 客服统计(近 N 天):总量/状态分布/渠道分布/日均评分/技能组/坐席工作量/趋势。
func CsStats(days int) (map[string]any, error) {
	if days < 1 || days > 90 {
		days = 7
	}
	since := fmt.Sprintf("to_char(now() - interval '%d days', 'YYYY-MM-DD HH24:MI:SS')", days)
	overview, err := qOne(fmt.Sprintf(`SELECT COUNT(*) AS total,
		COALESCE(SUM(CASE WHEN status = 'closed' THEN 1 ELSE 0 END), 0) AS closed,
		COALESCE(SUM(CASE WHEN status = 'waiting' THEN 1 ELSE 0 END), 0) AS waiting,
		COALESCE(SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END), 0) AS active,
		COALESCE(ROUND(AVG(rating_score)::numeric, 2), 0) AS avg_rating,
		COALESCE(SUM(CASE WHEN rating_score IS NOT NULL THEN 1 ELSE 0 END), 0) AS rated
		FROM im_conversation WHERE created_at >= %s`, since))
	if err != nil {
		return nil, err
	}
	byChannel, err := qList(fmt.Sprintf(`SELECT COALESCE(channel, 'web') AS channel, COUNT(*) AS n
		FROM im_conversation WHERE created_at >= %s GROUP BY 1 ORDER BY n DESC`, since))
	if err != nil {
		return nil, err
	}
	bySkill, err := qList(fmt.Sprintf(`SELECT COALESCE(g.name, '未分组') AS name, COUNT(*) AS n
		FROM im_conversation c LEFT JOIN im_skill_group g ON g.id = c.skill_group_id
		WHERE c.created_at >= %s GROUP BY 1 ORDER BY n DESC`, since))
	if err != nil {
		return nil, err
	}
	byAgent, err := qList(fmt.Sprintf(`SELECT COALESCE(u.real_name, '未分配') AS name, COUNT(*) AS n,
		COALESCE(ROUND(AVG(c.rating_score)::numeric, 2), 0) AS avg_rating
		FROM im_conversation c LEFT JOIN sys_user u ON u.id = c.agent_user_id
		WHERE c.created_at >= %s GROUP BY 1 ORDER BY n DESC`, since))
	if err != nil {
		return nil, err
	}
	trend, err := qList(fmt.Sprintf(`SELECT substr(created_at, 1, 10) AS date, COUNT(*) AS n
		FROM im_conversation WHERE created_at >= %s GROUP BY 1 ORDER BY 1`, since))
	if err != nil {
		return nil, err
	}
	tickets, err := qOne(`SELECT COUNT(*) AS total,
		COALESCE(SUM(CASE WHEN status IN ('resolved','closed') THEN 1 ELSE 0 END), 0) AS resolved
		FROM ticket`)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"days": days, "overview": overview, "by_channel": byChannel, "by_skill_group": bySkill,
		"by_agent": byAgent, "trend": trend, "tickets": tickets,
	}, nil
}
