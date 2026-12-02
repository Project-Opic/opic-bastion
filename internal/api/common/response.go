// Package common —— API 公共助手(统一 returnInfo 响应/参数解析;契约与旧版一致)。
package common

import (
	"net"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// OKJSON 成功响应(业务成功一律 200)。
func OKJSON(c *gin.Context, data any, msg string) {
	c.JSON(200, errcode.OK(data))
}

// FailJSON 业务错误响应(业务错误一律 200 + returnCode)。
func FailJSON(c *gin.Context, err error) {
	be := service.AsBizErr(err)
	c.JSON(200, errcode.New(be.Code, be.Msg, nil))
}

// AuthFail 认证失败(401)。
func AuthFail(c *gin.Context, code errcode.ErrCode, msg string) {
	c.JSON(401, errcode.New(code, msg, nil))
}

// BindJSON 绑定 body(容错:空/坏 body 视为空 map,与旧版 bindBody 一致)。
func BindJSON(c *gin.Context) map[string]any {
	var body map[string]any
	_ = c.ShouldBindJSON(&body)
	if body == nil {
		body = map[string]any{}
	}
	return body
}

// PageOf 解析 ?page=&size=(size 越界回退 10,契约不变)。
// 兼容参照站的 page_size 写法：未传 size 时回退读取 page_size。
func PageOf(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	rawSize := c.Query("size")
	if rawSize == "" {
		rawSize = c.DefaultQuery("page_size", "10")
	}
	size, _ := strconv.Atoi(rawSize)
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 10
	}
	return page, size
}

// PathID 路径参数转 int64。
func PathID(c *gin.Context, name string) int64 {
	id, _ := strconv.ParseInt(c.Param(name), 10, 64)
	return id
}

// UserOf 当前用户(认证中间件写入 request context)。
func UserOf(c *gin.Context) service.UserInfo {
	return service.FromCtx(c.Request.Context())
}

// BearerToken 取 Bearer 令牌(无则空串)。
func BearerToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if len(h) > len("Bearer ") {
		return h[len("Bearer "):]
	}
	return ""
}

// Trim 去空白(any→string)。
func Trim(v any) string {
	return service.Str(v)
}

// ClientIP 取真实客户端 IP。
// 经反向代理(traefik/nginx)部署时,c.ClientIP() 取到的常是代理内网地址;本函数在其为私有/
// 回环地址时回退到 X-Forwarded-For(取首个)/ X-Real-IP 首值,以拿到终端用户公网 IP。
// 部署链路上仅反向代理可写这两个头,直接暴露场景 c.ClientIP() 已是真实公网 IP,原样返回。
func ClientIP(c *gin.Context) string {
	ip := c.ClientIP()
	if ip != "" && !isPrivateOrLoopback(ip) {
		return ip
	}
	if xff := strings.TrimSpace(c.GetHeader("X-Forwarded-For")); xff != "" {
		if p := strings.TrimSpace(strings.Split(xff, ",")[0]); net.ParseIP(p) != nil {
			return p
		}
	}
	if xrip := strings.TrimSpace(c.GetHeader("X-Real-IP")); xrip != "" {
		if net.ParseIP(xrip) != nil {
			return xrip
		}
	}
	return ip
}

func isPrivateOrLoopback(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	return parsed.IsPrivate() || parsed.IsLoopback() || parsed.IsUnspecified()
}

// OrEmpty nil → 空数组。
func OrEmpty(v any) any {
	if v == nil {
		return []any{}
	}
	return v
}
