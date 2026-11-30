package service

import (
	"fmt"
	"os"
	"time"

	"gitcode.com/opic-ontology/opic-techbase/internal/store"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
	"gitcode.com/opic-ontology/opic-techbase/pkg/logger"
	"gitcode.com/opic-ontology/opic-techbase/pkg/temporalflow"
)

func nowCompact() string {
	t := time.Now()
	return t.Format("20060102150405") + fmt.Sprintf("%06d", t.Nanosecond()/1000)
}

// IsSuperAdmin 是否超管(权限码 "*")。
func IsSuperAdmin(userID int64) bool {
	codes, err := GetPermissionCodes(store.DB, userID)
	if err != nil {
		return false
	}
	for _, c := range codes {
		if c == "*" {
			return true
		}
	}
	return false
}

// ---------- 审批中心/工作台 ----------
//
// 2026-10-24 起工作台统一走 Temporal:temporalflow_task(人工待办)/ temporalflow_run(运行台账)。
// V1 的 flow_task/flow_instance 仅保留给历史数据与引擎兼容,不再作为工作台数据源。

func userRoleCodes(userID int64) []string {
	roles, err := GetUserRoles(store.DB, userID)
	if err != nil {
		return nil
	}
	codes := make([]string, 0, len(roles))
	for _, r := range roles {
		codes = append(codes, Str(r["code"]))
	}
	return codes
}

func placeholders(n int) string {
	out := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			out += ","
		}
		out += "?"
	}
	return out
}

// taskScopeWhere 构造「可见任务」过滤:超管看全部,其他人按经办人/角色。
func taskScopeWhere(userID int64) (string, []any) {
	if IsSuperAdmin(userID) {
		return "", nil
	}
	roleCodes := userRoleCodes(userID)
	args := []any{userID}
	if len(roleCodes) > 0 {
		w := " AND (t.assignee_id=? OR t.role_ref IN (" + placeholders(len(roleCodes)) + "))"
		for _, c := range roleCodes {
			args = append(args, c)
		}
		return w, args
	}
	// 无角色用户只看个人任务(避免拼出 IN () 语法错误)
	return " AND t.assignee_id=?", args
}

// taskSelect 待办/已办的公共投影:补齐工作台表格需要的字段(含客户信息兜底)。
const taskSelect = `
	SELECT t.id,
	       r.id AS instance_id,
	       t.run_id,
	       t.node_id AS activity_id,
	       'HUMAN' AS activity_type,
	       t.name AS activity_name,
	       t.role_ref, t.assignee_id, t.assignee_name,
	       t.status, t.action, t.comment,
	       to_char(t.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at,
	       to_char(t.done_at, 'YYYY-MM-DD HH24:MI:SS') AS done_at,
	       r.run_id AS business_key,
	       to_char(r.created_at, 'YYYY-MM-DD HH24:MI:SS') AS started_at,
	       COALESCE(d.name, '') AS def_name,
	       COALESCE(r.vars->>'customer_no', '') AS customer_no,
	       COALESCE(r.vars->>'customer_name', '') AS customer_name,
	       COALESCE(r.vars->>'applicant_name', '') AS applicant_name,
	       COALESCE(r.creator_name, '') AS creator_name
	FROM temporalflow_task t
	JOIN temporalflow_run r ON r.run_id = t.run_id
	LEFT JOIN flow_definition d ON d.id = t.def_id`

// WorkbenchTodo 我的待办(Temporal 人工任务;超管看全部)。
func WorkbenchTodo(userID int64, page, size int) (*Page, error) {
	scope, scopeArgs := taskScopeWhere(userID)
	where := "t.status='TODO'" + scope

	total, err := qCount(`SELECT COUNT(*) FROM temporalflow_task t WHERE `+where, scopeArgs...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(taskSelect+`
		WHERE `+where+` ORDER BY t.created_at DESC LIMIT ? OFFSET ?`,
		append(scopeArgs, size, (page-1)*size)...)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []map[string]any{}
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// WorkbenchDone 我的已办(Temporal 已完成/已取消任务)。
func WorkbenchDone(userID int64, page, size int) (*Page, error) {
	scope, scopeArgs := taskScopeWhere(userID)
	where := "t.status IN ('DONE','CANCEL')" + scope

	total, err := qCount(`SELECT COUNT(*) FROM temporalflow_task t WHERE `+where, scopeArgs...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(taskSelect+`
		WHERE `+where+` ORDER BY t.done_at DESC NULLS LAST, t.id DESC LIMIT ? OFFSET ?`,
		append(scopeArgs, size, (page-1)*size)...)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []map[string]any{}
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// WorkbenchRequested 我发起的(Temporal 运行台账;超管看全部)。
func WorkbenchRequested(userID int64, page, size int) (*Page, error) {
	where := "1=1"
	var args []any
	if !IsSuperAdmin(userID) {
		where = "r.creator_id=?"
		args = append(args, userID)
	}
	total, err := qCount(`SELECT COUNT(*) FROM temporalflow_run r WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(`
		SELECT r.id, r.code, r.run_id, r.status, COALESCE(r.outcome, '') AS outcome,
		       r.creator_id, COALESCE(r.creator_name, '') AS creator_name,
		       COALESCE(d.name, '') AS def_name,
		       to_char(r.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at,
		       to_char(r.ended_at, 'YYYY-MM-DD HH24:MI:SS') AS ended_at
		FROM temporalflow_run r
		LEFT JOIN flow_definition d ON d.id = r.def_id
		WHERE `+where+` ORDER BY r.id DESC LIMIT ? OFFSET ?`,
		append(args, size, (page-1)*size)...)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []map[string]any{}
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// ---------- 审批动作 ----------

func tfAddress() string {
	if v := os.Getenv("WORKFLOW_ADDRESS"); v != "" {
		return v
	}
	return "temporal:7233"
}

func tfNamespace() string {
	if v := os.Getenv("WORKFLOW_NAMESPACE"); v != "" {
		return v
	}
	return "opic"
}

// loadTemporalTaskAndCheck 载入待办并校验归属(超管/被指派人/角色匹配)。
func loadTemporalTaskAndCheck(taskID int64, user UserInfo) (map[string]any, error) {
	task, err := qOne(`SELECT * FROM temporalflow_task WHERE id = ?`, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, NotFound("任务")
	}
	if Str(task["status"]) != "TODO" {
		return nil, Fail(errcode.ErrFlowState, "任务已处理，不能重复操作")
	}
	if IsSuperAdmin(user.ID) {
		return task, nil
	}
	if toInt(task["assignee_id"]) == user.ID {
		return task, nil
	}
	roleRef := Str(task["role_ref"])
	for _, c := range userRoleCodes(user.ID) {
		if roleRef != "" && c == roleRef {
			return task, nil
		}
	}
	return nil, Fail(errcode.ErrTaskNotOwner, "该任务不属于当前用户")
}

// actTemporalTask 向解释器工作流发送人工结果 Signal;状态回写由工作流内 activity 完成。
func actTemporalTask(taskID int64, action, comment string, user UserInfo) (any, error) {
	task, err := loadTemporalTaskAndCheck(taskID, user)
	if err != nil {
		return nil, err
	}
	wfID := Str(task["temporal_workflow_id"])
	if wfID == "" {
		return nil, Fail(errcode.ErrFlowState, "任务缺少工作流 ID，无法提交")
	}
	if err := temporalflow.SignalTask(tfAddress(), tfNamespace(), wfID, taskID, temporalflow.HumanOutcome{
		Action:   action,
		Comment:  comment,
		Operator: user.Username,
	}); err != nil {
		logger.Warnf("[workbench] Temporal 审批信号发送失败 task=%d wf=%s: %v", taskID, wfID, err)
		return nil, Fail(errcode.ErrFlowState, "审批提交失败，工作流可能已结束，请刷新后重试")
	}
	return Str(task["run_id"]), nil
}

// ApproveTask 审批通过。
func ApproveTask(taskID int64, comment string, user UserInfo) (any, error) {
	return actTemporalTask(taskID, "APPROVE", comment, user)
}

// RejectTask 审批驳回。
func RejectTask(taskID int64, comment string, user UserInfo) (any, error) {
	return actTemporalTask(taskID, "REJECT", comment, user)
}

// ReturnTask Temporal 解释器只有 APPROVE/REJECT 两种人工结果,不支持「退回指定节点」。
// 保留接口以维持前端契约,返回明确业务错误而不是静默失败。
func ReturnTask(taskID int64, targetActivityID, comment string, user UserInfo) (any, error) {
	if _, err := loadTemporalTaskAndCheck(taskID, user); err != nil {
		return nil, err
	}
	return nil, Fail(errcode.ErrFlowState, "Temporal 流程不支持退回，请使用驳回")
}
