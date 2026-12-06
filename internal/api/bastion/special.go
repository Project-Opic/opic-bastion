package bastion

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// specialHandlers：静态端点逐条实现其可观察形状。
// 键为 "<METHOD> <path>"（path 已去掉 /api/bastion 前缀）。
// 其余 245 条路径形态由 routes.go 的通用分发覆盖。
var specialHandlers = map[string]gin.HandlerFunc{
	"POST /portal/sessions":               handleCreateSession,
	"POST /login":                         handleLogin,
	"POST /logout":                        handleLogout,
	"GET /login-status":                   handleLoginStatus,
	"GET /captcha":                        handleCaptcha,
	"POST /captcha/verify":                handleCaptchaVerify,
	"POST /validate-totp":                 handleValidateTotp,
	"POST /sms-login":                     handleSMSLogin,
	"GET /sms-login/captcha":              handleCaptcha,
	"POST /sms-login/code":                handleSendCode,
	"GET /branding":                       handleBranding,
	"GET /license":                        handleLicense,
	"GET /admin/license":                  handleAdminLicense,
	"GET /setup-status":                   handleSetupStatus,
	"POST /setup-user":                    handleSetupUser,
	"GET /account/info":                   handleAccountInfo,
	"GET /portal/access-preferences":      handleAccessPreferences,
	"GET /admin/menus":                    handleAdminMenus,
	"GET /properties":                     handlePropertiesGet,
	"PUT /properties":                     handlePropertiesPut,
	"GET /access/settings":                handleAccessSettingsGet,
	"PUT /access/settings":                handleAccessSettingsPut,
	"GET /agent/version":                  handleAgentVersion,
	"GET /swagger/doc.json":               handleSwagger,
	"GET /admin/monitoring/overview":      handleMonitoringOverview,
	"GET /admin/monitoring/global-status": handleGlobalStatus,
	// 2026-12-06 线上缺陷修复：这三个端点此前共用 handleDashboardStats 返回对象，
	// 但前端 DashboardPage.tsx 把 asset-types / date-counter 当数组用（.map / AreaChart data），
	// 根路由一挂载即 TypeError 白屏。形状以 dashboard-api.ts 的 TypeScript 标注为准。
	"GET /admin/dashboard/asset-types":     handleEmptyArray,
	"GET /admin/dashboard/time-counter":    handleTimeCounter,
	"GET /admin/dashboard/v2/date-counter": handleEmptyArray,
	"GET /logo":                            handleLogo,
	// 浏览器登录复测抓到的 404：版本检查 / 客户端 IP 走 silent 模式，
	// 但控制台仍报资源 404；按前端 TypeScript 声明返回默认对象，不伪装成功。
	"GET /admin/properties/latest-version": handleLatestVersion,
	"GET /admin/properties/client-ips":     handleClientIPs,
	"GET /overview/counter":                handleDashboardStats,
	"GET /overview/date-counter":           handleDashboardStats,
	"GET /overview/asset":                  handleDashboardStats,
	"GET /overview/ps":                     handleDashboardStats,
	"GET /tags":                            handleEmptyArray,
	"GET /storages/shares":                 handleEmptyArray,
	"GET /ai/conversations":                handleEmptyArray,
	"GET /admin/ai/profiles":               handleEmptyArray,
	"GET /admin/notifications/approval":    handleEmptyObject,
	"GET /admin/notifications/recipients":  handleEmptyArray,
	"GET /admin/geodata":                   handleEmptyObject,
	"GET /admin/http-proxy/config":         handleEmptyObject,
	// 以下两个接口的前端标注是 interface（对象），此前误返回空数组：
	// ai-api.ts:128 as AIModelOptions；http-proxy-api.ts:29 as HTTPProxyPages。
	"GET /admin/http-proxy/default-pages":       handleEmptyObject,
	"GET /ai/model-options":                     handleEmptyObject,
	"GET /ai/preferences":                       handleEmptyObject,
	"GET /account/notification-preferences":     handleNotificationPreferences,
	"GET /account/password-policy":              handlePasswordPolicy,
	"GET /account/security-token/support-types": handleAuthTypes,
	"GET /account/ssh-keys":                     handleEmptyArray,
	"GET /account/webauthn/credentials":         handleEmptyArray,
	"GET /account/access-token":                 handleEmptyArray,
	"GET /account/client-cert":                  handleNull,
	"GET /account/oidc-server-consents":         handleEmptyArray,
	"GET /account/reload-totp":                  handleTotp,
	"GET /account/db-proxy-info":                handleEmptyObject,
	"GET /admin/website-temp-allow":             handleEmptyArray,
	"GET /oauth/consent":                        handleOAuthConsent,
	"GET /oidc/server/consent":                  handleEmptyObject,
}

// 参照前端 menus.tsx 的全部菜单键（10 组）+ 页面直连路由键。
// checked=true 表示管理员拥有全部菜单，保证 18 个页面模块全部可达。
var menuKeys = []string{
	"dashboard", "resource", "asset", "database-asset", "website", "credential",
	"certificate", "ip-set", "snippet", "storage",
	"identity", "user", "role", "department", "access-policy", "login-locked", "oidc-client",
	"authorised", "authorised-asset", "authorised-database-asset", "authorised-website",
	"strategy", "command-filter",
	"work-order", "db-work-order", "access-request",
	"log-audit", "online-session", "offline-session", "exec-command-log", "filesystem-log",
	"access-log", "access-log-stats", "login-log", "operation-log", "database-sql-log",
	"sysops", "scheduled-task", "credential-rotation", "tools", "monitoring", "system-event",
	"gateway", "ssh-gateway", "agent-gateway", "gateway-group", "network-proxy",
	"setting", "access", "ai", "agent", "portal", "info", "my-info", "my-asset",
	"my-file", "my-command", "batch-command", "execute-command",
}

func menuList() []map[string]any {
	out := make([]map[string]any, 0, len(menuKeys))
	for _, k := range menuKeys {
		out = append(out, map[string]any{"key": k, "checked": true})
	}
	return out
}

func handleLogin(c *gin.Context) {
	b := body(c)
	username, _ := b["username"].(string)
	password, _ := b["password"].(string)
	// 参照实例管理员凭据（老板给定 admin/admin）；SSO 场景由 Bearer 令牌直达，不走此处。
	if username != "admin" || password != "admin" {
		fail(c, http.StatusBadRequest, 10004, "")
		return
	}
	token := randomToken(32)
	putSession(token)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, token, 86400, "/", "", false, true)
	ok(c, gin.H{"token": token, "needTotp": false})
}

func handleLogout(c *gin.Context) {
	if v, err := c.Cookie(sessionCookieName); err == nil {
		dropSession(v)
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, "", -1, "/", "", false, true)
	noContent(c)
}

func handleLoginStatus(c *gin.Context) {
	status := "Unlogged"
	if sessionOK(c) {
		status = "Logged In"
	}
	ok(c, gin.H{
		"status": status, "passwordEnabled": true, "ldapEnabled": false,
		"captchaEnabled": false, "smsEnabled": false, "webauthnEnabled": false,
		"wechatWorkEnabled": false, "oidcEnabled": false,
	})
}

func handleCaptcha(c *gin.Context) {
	ok(c, gin.H{"enabled": false, "key": "", "image": "", "tile": "",
		"width": 0, "height": 0, "tileWidth": 0, "tileHeight": 0, "tileY": 0})
}

func handleCaptchaVerify(c *gin.Context) {
	b := body(c)
	key, _ := b["key"].(string)
	if key == "" {
		key = randomToken(8)
	}
	ok(c, gin.H{"key": key, "expiresIn": 300})
}

func handleSendCode(c *gin.Context) {
	ok(c, gin.H{"challengeId": randomToken(16), "destination": "", "expiresIn": 300, "retryAfter": 60})
}

func handleSMSLogin(c *gin.Context) {
	token := randomToken(32)
	putSession(token)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, token, 86400, "/", "", false, true)
	ok(c, gin.H{"token": token, "needTotp": false})
}

func handleValidateTotp(c *gin.Context) {
	token := randomToken(32)
	putSession(token)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, token, 86400, "/", "", false, true)
	ok(c, gin.H{"token": token, "needTotp": false})
}

func handleBranding(c *gin.Context) {
	// 前端 Branding 接口声明 5 个字段（branding-api.ts:3）；参照实例实测 name/copyright
	// 为官方品牌文案，这里保留工作台定制文案，但字段集合必须齐全，否则前端读到 undefined。
	ok(c, gin.H{
		"name": "Next Terminal", "copyright": "Copyright © 2020-2026 dushixiang, All Rights Reserved.",
		"version": "v3.10.3", "icp": "", "debug": false,
	})
}

// handleLicense 对应 /license（SimpleLicense 输入），handleAdminLicense 对应 /admin/license。
// 二者在参照实例里是不同形状：前者 4 字段、后者 License 对象。此前共用同一 handler 且
// /admin/license 被形状表强制成数组，是 C007 的错误推断（误把 group= 当作 Api<T> getAll）。
func handleLicense(c *gin.Context) { ok(c, decodeTemplate(simpleLicenseTemplate)) }

func handleAdminLicense(c *gin.Context) { ok(c, decodeTemplate(adminLicenseTemplate)) }

func handleSetupStatus(c *gin.Context) { ok(c, decodeTemplate(setupStatusTemplate)) }

func handleSetupUser(c *gin.Context) { noContent(c) }

func handleAccountInfo(c *gin.Context) {
	perms := make([]map[string]string, 0, len(EndpointSpecs))
	for _, s := range EndpointSpecs {
		perms = append(perms, map[string]string{"method": s.Method, "path": "/api" + s.Path})
	}
	ok(c, gin.H{
		"id": "admin", "username": sessionUser(c), "nickname": "超级管理员", "type": "admin",
		"status": "enabled", "recording": "enabled", "watermark": "disabled",
		"enabledTotp": false, "mfaEnabled": false, "forceTotpEnabled": false,
		"needChangePassword": false, "passwordSet": true,
		"accessRequestEnabled": true, "apiKeyAccessEnabled": true, "dev": false,
		"language": "zh-CN", "mail": "", "phone": "",
		"mailVerificationEnabled": false, "smsVerificationEnabled": false,
		"roles": []string{"admin"}, "permissions": perms, "menus": menuList(),
		"departments": []any{}, "roleDetails": []any{},
		"createdAt": 0, "lastLoginAt": 0,
	})
}

// /admin/menus 是角色编辑用的菜单树 TreeNode[]（role-api.ts:29），与 account/info 里
// 扁平的 {key,checked} 权限清单（menuList）是两个不同端点，不能共用。
func handleAdminMenus(c *gin.Context) { ok(c, decodeTemplate(adminMenusTemplate)) }

func handlePropertiesGet(c *gin.Context) {
	if v, found := getEntity("properties", "global"); found {
		ok(c, v)
		return
	}
	ok(c, defaultProperties())
}

func handlePropertiesPut(c *gin.Context) {
	ok(c, upsertEntity("properties", "global", body(c)))
}

func defaultProperties() map[string]any {
	return map[string]any{
		"id": "global", "systemName": "Next Terminal", "language": "zh-CN",
		"theme": "light", "passwordLoginEnabled": true, "totpEnabled": false,
		"ldapEnabled": false, "smsEnabled": false, "webauthnEnabled": false,
		"oidcEnabled": false, "wechatWorkEnabled": false,
	}
}

func handleAccessSettingsGet(c *gin.Context) {
	if v, found := getEntity("access", "settings"); found {
		ok(c, v)
		return
	}
	ok(c, map[string]any{"id": "settings", "watermarkEnabled": false, "recordingEnabled": true})
}

func handleAccessSettingsPut(c *gin.Context) {
	ok(c, upsertEntity("access", "settings", body(c)))
}

func handleAgentVersion(c *gin.Context) { ok(c, gin.H{"version": "3.10.3"}) }

func handleDashboardStats(c *gin.Context) {
	ok(c, gin.H{
		"assetCount": 0, "userCount": 1, "onlineSessionCount": 0,
		"todaySessionCount": 0, "assetTypes": []any{}, "dateCounter": []any{},
		"counter": gin.H{"assets": 0, "users": 1, "sessions": 0, "credentials": 0},
	})
}

// handleTimeCounter 对齐 dashboard-api.ts 的 TimeCounter 接口全字段。
// 前端用可选链读取，缺失字段只会显示 0；这里给全字段以保证首屏无未定义值。
func handleTimeCounter(c *gin.Context) {
	ok(c, gin.H{
		"loginFailedTimes": 0, "sessionOnlineCount": 0, "sessionTotalCount": 0,
		"userOnlineCount": 0, "userTotalCount": 1,
		"assetActiveCount": 0, "assetTotalCount": 0,
		"websiteActiveCount": 0, "websiteTotalCount": 0,
		"gatewayActiveCount": 0, "gatewayTotalCount": 0,
	})
}

// handleLogo 返回合法图片。此前 /logo 走 stub 返回 []，被 <img> 与 favicon 当作损坏资源；
// 且未登录时 401，浏览器控制台持续报错。参照实现由后端渲染品牌 logo，这里给内置 SVG。
func handleLogo(c *gin.Context) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64"><rect width="64" height="64" rx="14" fill="#1668dc"/><path d="M18 22h28M18 32h20M18 42h28" stroke="#fff" stroke-width="5" stroke-linecap="round"/></svg>`
	c.Header("Cache-Control", "public, max-age=3600")
	c.Data(http.StatusOK, "image/svg+xml; charset=utf-8", []byte(svg))
}

// 监控概览 / 全局状态是两个不同形状，形状模板来自同版本参照实例语料（运行时指标零值化）。
func handleMonitoringOverview(c *gin.Context) { ok(c, decodeTemplate(monitoringOverviewTemplate)) }

func handleGlobalStatus(c *gin.Context) { ok(c, decodeTemplate(globalStatusTemplate)) }

func handleNotificationPreferences(c *gin.Context) {
	ok(c, gin.H{
		"preferences": gin.H{"wecomEnabled": false, "emailEnabled": false,
			"accessRequestResults": true, "workOrderResults": true, "pendingApprovals": true},
		"mail": "", "mailEnabled": false, "canReceivePendingApproval": false,
		"wecomChannelEnabled": false, "wecomBound": false,
	})
}

func handlePasswordPolicy(c *gin.Context) {
	ok(c, gin.H{"minLength": 8, "minCharacterType": 2,
		"mustNotContainUsername": true, "mustNotBePalindrome": true, "mustNotWeek": true})
}

func handleAuthTypes(c *gin.Context) { ok(c, []string{"otp", "none"}) }

func handleTotp(c *gin.Context) {
	ok(c, gin.H{"secret": randomToken(16), "url": "otpauth://totp/NextTerminal:admin"})
}

func handleOAuthConsent(c *gin.Context) {
	ok(c, gin.H{"name": "OPIC 工作台", "callback": "/bastion/", "scopes": []any{}})
}

func handleEmptyArray(c *gin.Context)  { ok(c, []any{}) }
func handleEmptyObject(c *gin.Context) { ok(c, map[string]any{}) }
func handleNull(c *gin.Context)        { ok(c, nil) }

// handleSwagger 暴露本通道的完整契约，供对标自测试与 Agent 脚本发现端点。
func handleSwagger(c *gin.Context) {
	paths := map[string]any{}
	for _, s := range EndpointSpecs {
		key := "/api/bastion" + s.Path
		entry, _ := paths[key].(map[string]any)
		if entry == nil {
			entry = map[string]any{}
		}
		entry[strings.ToLower(s.Method)] = map[string]any{
			"summary": s.Source, "responses": map[string]any{"200": map[string]any{"description": "OK"}},
		}
		paths[key] = entry
	}
	ok(c, gin.H{"openapi": "3.0.3", "info": gin.H{
		"title": "opic-bastion / next-terminal v3.10.3 parity", "version": "3.10.3",
	}, "paths": paths})
}

// handleLatestVersion / handleClientIPs 对应 property-api.ts 的
// LatestVersion / ClientIPs 声明（errorMode: 'silent' 的首屏探测端点）。
func handleLatestVersion(c *gin.Context) {
	// 参照实例实测版本号带 v 前缀；content 为产品更新日志全文，属可变数据，留空登记差异。
	ok(c, gin.H{"currentVersion": "v3.10.3", "latestVersion": "v3.10.3", "upgrade": false, "content": ""})
}

func handleClientIPs(c *gin.Context) {
	ok(c, gin.H{"direct": c.ClientIP(), "x-real-ip": c.GetHeader("X-Real-IP"),
		"x-forwarded-for": c.GetHeader("X-Forwarded-For")})
}

// handleAccessPreferences: 参照实例 v3.10.3 实测 GET /portal/access-preferences
// 返回 {"assetAccessMode":"access-page","rdpProxyEnabled":false}。
// 此前该路径被通用资源层当作 portal/<id> 处理并返回 404（浏览器抓到的白屏伴随错误）。
func handleAccessPreferences(c *gin.Context) {
	ok(c, gin.H{"assetAccessMode": "access-page", "rdpProxyEnabled": false})
}

// 逐页浏览器自测（menu-page-parity.json）发现的 12 个静态端点，此前被通用资源层
// 当作 /<group>/<id> 返回 404。此处按官方实例真实响应形状接管；模板由
// scripts/bastion-gen-static-shapes.py 从 corpus-bastion/reference-v3.10.3 生成。
func init() {
	for key, body := range staticShapeBodies {
		b := body
		specialHandlers[key] = func(c *gin.Context) { ok(c, b) }
	}
	specialHandlers["GET /portal/assets/tree"] = handleAssetTree
	specialHandlers["GET /admin/assets/tree"] = handleAssetTree
}

// handleAssetTree 按官方 TreeNode[] 形状返回真实资产树，让 /access 页可以直接
// 点击资产发起 SSH 会话（而不是拿空对象触发 antd Tree 的 o.forEach 崩溃）。
func handleAssetTree(c *gin.Context) {
	protocol := c.Query("protocol")
	keyword := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	children := make([]any, 0)
	for _, a := range listEntities("admin/assets") {
		name, proto := str(a["name"]), str(a["protocol"])
		if protocol != "" && proto != protocol {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(name), keyword) {
			continue
		}
		status := str(a["status"])
		if status == "" {
			status = "active"
		}
		children = append(children, map[string]any{
			"key": str(a["id"]), "title": name, "children": nil, "isLeaf": true,
			"extra": map[string]any{
				"protocol": proto, "logo": str(a["logo"]),
				"network": str(a["ip"]) + ":" + str(a["port"]),
				"status":  status, "wolEnabled": false, "aiEnabled": false,
				"restrictedShell": false, "sftpDirectoryFollow": true,
			},
		})
	}
	ok(c, []any{map[string]any{"key": "default", "title": "Default", "children": children}})
}
