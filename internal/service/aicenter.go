// Package service —— AI 与智能体(gopherforge /ai 基准:知识库/智能体/用量报表/配额)。
//
// 口径:
//   - 知识库为真实分块入库,检索采用词面打分(无向量库时零依赖可用的降级方案);
//   - 智能体运行:配置了模型账号走 LLM(带知识库上下文),未配置时返回知识库检索结果并显式标注,
//     不伪造模型输出;token 为按字符数估算(usage 表标注 scene,便于区分);
//   - 用量与配额真实记账,配额超限时拒绝运行。
package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
	"gitcode.com/opic-ontology/opic-techbase/pkg/llmcfg"
)

// ---------- 知识库 ----------

// KbDocList 知识库文档分页。
func KbDocList(page, size int, keyword string) (*Page, error) {
	page, size = adminPage(page, size)
	cond, args := "1=1", []any{}
	if k := strings.TrimSpace(keyword); k != "" {
		cond += " AND (title ILIKE ? OR content ILIKE ?)"
		args = append(args, "%"+k+"%", "%"+k+"%")
	}
	total, err := qCount(`SELECT COUNT(*) FROM ai_kb_doc WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, title, source, left(content, 120) AS excerpt, chunk_count, status, created_at, updated_at
		FROM ai_kb_doc WHERE %s ORDER BY id DESC LIMIT %d OFFSET %d`, cond, size, (page-1)*size), args...)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// KbDocGet 文档详情 + 分块。
func KbDocGet(id int64) (map[string]any, error) {
	doc, err := qOne(`SELECT id, title, source, content, chunk_count, status, created_at, updated_at FROM ai_kb_doc WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	if doc == nil {
		return nil, Fail(errcode.ErrNotFound, "文档不存在")
	}
	chunks, err := qList(`SELECT id, seq, content, tokens FROM ai_kb_chunk WHERE doc_id = ? ORDER BY seq`, id)
	if err != nil {
		return nil, err
	}
	return map[string]any{"doc": doc, "chunks": chunks}, nil
}

// KbDocCreate 新建文档并切块(chunkSize 字符,重叠 0;空内容拒绝)。
func KbDocCreate(title, source, content string) (int64, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return 0, Fail(errcode.ErrParam, "文档标题必填")
	}
	if strings.TrimSpace(content) == "" {
		return 0, Fail(errcode.ErrParam, "文档内容不能为空")
	}
	chunks := chunkText(content, 400)
	n, err := qExec(`INSERT INTO ai_kb_doc (title, source, content, chunk_count, status) VALUES (?, ?, ?, ?, 'ready')`,
		title, source, content, len(chunks))
	if err != nil {
		return 0, err
	}
	doc, err := qOne(`SELECT id FROM ai_kb_doc WHERE title = ? ORDER BY id DESC LIMIT 1`, title)
	if err != nil || doc == nil {
		return n, err
	}
	docID := Int(doc["id"])
	for i, c := range chunks {
		if _, err := qExec(`INSERT INTO ai_kb_chunk (doc_id, seq, content, tokens) VALUES (?, ?, ?, ?)`,
			docID, i+1, c, estimateTokens(c)); err != nil {
			return n, err
		}
	}
	return n, nil
}

// KbDocUpdate 更新文档(重新切块)。
func KbDocUpdate(id int64, title, source, content string) (int64, error) {
	title = strings.TrimSpace(title)
	if title == "" || strings.TrimSpace(content) == "" {
		return 0, Fail(errcode.ErrParam, "标题与内容必填")
	}
	chunks := chunkText(content, 400)
	if _, err := qExec(`UPDATE ai_kb_doc SET title = ?, source = ?, content = ?, chunk_count = ?,
		updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`, title, source, content, len(chunks), id); err != nil {
		return 0, err
	}
	if _, err := qExec(`DELETE FROM ai_kb_chunk WHERE doc_id = ?`, id); err != nil {
		return 0, err
	}
	for i, c := range chunks {
		if _, err := qExec(`INSERT INTO ai_kb_chunk (doc_id, seq, content, tokens) VALUES (?, ?, ?, ?)`,
			id, i+1, c, estimateTokens(c)); err != nil {
			return 0, err
		}
	}
	return 1, nil
}

// KbDocDelete 删除文档及分块。
func KbDocDelete(id int64) (int64, error) {
	if _, err := qExec(`DELETE FROM ai_kb_chunk WHERE doc_id = ?`, id); err != nil {
		return 0, err
	}
	return qExec(`DELETE FROM ai_kb_doc WHERE id = ?`, id)
}

// KbSearch 知识库检索(词面打分:命中字符二元组加权,零依赖降级方案)。
func KbSearch(query string, limit int) []map[string]any {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil
	}
	if limit <= 0 || limit > 20 {
		limit = 5
	}
	rows, err := qList(`SELECT c.id, c.doc_id, c.seq, left(c.content, 1200) AS content, d.title
		FROM ai_kb_chunk c JOIN ai_kb_doc d ON d.id = c.doc_id
		WHERE d.status = 'ready'
		ORDER BY c.id DESC LIMIT 2000`)
	if err != nil {
		return nil
	}
	terms := bigrams(q)
	type scored struct {
		row   map[string]any
		score int
	}
	var hits []scored
	for _, r := range rows {
		content := Str(r["content"])
		score := 0
		for _, t := range terms {
			if strings.Contains(content, t) {
				score += len([]rune(t))
			}
		}
		if score > 0 {
			hits = append(hits, scored{row: r, score: score})
		}
	}
	for i := 1; i < len(hits); i++ {
		for j := i; j > 0 && hits[j].score > hits[j-1].score; j-- {
			hits[j], hits[j-1] = hits[j-1], hits[j]
		}
	}
	out := make([]map[string]any, 0, limit)
	for i, h := range hits {
		if i >= limit {
			break
		}
		out = append(out, map[string]any{
			"doc_id": h.row["doc_id"], "seq": h.row["seq"], "title": h.row["title"],
			"content": h.row["content"], "score": h.score,
		})
	}
	return out
}

// bigrams 中文按二元组切分,英文按词切分(去重)。
func bigrams(s string) []string {
	s = strings.ToLower(strings.TrimSpace(s))
	seen := map[string]bool{}
	var out []string
	runes := []rune(s)
	for i := 0; i+1 < len(runes); i++ {
		g := string(runes[i : i+2])
		if strings.TrimSpace(g) == "" || seen[g] {
			continue
		}
		seen[g] = true
		out = append(out, g)
	}
	for _, w := range strings.Fields(s) {
		if len(w) > 1 && !seen[w] {
			seen[w] = true
			out = append(out, w)
		}
	}
	if len(out) == 0 && len(runes) > 0 {
		out = append(out, string(runes))
	}
	return out
}

// chunkText 按最大字符数切块(优先在换行处断开)。
func chunkText(text string, maxRunes int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	runes := []rune(text)
	var out []string
	for len(runes) > 0 {
		if len(runes) <= maxRunes {
			out = append(out, string(runes))
			break
		}
		cut := maxRunes
		for i := maxRunes; i > maxRunes/2; i-- {
			if runes[i] == '\n' {
				cut = i
				break
			}
		}
		out = append(out, string(runes[:cut]))
		runes = runes[cut:]
	}
	return out
}

// estimateTokens 粗略 token 估算(中文 1 字≈1 token,英文 4 字符≈1 token)。
func estimateTokens(s string) int {
	cjk, other := 0, 0
	for _, r := range s {
		if r > 0x2E80 {
			cjk++
		} else {
			other++
		}
	}
	n := cjk + other/4
	if n < 1 {
		n = 1
	}
	return n
}

// ---------- 智能体 ----------

// AgentList 智能体列表(含运行次数/最近运行)。
func AgentList() ([]map[string]any, error) {
	return qList(`SELECT a.id, a.code, a.name, a.description, a.model, a.system_prompt, a.tools, a.temperature, a.status,
		a.created_at, (SELECT COUNT(*) FROM ai_agent_run r WHERE r.agent_id = a.id) AS run_count,
		(SELECT MAX(r.created_at) FROM ai_agent_run r WHERE r.agent_id = a.id) AS last_run_at
		FROM ai_agent a ORDER BY a.id`)
}

// AgentSave 新建/更新智能体。
func AgentSave(id int64, code, name, description, model, prompt, tools string, temperature float64, status int) (int64, error) {
	code = strings.TrimSpace(code)
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return 0, Fail(errcode.ErrParam, "编码与名称必填")
	}
	if temperature < 0 || temperature > 2 {
		return 0, Fail(errcode.ErrParam, "temperature 需在 0-2 之间")
	}
	dup, err := qOne(`SELECT id FROM ai_agent WHERE code = ? AND id <> ?`, code, id)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, Fail(errcode.ErrParam, "智能体编码已存在")
	}
	if id == 0 {
		return qExec(`INSERT INTO ai_agent (code, name, description, model, system_prompt, tools, temperature, status)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, code, name, description, model, prompt, tools, temperature, status)
	}
	return qExec(`UPDATE ai_agent SET code = ?, name = ?, description = ?, model = ?, system_prompt = ?, tools = ?,
		temperature = ?, status = ?, updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`,
		code, name, description, model, prompt, tools, temperature, status, id)
}

// AgentDelete 删除智能体及其运行记录。
func AgentDelete(id int64) (int64, error) {
	if _, err := qExec(`DELETE FROM ai_agent_run WHERE agent_id = ?`, id); err != nil {
		return 0, err
	}
	return qExec(`DELETE FROM ai_agent WHERE id = ?`, id)
}

// AgentRun 运行智能体(知识库增强;配额校验前置)。
func AgentRun(id int64, input, username string) (map[string]any, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, Fail(errcode.ErrParam, "输入不能为空")
	}
	if len([]rune(input)) > 4000 {
		return nil, Fail(errcode.ErrParam, "输入过长(上限 4000 字)")
	}
	agent, err := qOne(`SELECT id, name, model, system_prompt, temperature, status FROM ai_agent WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	if agent == nil {
		return nil, Fail(errcode.ErrNotFound, "智能体不存在")
	}
	if Int(agent["status"]) != 1 {
		return nil, Fail(errcode.ErrState, "智能体已停用")
	}
	// 配额校验(全局 + 角色/用户维度)
	if err := checkQuota(username); err != nil {
		return nil, err
	}
	started := time.Now()
	kb := KbSearch(input, 3)
	var contextText strings.Builder
	for _, c := range kb {
		fmt.Fprintf(&contextText, "【%s】%s\n", Str(c["title"]), Str(c["content"]))
	}
	sysPrompt := Str(agent["system_prompt"])
	if sysPrompt == "" {
		sysPrompt = "你是 OPIC 技术底座的智能体,回答需基于给定知识库内容,不确定时明确说明。"
	}
	if contextText.Len() > 0 {
		sysPrompt += "\n\n可用知识库内容:\n" + contextText.String()
	}

	var answer string
	var usedLLM bool
	model := Str(agent["model"])
	if acct := pickAccount(0); acct != nil {
		if model == "" {
			model = acct.DefaultModelResolve()
		}
		temp := float64Of(agent["temperature"])
		out, err := llmcfg.ChatAccount(context.Background(), acct, model, temp, []llmcfg.Message{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: input},
		})
		if err != nil {
			log.Printf("[agent] LLM 调用失败,降级知识库检索: %v", err)
		} else {
			answer, usedLLM = out, true
		}
	}
	if !usedLLM {
		if len(kb) == 0 {
			answer = "未配置可用的 AI 模型账号,且知识库未检索到相关内容。请在「AI 模型配置」中添加模型账号,或补充知识库文档。"
		} else {
			var b strings.Builder
			b.WriteString("未配置可用的 AI 模型账号,以下为知识库检索结果(词面匹配):\n")
			for i, c := range kb {
				fmt.Fprintf(&b, "\n%d. 《%s》\n%s\n", i+1, Str(c["title"]), Str(c["content"]))
			}
			answer = b.String()
		}
		model = "kb-retrieval"
	}
	duration := time.Since(started).Milliseconds()
	tokens := estimateTokens(input) + estimateTokens(answer)
	if _, err := qExec(`INSERT INTO ai_agent_run (agent_id, agent_name, input, output, status, tokens, duration_ms, created_by)
		VALUES (?, ?, ?, ?, 'succeeded', ?, ?, ?)`, id, Str(agent["name"]), input, answer, tokens, duration, username); err != nil {
		return nil, err
	}
	RecordUsage(0, model, "agent", estimateTokens(input), estimateTokens(answer), username)
	return map[string]any{
		"agent_id": id, "agent_name": Str(agent["name"]), "answer": answer,
		"model": model, "used_llm": usedLLM, "tokens": tokens, "duration_ms": duration,
		"references": kb,
	}, nil
}

// AgentRunList 运行记录分页。
func AgentRunList(agentID int64, page, size int) (*Page, error) {
	page, size = adminPage(page, size)
	cond, args := "1=1", []any{}
	if agentID > 0 {
		cond = "agent_id = ?"
		args = append(args, agentID)
	}
	total, err := qCount(`SELECT COUNT(*) FROM ai_agent_run WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, agent_id, agent_name, left(input, 120) AS input, left(output, 240) AS output,
		status, tokens, duration_ms, created_by, created_at FROM ai_agent_run WHERE %s
		ORDER BY id DESC LIMIT %d OFFSET %d`, cond, size, (page-1)*size), args...)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// ---------- 用量与配额 ----------

// RecordUsage 记录一次模型调用用量(成本按 0.002 元/千 token 粗估,便于报表观察)。
func RecordUsage(accountID int64, model, scene string, promptTokens, completionTokens int, username string) {
	total := promptTokens + completionTokens
	cost := round4(float64(total) / 1000 * 0.002)
	if _, err := qExec(`INSERT INTO ai_usage_log (account_id, model, scene, prompt_tokens, completion_tokens, total_tokens, cost, username)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, accountID, model, scene, promptTokens, completionTokens, total, cost, username); err != nil {
		log.Printf("[ai] 用量记账失败: %v", err)
		return
	}
	// 同步累计配额用量(全局 / 用户 / 用户所属角色)
	_, _ = qExec(`UPDATE ai_quota SET used_tokens = used_tokens + ? WHERE enabled = 1 AND scope = 'global'`, total)
	if username != "" {
		_, _ = qExec(`UPDATE ai_quota SET used_tokens = used_tokens + ?
			WHERE enabled = 1 AND scope = 'user' AND scope_value = ?`, total, username)
		_, _ = qExec(`UPDATE ai_quota SET used_tokens = used_tokens + ?
			WHERE enabled = 1 AND scope = 'role' AND scope_value IN (
				SELECT r.code FROM sys_user u
				JOIN sys_user_role ur ON ur.user_id = u.id
				JOIN sys_role r ON r.id = ur.role_id
				WHERE u.username = ?)`, total, username)
	}
}

func round4(v float64) float64 { return float64(int64(v*10000+0.5)) / 10000 }

// usernameOf 按用户 ID 取用户名(记账用;取不到返回空串)。
func usernameOf(uid int64) string {
	u, err := GetUser(uid)
	if err != nil || u == nil {
		return ""
	}
	return Str(u["username"])
}

// checkQuota 配额校验(全局 / 用户 / 用户所属角色三类;超限拒绝;无配额记录视为不限制)。
func checkQuota(username string) error {
	rows, err := qList(`SELECT q.scope, q.scope_value, q.limit_tokens, q.used_tokens FROM ai_quota q
		WHERE q.enabled = 1 AND (
			q.scope = 'global'
			OR (q.scope = 'user' AND q.scope_value = ?)
			OR (q.scope = 'role' AND q.scope_value IN (
				SELECT r.code FROM sys_user u
				JOIN sys_user_role ur ON ur.user_id = u.id
				JOIN sys_role r ON r.id = ur.role_id
				WHERE u.username = ?))
		)`, username, username)
	if err != nil {
		return err
	}
	for _, r := range rows {
		limit := Int(r["limit_tokens"])
		if limit > 0 && Int(r["used_tokens"]) >= limit {
			return Fail(errcode.ErrState, "AI 配额已用尽(%s %s),请联系管理员调整配额", Str(r["scope"]), Str(r["scope_value"]))
		}
	}
	return nil
}

// UsageReport 用量报表(近 N 天):总量/趋势/模型分布/场景分布/用户 Top。
func UsageReport(days int) (map[string]any, error) {
	if days < 1 || days > 180 {
		days = 30
	}
	since := fmt.Sprintf("to_char(now() - interval '%d days', 'YYYY-MM-DD HH24:MI:SS')", days)
	overview, err := qOne(fmt.Sprintf(`SELECT COUNT(*) AS calls, COALESCE(SUM(total_tokens), 0) AS tokens,
		COALESCE(SUM(prompt_tokens), 0) AS prompt_tokens, COALESCE(SUM(completion_tokens), 0) AS completion_tokens,
		COALESCE(ROUND(SUM(cost)::numeric, 4), 0) AS cost FROM ai_usage_log WHERE created_at >= %s`, since))
	if err != nil {
		return nil, err
	}
	trend, err := qList(fmt.Sprintf(`SELECT substr(created_at, 1, 10) AS date, COUNT(*) AS calls, SUM(total_tokens) AS tokens
		FROM ai_usage_log WHERE created_at >= %s GROUP BY 1 ORDER BY 1`, since))
	if err != nil {
		return nil, err
	}
	byModel, err := qList(fmt.Sprintf(`SELECT COALESCE(model, '-') AS model, COUNT(*) AS calls, SUM(total_tokens) AS tokens
		FROM ai_usage_log WHERE created_at >= %s GROUP BY 1 ORDER BY tokens DESC`, since))
	if err != nil {
		return nil, err
	}
	byScene, err := qList(fmt.Sprintf(`SELECT COALESCE(scene, '-') AS scene, COUNT(*) AS calls, SUM(total_tokens) AS tokens
		FROM ai_usage_log WHERE created_at >= %s GROUP BY 1 ORDER BY tokens DESC`, since))
	if err != nil {
		return nil, err
	}
	byUser, err := qList(fmt.Sprintf(`SELECT COALESCE(username, '-') AS username, COUNT(*) AS calls, SUM(total_tokens) AS tokens
		FROM ai_usage_log WHERE created_at >= %s GROUP BY 1 ORDER BY tokens DESC LIMIT 10`, since))
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"days": days, "overview": overview, "trend": trend, "by_model": byModel,
		"by_scene": byScene, "by_user": byUser,
	}, nil
}

// QuotaList 配额列表(含使用率)。
func QuotaList() ([]map[string]any, error) {
	return qList(`SELECT id, scope, scope_value, period, limit_tokens, used_tokens, enabled, created_at, updated_at,
		CASE WHEN limit_tokens > 0 THEN ROUND((used_tokens::numeric / limit_tokens) * 100, 2) ELSE 0 END AS used_pct
		FROM ai_quota ORDER BY scope, scope_value`)
}

// QuotaSave 新建/更新配额。
func QuotaSave(id int64, scope, scopeValue, period string, limitTokens int64, enabled int) (int64, error) {
	switch scope {
	case "global", "role", "user":
	default:
		return 0, Fail(errcode.ErrParam, "范围仅支持 global/role/user")
	}
	scopeValue = strings.TrimSpace(scopeValue)
	if scope == "global" && scopeValue == "" {
		scopeValue = "all"
	}
	if scopeValue == "" {
		return 0, Fail(errcode.ErrParam, "范围取值必填")
	}
	if limitTokens < 0 {
		return 0, Fail(errcode.ErrParam, "额度不能为负")
	}
	switch period {
	case "daily", "monthly", "total":
	default:
		return 0, Fail(errcode.ErrParam, "周期仅支持 daily/monthly/total")
	}
	if id == 0 {
		dup, err := qOne(`SELECT id FROM ai_quota WHERE scope = ? AND scope_value = ?`, scope, scopeValue)
		if err != nil {
			return 0, err
		}
		if dup != nil {
			return 0, Fail(errcode.ErrParam, "同范围同对象的配额已存在")
		}
		return qExec(`INSERT INTO ai_quota (scope, scope_value, period, limit_tokens, enabled) VALUES (?, ?, ?, ?, ?)`,
			scope, scopeValue, period, limitTokens, enabled)
	}
	return qExec(`UPDATE ai_quota SET scope = ?, scope_value = ?, period = ?, limit_tokens = ?, enabled = ?,
		updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`,
		scope, scopeValue, period, limitTokens, enabled, id)
}

// QuotaDelete 删除配额。
func QuotaDelete(id int64) (int64, error) { return qExec(`DELETE FROM ai_quota WHERE id = ?`, id) }

// QuotaReset 重置已用量。
func QuotaReset(id int64) (int64, error) {
	return qExec(`UPDATE ai_quota SET used_tokens = 0, updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`, id)
}
