// Package adminconsole —— 系统管理补全端点(部门/岗位/字典/设置/通知模板/站内信/短信)。
package adminconsole

import (
	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// ---------- 部门 ----------

// DeptList GET /api/admin/depts
func DeptList(c *gin.Context) {
	rows, err := service.DeptList()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

type deptBody struct {
	ParentID  int64  `json:"parent_id"`
	Name      string `json:"name"`
	Code      string `json:"code"`
	Leader    string `json:"leader"`
	Phone     string `json:"phone"`
	SortOrder int    `json:"sort_order"`
	Status    int    `json:"status"`
}

// DeptSave POST/PUT /api/admin/depts
func DeptSave(c *gin.Context) {
	var b deptBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.DeptSave(paramID(c), b.ParentID, b.Name, b.Code, b.Leader, b.Phone, b.SortOrder, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// DeptDelete DELETE /api/admin/depts/:id
func DeptDelete(c *gin.Context) {
	n, err := service.DeptDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 岗位 ----------

// PostList GET /api/admin/posts
func PostList(c *gin.Context) {
	page, err := service.PostList(queryInt(c, "page", 1), queryInt(c, "size", 20))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

type postBody struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Remark    string `json:"remark"`
	SortOrder int    `json:"sort_order"`
	Status    int    `json:"status"`
}

// PostSave POST/PUT /api/admin/posts
func PostSave(c *gin.Context) {
	var b postBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.PostSave(paramID(c), b.Code, b.Name, b.Remark, b.SortOrder, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// PostDelete DELETE /api/admin/posts/:id
func PostDelete(c *gin.Context) {
	n, err := service.PostDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 字典 ----------

// DictTypeList GET /api/admin/dicts
func DictTypeList(c *gin.Context) {
	rows, err := service.DictTypeList()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

// DictItemList GET /api/admin/dicts/:code/items
func DictItemList(c *gin.Context) {
	rows, err := service.DictItemList(c.Param("code"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

type dictTypeBody struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Remark string `json:"remark"`
	Status int    `json:"status"`
}

// DictTypeSave POST/PUT /api/admin/dicts
func DictTypeSave(c *gin.Context) {
	var b dictTypeBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.DictTypeSave(paramID(c), b.Code, b.Name, b.Remark, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// DictTypeDelete DELETE /api/admin/dicts/:id
func DictTypeDelete(c *gin.Context) {
	n, err := service.DictTypeDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

type dictItemBody struct {
	TypeCode  string `json:"type_code"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	TagColor  string `json:"tag_color"`
	SortOrder int    `json:"sort_order"`
	Status    int    `json:"status"`
}

// DictItemSave POST/PUT /api/admin/dict-items
func DictItemSave(c *gin.Context) {
	var b dictItemBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.DictItemSave(paramID(c), b.TypeCode, b.Label, b.Value, b.TagColor, b.SortOrder, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// DictItemDelete DELETE /api/admin/dict-items/:id
func DictItemDelete(c *gin.Context) {
	n, err := service.DictItemDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 系统设置 ----------

// SettingList GET /api/admin/settings
func SettingList(c *gin.Context) {
	rows, err := service.SettingList()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, rows)
}

type settingBody struct {
	Items map[string]string `json:"items"`
}

// SettingSave PUT /api/admin/settings
func SettingSave(c *gin.Context) {
	var b settingBody
	if err := c.ShouldBindJSON(&b); err != nil || len(b.Items) == 0 {
		c.JSON(200, errcode.Error(errcode.ErrParam, "items 不能为空"))
		return
	}
	u := userOf(c)
	n, err := service.SettingSave(b.Items, u.Username)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 通知模板 ----------

// NotifyTemplateList GET /api/admin/notify-templates
func NotifyTemplateList(c *gin.Context) {
	page, err := service.NotifyTemplateList(queryInt(c, "page", 1), queryInt(c, "size", 20))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

type notifyTemplateBody struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Channel    string `json:"channel"`
	TitleTpl   string `json:"title_tpl"`
	ContentTpl string `json:"content_tpl"`
	Status     int    `json:"status"`
}

// NotifyTemplateSave POST/PUT /api/admin/notify-templates
func NotifyTemplateSave(c *gin.Context) {
	var b notifyTemplateBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.NotifyTemplateSave(paramID(c), b.Code, b.Name, b.Channel, b.TitleTpl, b.ContentTpl, b.Status)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// NotifyTemplateDelete DELETE /api/admin/notify-templates/:id
func NotifyTemplateDelete(c *gin.Context) {
	n, err := service.NotifyTemplateDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 站内信 ----------

// InboxList GET /api/admin/inbox(仅当前用户)
func InboxList(c *gin.Context) {
	u := userOf(c)
	page, err := service.InboxList(u.ID, queryInt(c, "page", 1), queryInt(c, "size", 20), c.Query("unread") == "1")
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"list": page.List, "total": page.Total, "page": page.PageV, "size": page.Size,
		"unread": service.InboxUnread(u.ID)})
}

type inboxBody struct {
	Usernames []string `json:"usernames"`
	Title     string   `json:"title"`
	Content   string   `json:"content"`
}

// InboxSend POST /api/admin/inbox
func InboxSend(c *gin.Context) {
	var b inboxBody
	if err := c.ShouldBindJSON(&b); err != nil || len(b.Usernames) == 0 {
		c.JSON(200, errcode.Error(errcode.ErrParam, "收件人不能为空"))
		return
	}
	u := userOf(c)
	n, err := service.InboxSend(b.Usernames, b.Title, b.Content, u.Username)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"delivered": n})
}

// InboxRead PUT /api/admin/inbox/:id/read
func InboxRead(c *gin.Context) {
	u := userOf(c)
	n, err := service.InboxRead(paramID(c), u.ID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// InboxReadAll PUT /api/admin/inbox/read-all
func InboxReadAll(c *gin.Context) {
	u := userOf(c)
	n, err := service.InboxReadAll(u.ID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// ---------- 短信 ----------

// SmsLogList GET /api/admin/sms
func SmsLogList(c *gin.Context) {
	page, err := service.SmsLogList(queryInt(c, "page", 1), queryInt(c, "size", 20))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

type smsBody struct {
	Phone        string `json:"phone"`
	TemplateCode string `json:"template_code"`
	Content      string `json:"content"`
}

// SmsSend POST /api/admin/sms
func SmsSend(c *gin.Context) {
	var b smsBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	u := userOf(c)
	n, err := service.SmsSend(b.Phone, b.TemplateCode, b.Content, u.Username)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}
