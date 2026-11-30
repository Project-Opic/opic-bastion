// Package adminconsole —— 智能客服端点(会话/站点/技能组/统计/工单/待补充知识/低分/敏感词)。
package adminconsole

import (
	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// ---------- 技能组 ----------

// SkillGroupList GET /api/admin/cs/skill-groups
func SkillGroupList(c *gin.Context) {
	rows, err := service.SkillGroupList()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

type skillGroupBody struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Strategy string `json:"strategy"`
	Members  string `json:"members"`
	Status   int    `json:"status"`
}

// SkillGroupSave POST/PUT /api/admin/cs/skill-groups
func SkillGroupSave(c *gin.Context) {
	var b skillGroupBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.SkillGroupSave(paramID(c), b.Code, b.Name, b.Strategy, b.Members, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// SkillGroupDelete DELETE /api/admin/cs/skill-groups/:id
func SkillGroupDelete(c *gin.Context) {
	n, err := service.SkillGroupDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 站点 ----------

// SiteList GET /api/admin/cs/sites
func SiteList(c *gin.Context) {
	rows, err := service.SiteList()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

type siteBody struct {
	Name    string `json:"name"`
	SiteKey string `json:"site_key"`
	Domain  string `json:"domain"`
	Channel string `json:"channel"`
	Welcome string `json:"welcome"`
	Status  int    `json:"status"`
}

// SiteSave POST/PUT /api/admin/cs/sites
func SiteSave(c *gin.Context) {
	var b siteBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.SiteSave(paramID(c), b.Name, b.SiteKey, b.Domain, b.Channel, b.Welcome, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// SiteDelete DELETE /api/admin/cs/sites/:id
func SiteDelete(c *gin.Context) {
	n, err := service.SiteDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 会话 ----------

// ConversationList GET /api/admin/cs/conversations
func ConversationList(c *gin.Context) {
	page, err := service.ConversationList(queryInt(c, "page", 1), queryInt(c, "size", 20), c.Query("status"), c.Query("keyword"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

// ConversationGet GET /api/admin/cs/conversations/:id
func ConversationGet(c *gin.Context) {
	detail, err := service.ConversationGet(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, detail)
}

type replyBody struct {
	Content string `json:"content"`
}

// ConversationReply POST /api/admin/cs/conversations/:id/reply
func ConversationReply(c *gin.Context) {
	var b replyBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	u := userOf(c)
	name := u.Username
	if usr, err := service.GetUser(u.ID); err == nil && usr != nil && service.Str(usr["real_name"]) != "" {
		name = service.Str(usr["real_name"])
	}
	res, err := service.ConversationReply(paramID(c), u.ID, name, b.Content)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, res)
}

// ConversationAssign POST /api/admin/cs/conversations/:id/assign
func ConversationAssign(c *gin.Context) {
	u := userOf(c)
	n, err := service.ConversationAssign(paramID(c), u.ID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

type closeBody struct {
	Reason string `json:"reason"`
}

// ConversationClose POST /api/admin/cs/conversations/:id/close
func ConversationClose(c *gin.Context) {
	var b closeBody
	_ = c.ShouldBindJSON(&b)
	n, err := service.ConversationClose(paramID(c), b.Reason)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

type rateBody struct {
	Score   int    `json:"score"`
	Comment string `json:"comment"`
}

// ConversationRate POST /api/admin/cs/conversations/:id/rate
func ConversationRate(c *gin.Context) {
	var b rateBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.ConversationRate(paramID(c), b.Score, b.Comment)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// LowRatingList GET /api/admin/cs/low-ratings
func LowRatingList(c *gin.Context) {
	page, err := service.LowRatingList(queryInt(c, "page", 1), queryInt(c, "size", 20))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

// ---------- 敏感词 ----------

// SensitiveWordList GET /api/admin/cs/sensitive-words
func SensitiveWordList(c *gin.Context) {
	page, err := service.SensitiveWordList(queryInt(c, "page", 1), queryInt(c, "size", 20), c.Query("keyword"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

type sensitiveWordBody struct {
	Word     string `json:"word"`
	Category string `json:"category"`
	Level    string `json:"level"`
	Action   string `json:"action"`
	Status   int    `json:"status"`
}

// SensitiveWordSave POST/PUT /api/admin/cs/sensitive-words
func SensitiveWordSave(c *gin.Context) {
	var b sensitiveWordBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.SensitiveWordSave(paramID(c), b.Word, b.Category, b.Level, b.Action, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// SensitiveWordDelete DELETE /api/admin/cs/sensitive-words/:id
func SensitiveWordDelete(c *gin.Context) {
	n, err := service.SensitiveWordDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// SensitiveCheck POST /api/admin/cs/sensitive-words/check(检测文本,返回脱敏结果)
func SensitiveCheck(c *gin.Context) {
	var b replyBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	masked, hits := service.MaskSensitive(b.Content)
	ok(c, gin.H{"masked": masked, "hits": hits, "hit_count": len(hits)})
}

// ---------- 待补充知识 ----------

// KbMissList GET /api/admin/cs/kb-misses
func KbMissList(c *gin.Context) {
	page, err := service.KbMissList(queryInt(c, "page", 1), queryInt(c, "size", 20), c.Query("status"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

type kbMissBody struct {
	Answer string `json:"answer"`
	Status string `json:"status"`
}

// KbMissSave PUT /api/admin/cs/kb-misses/:id
func KbMissSave(c *gin.Context) {
	var b kbMissBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.KbMissSave(paramID(c), b.Answer, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// KbMissDelete DELETE /api/admin/cs/kb-misses/:id
func KbMissDelete(c *gin.Context) {
	n, err := service.KbMissDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 工单 ----------

// TicketList GET /api/admin/cs/tickets
func TicketList(c *gin.Context) {
	page, err := service.TicketList(queryInt(c, "page", 1), queryInt(c, "size", 20), c.Query("status"), c.Query("keyword"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

type ticketBody struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Priority string `json:"priority"`
	Status   string `json:"status"`
	Assignee string `json:"assignee"`
}

// TicketSave POST/PUT /api/admin/cs/tickets
func TicketSave(c *gin.Context) {
	var b ticketBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.TicketSave(paramID(c), b.Title, b.Content, b.Category, b.Priority, b.Status, b.Assignee)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// TicketDelete DELETE /api/admin/cs/tickets/:id
func TicketDelete(c *gin.Context) {
	n, err := service.TicketDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 统计 ----------

// CsStats GET /api/admin/cs/stats?days=
func CsStats(c *gin.Context) {
	stats, err := service.CsStats(queryInt(c, "days", 7))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, stats)
}
