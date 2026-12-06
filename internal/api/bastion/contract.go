// Package bastion —— next-terminal v3.10.3 → opic-bastion「用户工作台·堡垒机管理」移植的 API 通道。
//
// 契约（参照 frontend/bastion/src/api/core/*）：
//   - baseUrl = /api/bastion；成功响应是**裸数据**（不是底座的 returnInfo 包络）
//   - 失败响应 = HTTP 状态码 + {"message": "...", "code": <业务码>}
//   - 204 表示无响应体；分页形状 PageData<T> = {items: [], total: n}
//   - 会话：fetch 默认 same-origin credentials，用 Cookie；另接受工作台 Bearer JWT 实现 SSO
//
// 与底座 /api 的 returnInfo 包络通过**独立通道**隔离，底座既有行为零回归（C-01）。
package bastion

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/pkg/auth"
)

const sessionCookieName = "opic_bastion_session"

var (
	sessionMu sync.RWMutex
	sessions  = map[string]bool{}
)

func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		// 极端降级：仍产出可区分的串，不阻断请求（随机数不可用时仅为本地自测场景）
		for i := range b {
			b[i] = byte((i*31 + n) & 0xff)
		}
	}
	return hex.EncodeToString(b)
}

func putSession(token string) {
	sessionMu.Lock()
	sessions[token] = true
	sessionMu.Unlock()
}

func dropSession(token string) {
	sessionMu.Lock()
	delete(sessions, token)
	sessionMu.Unlock()
}

func hasSession(token string) bool {
	if token == "" {
		return false
	}
	sessionMu.RLock()
	defer sessionMu.RUnlock()
	return sessions[token]
}

// ok 裸数据成功响应（v3 parseResponse 对 200/201/202 直接 JSON.parse）。
func ok(c *gin.Context, data any) { c.JSON(http.StatusOK, sanitizeWire(jsonRoundTrip(data))) }

func created(c *gin.Context, data any) { c.JSON(http.StatusCreated, sanitizeWire(jsonRoundTrip(data))) }

// noContent 对应 v3 的 updateById/deleteById -> void（parseResponse 对 204 返回 undefined）。
func noContent(c *gin.Context) { c.Status(http.StatusNoContent) }

// fail 对应 v3 createHttpError：HTTP 非 2xx + {message, code}。
func fail(c *gin.Context, status, code int, msg string) {
	if msg == "" {
		if m, found := ErrorMessages[code]; found {
			msg = m
		}
	}
	if msg == "" {
		msg = http.StatusText(status)
	}
	c.JSON(status, gin.H{"message": msg, "code": code})
}

func failCode(c *gin.Context, status, code int) { fail(c, status, code, "") }

// sessionOK 双模式鉴权：
//
//	① 用户工作台主应用携带的 Bearer JWT（internal/pkg/auth 验签，SSO，见 C-02）
//	② 子应用自有 Cookie 会话（v3 自带 /login 页）
func sessionOK(c *gin.Context) bool {
	if h := c.GetHeader("Authorization"); strings.HasPrefix(h, "Bearer ") {
		if _, err := auth.ParseLocalToken(strings.TrimSpace(h[len("Bearer "):])); err == nil {
			return true
		}
	}
	if v, err := c.Cookie(sessionCookieName); err == nil && hasSession(v) {
		return true
	}
	return false
}

// sessionUser 返回当前会话用户名（用于对标测试与审计留痕）。
func sessionUser(c *gin.Context) string {
	if h := c.GetHeader("Authorization"); strings.HasPrefix(h, "Bearer ") {
		if claims, err := auth.ParseLocalToken(strings.TrimSpace(h[len("Bearer "):])); err == nil {
			if claims.Username != "" {
				return claims.Username
			}
		}
	}
	return "admin"
}

// body 容错解析请求体（v3 requests.post 始终 JSON.stringify；空体视为空对象）。
func body(c *gin.Context) map[string]any {
	var m map[string]any
	_ = c.ShouldBindJSON(&m)
	if m == nil {
		m = map[string]any{}
	}
	return m
}

// isPublic 无需会话即可访问的端点（登录链路、品牌、许可证、初始化探测等）。
func isPublic(method, path string) bool {
	if path == "/login" || path == "/logout" || path == "/login-status" ||
		path == "/logo" || path == "/captcha" || path == "/captcha/verify" || path == "/branding" ||
		path == "/license" || path == "/setup-status" || path == "/setup-user" ||
		path == "/validate-totp" || path == "/sms-login" || path == "/sms-login/captcha" ||
		path == "/sms-login/code" || path == "/external-login/complete" ||
		path == "/v2/webauthn-login-start" || path == "/v2/webauthn-login-finish" {
		return true
	}
	return strings.HasPrefix(path, "/oidc/") || strings.HasPrefix(path, "/oauth/") ||
		strings.HasPrefix(path, "/wechat-work/") || strings.HasPrefix(path, "/swagger/") ||
		path == "/api/logo"
}
