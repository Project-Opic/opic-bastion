package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/internal/store"
	"gitcode.com/opic-ontology/opic-techbase/pkg/logger"
	"gitcode.com/opic-ontology/opic-techbase/pkg/temporalflow"
)

// ---------- 通用助手 ----------

// clampInt 把入参夹到合法区间(工具入参一律白名单,不允许透传任意值)。
func clampInt(v, def, lo, hi int) int {
	if v == 0 {
		v = def
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// trunc 截断字符串:①控制 token 占用;②收敛 prompt 注入面(用户内容不完整回显)。
func trunc(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

// pick 只保留指定键,字符串统一截断。工具输出不直接回吐原始 DB 行。
func pick(row map[string]any, maxLen int, keys ...string) map[string]any {
	out := make(map[string]any, len(keys))
	for _, k := range keys {
		v, ok := row[k]
		if !ok || v == nil {
			continue
		}
		if s, is := v.(string); is {
			if s = trunc(s, maxLen); s != "" {
				out[k] = s
			}
			continue
		}
		out[k] = v
	}
	return out
}

// listOut 统一的分页返回形态。
type listOut struct {
	Total int64                    `json:"total"`
	Items []map[string]any         `json:"items"`
}

// pageItems 把 service.Page 收敛成受控字段集。
func pageItems(p *service.Page, maxLen int, keys ...string) []map[string]any {
	items := make([]map[string]any, 0, len(p.List))
	for _, r := range p.List {
		items = append(items, pick(r, maxLen, keys...))
	}
	return items
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

// ---------- 入参类型 ----------

type pageIn struct {
	Page int `json:"page,omitempty" jsonschema:"页码,默认 1"`
	Size int `json:"size,omitempty" jsonschema:"每页条数,默认 10,最大 50"`
}

type daysIn struct {
	Days int `json:"days,omitempty" jsonschema:"统计天数:7/14/30,默认 7"`
}

type keywordPageIn struct {
	Keyword string `json:"keyword,omitempty" jsonschema:"关键字(名称/编码/用户名),可空"`
	Page    int    `json:"page,omitempty" jsonschema:"页码,默认 1"`
	Size    int    `json:"size,omitempty" jsonschema:"每页条数,默认 10,最大 50"`
}

type statusPageIn struct {
	Status string `json:"status,omitempty" jsonschema:"状态过滤,可空"`
	Page   int    `json:"page,omitempty" jsonschema:"页码,默认 1"`
	Size   int    `json:"size,omitempty" jsonschema:"每页条数,默认 10,最大 50"`
}

type loginLogIn struct {
	Username string `json:"username,omitempty" jsonschema:"按用户名精确过滤,可空"`
	IP       string `json:"ip,omitempty" jsonschema:"按 IP 精确过滤,可空"`
	Page     int    `json:"page,omitempty" jsonschema:"页码,默认 1"`
	Size     int    `json:"size,omitempty" jsonschema:"每页条数,默认 10,最大 50"`
}

type taskActionIn struct {
	TaskID  int64  `json:"task_id" jsonschema:"待办任务 ID"`
	Comment string `json:"comment,omitempty" jsonschema:"审批意见,可空"`
}

type startRunIn struct {
	DefinitionCode string         `json:"definition_code" jsonschema:"流程编码(flow_definition.code,TEMPORAL 类型)"`
	Vars           map[string]any `json:"vars,omitempty" jsonschema:"流程变量,可空"`
}

type kbSearchIn struct {
	Query string `json:"query" jsonschema:"检索问题"`
	TopK  int    `json:"top_k,omitempty" jsonschema:"返回条数,默认 5,最大 20"`
}

// ---------- T0:只读工具 ----------

// RegisterReadTools 注册只读工具(登录即可或 system:manage)。
func RegisterReadTools(s *mcpsdk.Server) {
	addTool(s, &mcpsdk.Tool{
		Name:        "list_my_todo",
		Description: "查询当前用户的流程待办列表(Temporal 人工任务)",
	}, "", func(ctx context.Context, _ service.UserInfo, in pageIn) (listOut, error) {
		p, err := service.WorkbenchTodo(service.FromCtx(ctx).ID, clampInt(in.Page, 1, 1, 1000), clampInt(in.Size, 10, 1, 50))
		if err != nil {
			return listOut{}, err
		}
		return listOut{Total: p.Total, Items: pageItems(p, 120, "id", "def_name", "business_key", "activity_name", "applicant_name", "creator_name", "started_at")}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "list_my_done",
		Description: "查询当前用户的已办列表(已处理的审批任务)",
	}, "", func(ctx context.Context, _ service.UserInfo, in pageIn) (listOut, error) {
		p, err := service.WorkbenchDone(service.FromCtx(ctx).ID, clampInt(in.Page, 1, 1, 1000), clampInt(in.Size, 10, 1, 50))
		if err != nil {
			return listOut{}, err
		}
		return listOut{Total: p.Total, Items: pageItems(p, 120, "id", "def_name", "business_key", "activity_name", "action", "comment", "done_at")}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "list_my_requested",
		Description: "查询当前用户发起的流程运行记录",
	}, "", func(ctx context.Context, _ service.UserInfo, in pageIn) (listOut, error) {
		p, err := service.WorkbenchRequested(service.FromCtx(ctx).ID, clampInt(in.Page, 1, 1, 1000), clampInt(in.Size, 10, 1, 50))
		if err != nil {
			return listOut{}, err
		}
		return listOut{Total: p.Total, Items: pageItems(p, 120, "def_name", "run_id", "status", "outcome", "creator_name", "created_at", "ended_at")}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "get_dashboard_stats",
		Description: "查询管理控制台运营态势总览(各模块计数汇总)",
	}, "", func(_ context.Context, _ service.UserInfo, _ struct{}) (map[string]any, error) {
		return service.AdminSystemStats()
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "list_online_users",
		Description: "查询当前在线用户(近 15 分钟有活跃心跳的会话),含 IP 与登录地域",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, _ struct{}) (listOut, error) {
		rows, err := service.AdminOnlineUsers()
		if err != nil {
			return listOut{}, err
		}
		items := make([]map[string]any, 0, len(rows))
		for _, r := range rows {
			items = append(items, pick(r, 64, "username", "ip", "region", "login_at", "last_active_at"))
		}
		return listOut{Total: int64(len(items)), Items: items}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "query_login_logs",
		Description: "查询登录日志,支持按用户名/IP 过滤(含登录地域)",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, in loginLogIn) (listOut, error) {
		page, size := clampInt(in.Page, 1, 1, 1000), clampInt(in.Size, 10, 1, 50)
		rows, err := store.List(nil, `
			SELECT id, username, action, ip, region, created_at
			FROM audit_logs
			WHERE action IN ('LOGIN','LOGOUT')
			  AND (? = '' OR username = ?) AND (? = '' OR ip = ?)
			ORDER BY id DESC LIMIT ? OFFSET ?`,
			in.Username, in.Username, in.IP, in.IP, size, (page-1)*size)
		if err != nil {
			return listOut{}, err
		}
		items := make([]map[string]any, 0, len(rows))
		for _, r := range rows {
			items = append(items, pick(r, 64, "username", "action", "ip", "region", "created_at"))
		}
		return listOut{Total: int64(len(items)), Items: items}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "get_login_geo_distribution",
		Description: "查询登录地域分布:概览指标 + 城市级落点 + 省级热度 + 未定位来源",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, in daysIn) (map[string]any, error) {
		return service.AdminLoginGeoStats(clampDays(in.Days))
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "query_operation_logs",
		Description: "查询操作日志(管理端写操作审计,含 IP 与地域)",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, in pageIn) (listOut, error) {
		p, err := service.AdminLogs("operation", clampInt(in.Page, 1, 1, 1000), clampInt(in.Size, 10, 1, 50))
		if err != nil {
			return listOut{}, err
		}
		return listOut{Total: p.Total, Items: pageItems(p, 200, "username", "action", "detail", "ip", "region", "created_at")}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "list_tenants",
		Description: "查询租户列表(含套餐名与有效用户上限)",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, in keywordPageIn) (listOut, error) {
		p, err := service.TenantList(clampInt(in.Page, 1, 1, 1000), clampInt(in.Size, 10, 1, 50), in.Keyword)
		if err != nil {
			return listOut{}, err
		}
		return listOut{Total: p.Total, Items: pageItems(p, 120, "code", "name", "status", "package_name", "max_users", "user_limit", "expire_at")}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "list_users",
		Description: "查询系统用户列表(不含密码等敏感字段)",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, in keywordPageIn) (listOut, error) {
		p, err := service.ListUsers(clampInt(in.Page, 1, 1, 1000), clampInt(in.Size, 10, 1, 50), in.Keyword)
		if err != nil {
			return listOut{}, err
		}
		return listOut{Total: p.Total, Items: pageItems(p, 64, "id", "username", "real_name", "status", "dept_name")}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "get_monitor_overview",
		Description: "查询运维监控总览(服务器/数据库/Redis/指标/调度器/链路)",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, _ struct{}) (map[string]any, error) {
		out := map[string]any{
			"server":    service.ServerInfo(),
			"trace":     service.TraceSummary(),
			"metrics":   service.MetricNames(),
			"scheduler": service.SchedulerStatus(),
		}
		if db, err := service.DBInfo(); err == nil {
			out["database"] = db
		}
		out["redis"] = service.RedisInfo()
		return out, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "list_alert_events",
		Description: "查询告警事件列表",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, in statusPageIn) (listOut, error) {
		p, err := service.AlertEventList(clampInt(in.Page, 1, 1, 1000), clampInt(in.Size, 10, 1, 50), in.Status)
		if err != nil {
			return listOut{}, err
		}
		return listOut{Total: p.Total, Items: pageItems(p, 200, "rule_name", "metric", "value", "threshold", "severity", "status", "message", "created_at")}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "list_cs_tickets",
		Description: "查询智能客服工单列表",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, in statusPageIn) (listOut, error) {
		p, err := service.TicketList(clampInt(in.Page, 1, 1, 1000), clampInt(in.Size, 10, 1, 50), in.Status, "")
		if err != nil {
			return listOut{}, err
		}
		return listOut{Total: p.Total, Items: pageItems(p, 160, "title", "status", "priority", "assignee_name", "customer_name", "created_at")}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "get_ai_usage",
		Description: "查询 AI 用量报表(调用次数/token/成本,按模型/场景/用户维度)",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, in daysIn) (map[string]any, error) {
		return service.UsageReport(clampDays(in.Days))
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "list_flow_runs",
		Description: "查询 Temporal 流程运行实例(含状态、结果、工作流 ID)",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, in statusPageIn) (listOut, error) {
		rows, err := store.List(nil, `
			SELECT r.id, r.code, r.run_id, r.temporal_workflow_id, r.status, r.outcome,
			       r.error, d.name AS def_name,
			       to_char(r.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at,
			       to_char(r.ended_at, 'YYYY-MM-DD HH24:MI:SS') AS ended_at
			FROM temporalflow_run r LEFT JOIN flow_definition d ON d.id = r.def_id
			WHERE (? = '' OR r.status = ?)
			ORDER BY r.id DESC LIMIT ?`, in.Status, in.Status, clampInt(in.Size, 20, 1, 200))
		if err != nil {
			return listOut{}, err
		}
		items := make([]map[string]any, 0, len(rows))
		for _, r := range rows {
			items = append(items, pick(r, 160, "def_name", "code", "run_id", "status", "outcome", "temporal_workflow_id", "created_at", "ended_at", "error"))
		}
		return listOut{Total: int64(len(items)), Items: items}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "list_flow_tasks",
		Description: "查询 Temporal 人工待办/已办任务",
	}, "system:manage", func(_ context.Context, _ service.UserInfo, in statusPageIn) (listOut, error) {
		rows, err := store.List(nil, `
			SELECT t.id, t.run_id, t.node_id, t.name, t.role_ref, t.assignee_name,
			       t.status, t.action, t.comment, d.name AS def_name,
			       to_char(t.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at
			FROM temporalflow_task t LEFT JOIN flow_definition d ON d.id = t.def_id
			WHERE (? = '' OR t.status = ?)
			ORDER BY t.id DESC LIMIT ?`, in.Status, in.Status, clampInt(in.Size, 20, 1, 200))
		if err != nil {
			return listOut{}, err
		}
		items := make([]map[string]any, 0, len(rows))
		for _, r := range rows {
			items = append(items, pick(r, 160, "id", "def_name", "name", "role_ref", "assignee_name", "status", "action", "comment", "created_at"))
		}
		return listOut{Total: int64(len(items)), Items: items}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "search_knowledge",
		Description: "检索 AI 知识库,返回相关片段(供 Agent 作答引用)",
	}, "", func(_ context.Context, _ service.UserInfo, in kbSearchIn) (listOut, error) {
		q := strings.TrimSpace(in.Query)
		if q == "" {
			return listOut{}, fmt.Errorf("query 不能为空")
		}
		rows := service.KbSearch(q, clampInt(in.TopK, 5, 1, 20))
		items := make([]map[string]any, 0, len(rows))
		for _, r := range rows {
			items = append(items, pick(r, 400, "title", "content", "category", "score"))
		}
		return listOut{Total: int64(len(items)), Items: items}, nil
	})
}

// ---------- T1:动作工具 ----------

// RegisterActionTools 注册写操作工具(需权限码 + 强制审计)。
func RegisterActionTools(s *mcpsdk.Server) {
	addTool(s, &mcpsdk.Tool{
		Name:        "approve_flow_task",
		Description: "审批通过一个流程待办(向 Temporal 工作流发送 Signal)",
	}, "", func(ctx context.Context, u service.UserInfo, in taskActionIn) (map[string]any, error) {
		runID, err := service.ApproveTask(in.TaskID, trunc(in.Comment, 500), u)
		if err != nil {
			return nil, err
		}
		Audit(u, "approve_flow_task", fmt.Sprintf("task=%d run=%v", in.TaskID, runID))
		return map[string]any{"ok": true, "task_id": in.TaskID, "action": "APPROVE"}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "reject_flow_task",
		Description: "驳回一个流程待办(向 Temporal 工作流发送 Signal)",
	}, "", func(ctx context.Context, u service.UserInfo, in taskActionIn) (map[string]any, error) {
		runID, err := service.RejectTask(in.TaskID, trunc(in.Comment, 500), u)
		if err != nil {
			return nil, err
		}
		Audit(u, "reject_flow_task", fmt.Sprintf("task=%d run=%v", in.TaskID, runID))
		return map[string]any{"ok": true, "task_id": in.TaskID, "action": "REJECT"}, nil
	})

	addTool(s, &mcpsdk.Tool{
		Name:        "start_flow_run",
		Description: "发起一个已发布的 Temporal 流程(需流程编码)",
	}, "system:manage", func(ctx context.Context, u service.UserInfo, in startRunIn) (map[string]any, error) {
		code := strings.TrimSpace(in.DefinitionCode)
		if code == "" {
			return nil, fmt.Errorf("definition_code 不能为空")
		}
		row, err := store.One(nil, `SELECT id, code, node_graph, status FROM flow_definition
			WHERE code = ? AND flow_type = 'TEMPORAL' ORDER BY updated_at DESC LIMIT 1`, code)
		if err != nil {
			return nil, err
		}
		if row == nil {
			return nil, fmt.Errorf("流程不存在: %s", code)
		}
		if service.Int(row["status"]) != 1 {
			return nil, fmt.Errorf("流程未发布,不能启动: %s", code)
		}
		graphJSON, _ := row["node_graph"].(string)
		vars := in.Vars
		if vars == nil {
			vars = map[string]any{}
		}
		ri := temporalflow.RunInput{
			DefID:       service.Int(row["id"]),
			Code:        code,
			RunID:       fmt.Sprintf("run-%d", time.Now().UnixMilli()),
			Graph:       json.RawMessage(graphJSON),
			Vars:        vars,
			CreatorID:   u.ID,
			CreatorName: u.Username,
		}
		runID, err := temporalflow.StartInterpreter(
			envOr("WORKFLOW_ADDRESS", "temporal:7233"),
			envOr("WORKFLOW_NAMESPACE", "opic"), ri)
		if err != nil {
			// 底层错误只进服务端日志(不回显给客户端,避免泄露地址/内部细节)
			logger.Warnf("[mcp] start_flow_run 失败 code=%s: %v", code, err)
			return nil, fmt.Errorf("启动失败: 工作流服务不可用或流程配置有误")
		}
		Audit(u, "start_flow_run", fmt.Sprintf("code=%s run=%s", code, runID))
		return map[string]any{
			"ok": true, "definition_code": code,
			"run_id": runID, "workflow_id": fmt.Sprintf("temporalflow-%s-%s", code, ri.RunID),
		}, nil
	})
}

// clampDays 统计天数只接受 7/14/30。
func clampDays(d int) int {
	switch d {
	case 14, 30:
		return d
	default:
		return 7
	}
}
