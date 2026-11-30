// Package service —— 系统管理补全(gopherforge 基准:部门/岗位/字典/系统设置/通知模板/站内信/短信)。
//
// 口径:全部走原生 SQL + 参数绑定(不拼接用户输入);写操作由调用方挂 OperationAudit。
package service

import (
	"fmt"
	"strings"

	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// ---------- 部门 ----------

// DeptList 部门平铺列表(前端按 parent_id 组树;含负责人/人数)。
func DeptList() ([]map[string]any, error) {
	return qList(`SELECT d.id, d.parent_id, d.name, d.code, d.leader, d.phone, d.sort_order, d.status,
		d.created_at, (SELECT COUNT(*) FROM sys_user u WHERE u.department_id = d.id) AS user_count
		FROM sys_dept d ORDER BY d.sort_order, d.id`)
}

// DeptSave 新建/更新部门(id=0 新建)。编码唯一。
func DeptSave(id, parentID int64, name, code, leader, phone string, sortOrder, status int) (int64, error) {
	name = strings.TrimSpace(name)
	code = strings.TrimSpace(code)
	if name == "" || code == "" {
		return 0, Fail(errcode.ErrParam, "部门名称与编码必填")
	}
	if parentID == id && id != 0 {
		return 0, Fail(errcode.ErrParam, "上级部门不能是自己")
	}
	dup, err := qOne(`SELECT id FROM sys_dept WHERE code = ? AND id <> ?`, code, id)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, Fail(errcode.ErrParam, "部门编码已存在")
	}
	if id == 0 {
		return qExec(`INSERT INTO sys_dept (parent_id, name, code, leader, phone, sort_order, status)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, parentID, name, code, leader, phone, sortOrder, status)
	}
	return qExec(`UPDATE sys_dept SET parent_id = ?, name = ?, code = ?, leader = ?, phone = ?,
		sort_order = ?, status = ?, updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`,
		parentID, name, code, leader, phone, sortOrder, status, id)
}

// DeptDelete 删除部门(有子部门或在职用户时拒绝)。
func DeptDelete(id int64) (int64, error) {
	child, err := qCount(`SELECT COUNT(*) FROM sys_dept WHERE parent_id = ?`, id)
	if err != nil {
		return 0, err
	}
	if child > 0 {
		return 0, Fail(errcode.ErrParam, "存在子部门,无法删除")
	}
	users, err := qCount(`SELECT COUNT(*) FROM sys_user WHERE department_id = ?`, id)
	if err != nil {
		return 0, err
	}
	if users > 0 {
		return 0, Fail(errcode.ErrParam, "部门下仍有用户,无法删除")
	}
	return qExec(`DELETE FROM sys_dept WHERE id = ?`, id)
}

// ---------- 岗位 ----------

// PostList 岗位分页。
func PostList(page, size int) (*Page, error) {
	page, size = adminPage(page, size)
	total, err := qCount(`SELECT COUNT(*) FROM sys_post`)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, code, name, sort_order, status, remark, created_at
		FROM sys_post ORDER BY sort_order, id LIMIT %d OFFSET %d`, size, (page-1)*size))
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// PostSave 新建/更新岗位。
func PostSave(id int64, code, name, remark string, sortOrder, status int) (int64, error) {
	code = strings.TrimSpace(code)
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return 0, Fail(errcode.ErrParam, "岗位编码与名称必填")
	}
	dup, err := qOne(`SELECT id FROM sys_post WHERE code = ? AND id <> ?`, code, id)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, Fail(errcode.ErrParam, "岗位编码已存在")
	}
	if id == 0 {
		return qExec(`INSERT INTO sys_post (code, name, sort_order, status, remark) VALUES (?, ?, ?, ?, ?)`,
			code, name, sortOrder, status, remark)
	}
	return qExec(`UPDATE sys_post SET code = ?, name = ?, sort_order = ?, status = ?, remark = ?,
		updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`, code, name, sortOrder, status, remark, id)
}

// PostDelete 删除岗位。
func PostDelete(id int64) (int64, error) { return qExec(`DELETE FROM sys_post WHERE id = ?`, id) }

// ---------- 字典 ----------

// DictTypeList 字典类型列表(含条目数)。
func DictTypeList() ([]map[string]any, error) {
	return qList(`SELECT t.id, t.code, t.name, t.status, t.remark, t.created_at,
		(SELECT COUNT(*) FROM sys_dict_item i WHERE i.type_code = t.code) AS item_count
		FROM sys_dict_type t ORDER BY t.id`)
}

// DictItemList 指定类型的字典条目。
func DictItemList(typeCode string) ([]map[string]any, error) {
	return qList(`SELECT id, type_code, label, value, tag_color, sort_order, status
		FROM sys_dict_item WHERE type_code = ? ORDER BY sort_order, id`, typeCode)
}

// DictTypeSave 新建/更新字典类型(改 code 时级联更新条目)。
func DictTypeSave(id int64, code, name, remark string, status int) (int64, error) {
	code = strings.TrimSpace(code)
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return 0, Fail(errcode.ErrParam, "字典编码与名称必填")
	}
	dup, err := qOne(`SELECT id FROM sys_dict_type WHERE code = ? AND id <> ?`, code, id)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, Fail(errcode.ErrParam, "字典编码已存在")
	}
	if id == 0 {
		return qExec(`INSERT INTO sys_dict_type (code, name, status, remark) VALUES (?, ?, ?, ?)`, code, name, status, remark)
	}
	old, err := qOne(`SELECT code FROM sys_dict_type WHERE id = ?`, id)
	if err != nil {
		return 0, err
	}
	if old == nil {
		return 0, Fail(errcode.ErrParam, "字典类型不存在")
	}
	if oldCode := Str(old["code"]); oldCode != code {
		if _, err := qExec(`UPDATE sys_dict_item SET type_code = ? WHERE type_code = ?`, code, oldCode); err != nil {
			return 0, err
		}
	}
	return qExec(`UPDATE sys_dict_type SET code = ?, name = ?, status = ?, remark = ? WHERE id = ?`,
		code, name, status, remark, id)
}

// DictTypeDelete 删除字典类型及其条目。
func DictTypeDelete(id int64) (int64, error) {
	row, err := qOne(`SELECT code FROM sys_dict_type WHERE id = ?`, id)
	if err != nil {
		return 0, err
	}
	if row == nil {
		return 0, Fail(errcode.ErrParam, "字典类型不存在")
	}
	if _, err := qExec(`DELETE FROM sys_dict_item WHERE type_code = ?`, Str(row["code"])); err != nil {
		return 0, err
	}
	return qExec(`DELETE FROM sys_dict_type WHERE id = ?`, id)
}

// DictItemSave 新建/更新字典条目。
func DictItemSave(id int64, typeCode, label, value, tagColor string, sortOrder, status int) (int64, error) {
	typeCode = strings.TrimSpace(typeCode)
	label = strings.TrimSpace(label)
	value = strings.TrimSpace(value)
	if typeCode == "" || label == "" || value == "" {
		return 0, Fail(errcode.ErrParam, "字典类型/标签/值必填")
	}
	t, err := qOne(`SELECT id FROM sys_dict_type WHERE code = ?`, typeCode)
	if err != nil {
		return 0, err
	}
	if t == nil {
		return 0, Fail(errcode.ErrParam, "字典类型不存在")
	}
	dup, err := qOne(`SELECT id FROM sys_dict_item WHERE type_code = ? AND value = ? AND id <> ?`, typeCode, value, id)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, Fail(errcode.ErrParam, "同类型下字典值重复")
	}
	if id == 0 {
		return qExec(`INSERT INTO sys_dict_item (type_code, label, value, tag_color, sort_order, status)
			VALUES (?, ?, ?, ?, ?, ?)`, typeCode, label, value, tagColor, sortOrder, status)
	}
	return qExec(`UPDATE sys_dict_item SET type_code = ?, label = ?, value = ?, tag_color = ?, sort_order = ?, status = ?
		WHERE id = ?`, typeCode, label, value, tagColor, sortOrder, status, id)
}

// DictItemDelete 删除字典条目。
func DictItemDelete(id int64) (int64, error) { return qExec(`DELETE FROM sys_dict_item WHERE id = ?`, id) }

// ---------- 系统设置 ----------

// SettingList 系统设置(按分组排序)。
func SettingList() ([]map[string]any, error) {
	return qList(`SELECT key, value, group_name, label, updated_by, updated_at
		FROM sys_setting ORDER BY group_name, key`)
}

// SettingSave 批量保存设置(仅允许已存在的 key,避免任意键写入)。
func SettingSave(items map[string]string, byUser string) (int64, error) {
	var affected int64
	for k, v := range items {
		if len(k) > 80 {
			return affected, Fail(errcode.ErrParam, "设置键过长")
		}
		n, err := qExec(`UPDATE sys_setting SET value = ?, updated_by = ?,
			updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE key = ?`, v, byUser, k)
		if err != nil {
			return affected, err
		}
		affected += n
	}
	return affected, nil
}

// SettingGet 读取单个设置值(不存在返回空串)。
func SettingGet(key string) string {
	row, err := qOne(`SELECT value FROM sys_setting WHERE key = ?`, key)
	if err != nil || row == nil {
		return ""
	}
	return Str(row["value"])
}

// ---------- 通知模板 ----------

// NotifyTemplateList 通知模板分页。
func NotifyTemplateList(page, size int) (*Page, error) {
	page, size = adminPage(page, size)
	total, err := qCount(`SELECT COUNT(*) FROM sys_notify_template`)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, code, name, channel, title_tpl, content_tpl, status, created_at, updated_at
		FROM sys_notify_template ORDER BY id LIMIT %d OFFSET %d`, size, (page-1)*size))
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// NotifyTemplateSave 新建/更新通知模板。
func NotifyTemplateSave(id int64, code, name, channel, titleTpl, contentTpl string, status int) (int64, error) {
	code = strings.TrimSpace(code)
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return 0, Fail(errcode.ErrParam, "模板编码与名称必填")
	}
	if channel == "" {
		channel = "station"
	}
	switch channel {
	case "station", "sms", "email", "wecom", "webhook":
	default:
		return 0, Fail(errcode.ErrParam, "不支持的通知渠道")
	}
	dup, err := qOne(`SELECT id FROM sys_notify_template WHERE code = ? AND id <> ?`, code, id)
	if err != nil {
		return 0, err
	}
	if dup != nil {
		return 0, Fail(errcode.ErrParam, "模板编码已存在")
	}
	if id == 0 {
		return qExec(`INSERT INTO sys_notify_template (code, name, channel, title_tpl, content_tpl, status)
			VALUES (?, ?, ?, ?, ?, ?)`, code, name, channel, titleTpl, contentTpl, status)
	}
	return qExec(`UPDATE sys_notify_template SET code = ?, name = ?, channel = ?, title_tpl = ?, content_tpl = ?, status = ?,
		updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`,
		code, name, channel, titleTpl, contentTpl, status, id)
}

// NotifyTemplateDelete 删除通知模板。
func NotifyTemplateDelete(id int64) (int64, error) {
	return qExec(`DELETE FROM sys_notify_template WHERE id = ?`, id)
}

// ---------- 站内信 ----------

// InboxList 当前用户站内信分页。
func InboxList(userID int64, page, size int, onlyUnread bool) (*Page, error) {
	page, size = adminPage(page, size)
	cond := "user_id = ?"
	if onlyUnread {
		cond += " AND read_at IS NULL"
	}
	total, err := qCount(`SELECT COUNT(*) FROM sys_inbox WHERE `+cond, userID)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, title, content, sender, read_at, created_at
		FROM sys_inbox WHERE %s ORDER BY id DESC LIMIT %d OFFSET %d`, cond, size, (page-1)*size), userID)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// InboxUnread 未读数。
func InboxUnread(userID int64) int64 {
	n, err := qCount(`SELECT COUNT(*) FROM sys_inbox WHERE user_id = ? AND read_at IS NULL`, userID)
	if err != nil {
		return 0
	}
	return n
}

// InboxSend 按用户名投递站内信(不存在的用户跳过);返回实际投递数。
func InboxSend(usernames []string, title, content, sender string) (int64, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return 0, Fail(errcode.ErrParam, "标题必填")
	}
	var delivered int64
	for _, name := range usernames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		u, err := qOne(`SELECT id FROM sys_user WHERE username = ?`, name)
		if err != nil {
			return delivered, err
		}
		if u == nil {
			continue
		}
		if _, err := qExec(`INSERT INTO sys_inbox (user_id, title, content, sender) VALUES (?, ?, ?, ?)`,
			Int(u["id"]), title, content, sender); err != nil {
			return delivered, err
		}
		delivered++
	}
	return delivered, nil
}

// InboxRead 标记已读(仅本人)。
func InboxRead(id, userID int64) (int64, error) {
	return qExec(`UPDATE sys_inbox SET read_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
		WHERE id = ? AND user_id = ? AND read_at IS NULL`, id, userID)
}

// InboxReadAll 全部已读。
func InboxReadAll(userID int64) (int64, error) {
	return qExec(`UPDATE sys_inbox SET read_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
		WHERE user_id = ? AND read_at IS NULL`, userID)
}

// ---------- 短信 ----------

// SmsLogList 短信发送记录分页。
func SmsLogList(page, size int) (*Page, error) {
	page, size = adminPage(page, size)
	total, err := qCount(`SELECT COUNT(*) FROM sys_sms_log`)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, phone, template_code, content, status, provider_msg, created_by, created_at
		FROM sys_sms_log ORDER BY id DESC LIMIT %d OFFSET %d`, size, (page-1)*size))
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// SmsSend 短信下发。底座未内置短信网关:未配置网关时如实落 failed 并说明原因,
// 不伪造成功状态(演示环境可观察完整链路)。
func SmsSend(phone, templateCode, content, byUser string) (int64, error) {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return 0, Fail(errcode.ErrParam, "手机号必填")
	}
	if len(phone) > 30 {
		return 0, Fail(errcode.ErrParam, "手机号过长")
	}
	status, msg := "failed", "未配置短信网关(底座未接入运营商通道)"
	if SettingGet("sms.gateway") != "" {
		status, msg = "queued", "已提交网关队列"
	}
	return qExec(`INSERT INTO sys_sms_log (phone, template_code, content, status, provider_msg, created_by)
		VALUES (?, ?, ?, ?, ?, ?)`, phone, templateCode, content, status, msg, byUser)
}
