// 管理控制台写操作审计 —— 操作日志埋点（用户规则 2026-10）。
//
// 对 /api/admin/* 的 POST/PUT/DELETE 统一记录 audit_logs（action='OPERATE'），
// detail 含方法/路径/请求体摘要（密钥与口令字段脱敏）。以后新增管理接口自动纳入。
package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	// CtxUserID/CtxUsername 位于 service 包(context 键)
)

// sensitiveRe 请求体摘要脱敏（api_key/client_secret/password/new_password/jwt_secret 等字段值）。
var sensitiveRe = regexp.MustCompile(`(?i)("(?:api_key|client_secret|password|new_password|jwt_secret|secret)"\s*:\s*")([^"]*)(")`)

// OperationAudit 管理写操作审计中间件（须挂在 LoginRequired 之后以取到用户）。
func OperationAudit() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := strings.ToUpper(c.Request.Method)
		if method != http.MethodPost && method != http.MethodPut && method != http.MethodDelete {
			c.Next()
			return
		}
		// 缓存请求体摘要(handler 仍可正常绑定)
		// ⚠ 只截取前 4KB 用于日志,剩余部分必须原样交回 handler:
		// 早期实现用 bytes.NewBuffer(raw) 覆盖 body,会把 >4KB 的管理写请求静默截断
		// (知识库长文档/批量设置等直接 JSON 解析失败)。
		var bodySnippet string
		if c.Request.Body != nil {
			original := c.Request.Body
			raw, _ := io.ReadAll(io.LimitReader(original, 4<<10))
			c.Request.Body = &auditBody{Reader: io.MultiReader(bytes.NewReader(raw), original), Closer: original}
			if json.Valid(raw) {
				bodySnippet = sensitiveRe.ReplaceAllString(string(raw), `${1}***${3}`)
			}
		}

		c.Next()

		// 仅记录成功写操作（业务失败由 errcode 信封体现在 body,但 200+失败也留痕价值有限;
		// 以 HTTP 状态为准,2xx 记 OPERATE）
		if c.Writer.Status() < 200 || c.Writer.Status() >= 300 {
			return
		}
		uid, uname := commonUserOf(c)
		detail := method + " " + c.Request.URL.Path
		if bodySnippet != "" {
			detail += " " + truncateStr2(bodySnippet, 240)
		}
		service.WriteAuditEx(nil, uid, uname, "OPERATE", detail, c.ClientIP(), service.Geo{}, c.Request.UserAgent())
	}
}

// commonUserOf 从请求上下文取登录用户(LoginRequired 已写入;取不到则为 anonymous)。
func commonUserOf(c *gin.Context) (id int64, username string) {
	ctx := c.Request.Context()
	if v := ctx.Value(service.CtxUserID); v != nil {
		switch x := v.(type) {
		case int64:
			id = x
		case float64:
			id = int64(x)
		}
	}
	if v := ctx.Value(service.CtxUsername); v != nil {
		username, _ = v.(string)
	}
	if username == "" {
		username = "anonymous"
	}
	return id, username
}

// auditBody 把"已读前缀 + 原 body 剩余"拼回请求体,并保留原 Closer。
type auditBody struct {
	io.Reader
	io.Closer
}

// truncateStr2 截断字符串(按字节,用于日志摘要)。
func truncateStr2(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
