// 链路追踪中间件 —— 记录每个 HTTP 请求的耗时/状态/用户,供「系统监控-链路追踪」观测。
//
// 写入为异步非阻塞(service.RecordTrace),缓冲满时丢弃,不拖慢业务请求;
// 健康探针与静态资源不采样,避免噪声。
package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
)

// Trace 请求链路采样。
func Trace() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/health") || strings.HasPrefix(path, "/assets/") ||
			path == "/favicon.ico" || path == "/metrics" {
			return
		}
		uid, username := commonUserOf(c)
		_ = uid
		service.RecordTrace(service.Trace{
			TraceID:    service.NewTraceID(),
			Method:     c.Request.Method,
			Path:       path,
			StatusCode: c.Writer.Status(),
			DurationMs: int(time.Since(start).Milliseconds()),
			Username:   username,
			ClientIP:   c.ClientIP(),
			CreatedAt:  start.Format("2006-01-02 15:04:05"),
		})
	}
}
