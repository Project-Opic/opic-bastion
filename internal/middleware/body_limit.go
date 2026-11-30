// 请求体大小限制 —— 防止超大 JSON 造成内存耗尽(单请求内存放大)。
//
// 8MB 上限覆盖知识库文档、批量设置等管理写请求的合理体量;
// 超限时读取返回 *http.MaxBytesError,由各 handler 的绑定失败分支拒绝。
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// BodyLimit 限制请求体字节数(<=0 表示不限制)。
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if maxBytes > 0 && c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}
		c.Next()
	}
}
