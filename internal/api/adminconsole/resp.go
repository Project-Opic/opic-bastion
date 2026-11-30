// Package adminconsole —— 响应/参数辅助(新增模块共用)。
package adminconsole

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
	"gitcode.com/opic-ontology/opic-techbase/pkg/logger"
)

// ok 成功响应。
func ok(c *gin.Context, data any) { c.JSON(200, errcode.OK(data)) }

// fail 错误响应:业务错误保留原错误码;其余(数据库/驱动/内部错误)只回通用提示,
// 详细错误写服务端日志 —— 避免向客户端泄露表结构、SQLSTATE、连接参数等内部信息。
func fail(c *gin.Context, err error) {
	var be *errcode.BizErr
	if errors.As(err, &be) {
		c.JSON(200, errcode.New(be.Code, be.Msg, nil))
		return
	}
	logger.Warnf("[adminconsole] %s %s 内部错误: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(200, errcode.Error(errcode.ErrDB, "服务内部错误,请稍后重试或联系管理员"))
}

// paramID 路径参数 :id(非法时返回 0)。
func paramID(c *gin.Context) int64 {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	return id
}

// queryInt 查询参数转 int(缺省/非法用 def)。
func queryInt(c *gin.Context, key string, def int) int {
	v := c.Query(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

// queryInt64 查询参数转 int64。
func queryInt64(c *gin.Context, key string, def int64) int64 {
	v := c.Query(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
}
