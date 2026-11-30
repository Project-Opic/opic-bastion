// Package adminconsole —— AI 与智能体端点(知识库/智能体/用量报表/配额)。
package adminconsole

import (
	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// ---------- 知识库 ----------

// KbDocList GET /api/admin/ai/kb
func KbDocList(c *gin.Context) {
	page, err := service.KbDocList(queryInt(c, "page", 1), queryInt(c, "size", 20), c.Query("keyword"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

// KbDocGet GET /api/admin/ai/kb/:id
func KbDocGet(c *gin.Context) {
	detail, err := service.KbDocGet(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, detail)
}

type kbDocBody struct {
	Title   string `json:"title"`
	Source  string `json:"source"`
	Content string `json:"content"`
}

// KbDocSave POST/PUT /api/admin/ai/kb
func KbDocSave(c *gin.Context) {
	var b kbDocBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	id := paramID(c)
	var n int64
	var err error
	if id == 0 {
		n, err = service.KbDocCreate(b.Title, b.Source, b.Content)
	} else {
		n, err = service.KbDocUpdate(id, b.Title, b.Source, b.Content)
	}
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// KbDocDelete DELETE /api/admin/ai/kb/:id
func KbDocDelete(c *gin.Context) {
	n, err := service.KbDocDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// KbSearch GET /api/admin/ai/kb/search?q=
func KbSearch(c *gin.Context) {
	q := c.Query("q")
	if q == "" {
		c.JSON(200, errcode.Error(errcode.ErrParam, "q 必填"))
		return
	}
	ok(c, service.KbSearch(q, queryInt(c, "limit", 5)))
}

// ---------- 智能体 ----------

// AgentList GET /api/admin/ai/agents
func AgentList(c *gin.Context) {
	rows, err := service.AgentList()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

type agentBody struct {
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Model        string  `json:"model"`
	SystemPrompt string  `json:"system_prompt"`
	Tools        string  `json:"tools"`
	Temperature  float64 `json:"temperature"`
	Status       int     `json:"status"`
}

// AgentSave POST/PUT /api/admin/ai/agents
func AgentSave(c *gin.Context) {
	var b agentBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.AgentSave(paramID(c), b.Code, b.Name, b.Description, b.Model, b.SystemPrompt, b.Tools, b.Temperature, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// AgentDelete DELETE /api/admin/ai/agents/:id
func AgentDelete(c *gin.Context) {
	n, err := service.AgentDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

type agentRunBody struct {
	Input string `json:"input"`
}

// AgentRun POST /api/admin/ai/agents/:id/run
func AgentRun(c *gin.Context) {
	var b agentRunBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	u := userOf(c)
	res, err := service.AgentRun(paramID(c), b.Input, u.Username)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, res)
}

// AgentRuns GET /api/admin/ai/agents/runs
func AgentRuns(c *gin.Context) {
	page, err := service.AgentRunList(queryInt64(c, "agent_id", 0), queryInt(c, "page", 1), queryInt(c, "size", 20))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

// ---------- 用量与配额 ----------

// AIUsage GET /api/admin/ai/usage?days=
func AIUsage(c *gin.Context) {
	report, err := service.UsageReport(queryInt(c, "days", 30))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, report)
}

// AIQuotaList GET /api/admin/ai/quotas
func AIQuotaList(c *gin.Context) {
	rows, err := service.QuotaList()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

type quotaBody struct {
	Scope       string `json:"scope"`
	ScopeValue  string `json:"scope_value"`
	Period      string `json:"period"`
	LimitTokens int64  `json:"limit_tokens"`
	Enabled     int    `json:"enabled"`
}

// AIQuotaSave POST/PUT /api/admin/ai/quotas
func AIQuotaSave(c *gin.Context) {
	var b quotaBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.QuotaSave(paramID(c), b.Scope, b.ScopeValue, b.Period, b.LimitTokens, b.Enabled)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// AIQuotaDelete DELETE /api/admin/ai/quotas/:id
func AIQuotaDelete(c *gin.Context) {
	n, err := service.QuotaDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// AIQuotaReset POST /api/admin/ai/quotas/:id/reset
func AIQuotaReset(c *gin.Context) {
	n, err := service.QuotaReset(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}
