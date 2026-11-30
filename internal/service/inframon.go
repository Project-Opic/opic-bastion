package service

// 基础设施运行时监控:Temporal 工作流 与 NATS 事件总线。
//
// 与 monitor.go 的服务器/数据库/Redis 监控并列,面向「平台组件」而非主机资源:
//   - Temporal:服务端健康、版本、任务队列积压与轮询者、按状态的工作流计数,
//     外加本地台账(temporalflow_run / temporalflow_task)的业务视图;
//   - NATS:连接状态与 RTT、JetStream 账户用量(内存/磁盘/流/消费者)、各流的消息数与字节数。
//
// 约束:两类探测都使用**短连接 + 3 秒超时**,任一组件不可用时只返回 error 字段,
// 不阻塞页面其余部分,也不复用业务连接(避免监控把业务连接池拖垮)。

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/taskqueue/v1"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"gitcode.com/opic-ontology/opic-techbase/internal/config"
	"gitcode.com/opic-ontology/opic-techbase/pkg/logger"
)

const infraProbeTimeout = 3 * time.Second

// TemporalMonitor Temporal 工作流运行时视图。
func TemporalMonitor() map[string]any {
	cfg := config.Config.Workflow
	enabled := strings.EqualFold(cfg.Driver, "temporal")
	out := map[string]any{
		"driver":     cfg.Driver,
		"enabled":    enabled,
		"address":    cfg.Address,
		"namespace":  cfg.Namespace,
		"task_queue": workflowTaskQueue(),
		"connected":  false,
	}

	// 业务台账(本地 DB,始终可用)
	out["runs"] = statusCounts(`SELECT status, count(*) FROM temporalflow_run GROUP BY status`)
	out["tasks"] = statusCounts(`SELECT status, count(*) FROM temporalflow_task GROUP BY status`)
	if rows, err := qList(`SELECT r.code, COALESCE(d.name, '') AS def_name, r.run_id, r.status,
			COALESCE(r.outcome, '') AS outcome,
			to_char(r.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at
		FROM temporalflow_run r LEFT JOIN flow_definition d ON d.id = r.def_id
		ORDER BY r.id DESC LIMIT 8`); err == nil {
		out["recent"] = rows
	} else {
		out["recent"] = []map[string]any{}
	}

	if !enabled {
		out["error"] = "当前未启用 Temporal 驱动(WORKFLOW_DRIVER != temporal)"
		return out
	}

	ctx, cancel := context.WithTimeout(context.Background(), infraProbeTimeout)
	defer cancel()

	c, err := client.Dial(client.Options{HostPort: cfg.Address, Namespace: cfg.Namespace})
	if err != nil {
		logger.Warnf("[monitor] 连接 Temporal 失败: %v", err)
		out["error"] = "连接 Temporal 失败"
		return out
	}
	defer c.Close()

	svc := c.WorkflowService()
	start := time.Now()
	si, err := svc.GetSystemInfo(ctx, &workflowservice.GetSystemInfoRequest{})
	if err != nil {
		logger.Warnf("[monitor] Temporal GetSystemInfo 失败: %v", err)
		out["error"] = "Temporal 服务不可达"
		return out
	}
	out["connected"] = true
	out["server_version"] = si.GetServerVersion()
	out["latency_ms"] = float64(time.Since(start).Microseconds()) / 1000.0

	// 按状态计数(可见性查询;无权限或无可见性存储时该字段缺失)
	wf := map[string]any{}
	for key, status := range map[string]string{
		"running":   "Running",
		"completed": "Completed",
		"failed":    "Failed",
		"terminated": "Terminated",
	} {
		q := fmt.Sprintf(`ExecutionStatus="%s"`, status)
		if r, err := svc.CountWorkflowExecutions(ctx, &workflowservice.CountWorkflowExecutionsRequest{
			Namespace: cfg.Namespace, Query: q,
		}); err == nil {
			wf[key] = r.GetCount()
		}
	}
	out["workflows"] = wf

	// 任务队列:轮询者数量 + 积压
	// 注意:积压量在新版 API 里走 response.Stats(TaskQueueStats.ApproximateBacklogCount),
	// 旧字段 TaskQueueStatus 已废弃且多数情况下不再返回(只读它会导致积压恒为空)。
	out["backlog"] = int64(0)
	if r, err := svc.DescribeTaskQueue(ctx, &workflowservice.DescribeTaskQueueRequest{
		Namespace:     cfg.Namespace,
		TaskQueue:     &taskqueue.TaskQueue{Name: workflowTaskQueue()},
		TaskQueueType: enums.TASK_QUEUE_TYPE_WORKFLOW,
		ReportStats:   true,
	}); err == nil {
		out["pollers"] = len(r.GetPollers())
		if st := r.GetStats(); st != nil {
			out["backlog"] = st.GetApproximateBacklogCount()
			out["backlog_age_sec"] = st.GetApproximateBacklogAge().GetSeconds()
			out["add_rate"] = st.GetTasksAddRate()
			out["dispatch_rate"] = st.GetTasksDispatchRate()
		} else if st := r.GetTaskQueueStatus(); st != nil {
			// 兜底:极老的服务端只回填旧字段
			out["backlog"] = st.GetBacklogCountHint()
		}
	}

	return out
}

// NatsMonitor NATS 事件总线运行时视图。
func NatsMonitor() map[string]any {
	cfg := config.Config.EventBus
	enabled := strings.EqualFold(cfg.Driver, "nats")
	out := map[string]any{
		"driver":    cfg.Driver,
		"enabled":   enabled,
		"url":       maskURL(cfg.URL),
		"connected": false,
	}
	if !enabled {
		out["error"] = "当前未启用 NATS 驱动(EVENTBUS_DRIVER != nats)"
		return out
	}

	opts := []nats.Option{
		nats.Name("opic-techbase-monitor"),
		nats.Timeout(infraProbeTimeout),
		nats.RetryOnFailedConnect(false),
	}
	if cfg.Username != "" {
		opts = append(opts, nats.UserInfo(cfg.Username, cfg.Password))
	}
	nc, err := nats.Connect(cfg.URL, opts...)
	if err != nil {
		logger.Warnf("[monitor] 连接 NATS 失败: %v", err)
		out["error"] = "连接 NATS 失败"
		return out
	}
	defer nc.Close()

	out["connected"] = true
	if rtt, err := nc.RTT(); err == nil {
		out["rtt_ms"] = float64(rtt.Microseconds()) / 1000.0
	}
	out["server_version"] = nc.ConnectedServerVersion()

	ctx, cancel := context.WithTimeout(context.Background(), infraProbeTimeout)
	defer cancel()

	js, err := jetstream.New(nc)
	if err != nil {
		out["error"] = "JetStream 不可用"
		return out
	}
	acc, err := js.AccountInfo(ctx)
	if err != nil {
		logger.Warnf("[monitor] JetStream AccountInfo 失败: %v", err)
		out["error"] = "JetStream 账户信息不可用"
		return out
	}
	out["memory_bytes"] = acc.Memory
	out["storage_bytes"] = acc.Store
	out["stream_count"] = acc.Streams
	out["consumer_count"] = acc.Consumers

	// 各流状态
	streams := make([]map[string]any, 0, acc.Streams)
	lister := js.StreamNames(ctx)
	for name := range lister.Name() {
		st, err := js.Stream(ctx, name)
		if err != nil {
			continue
		}
		info, err := st.Info(ctx)
		if err != nil {
			continue
		}
		item := map[string]any{
			"name":      info.Config.Name,
			"subjects":  info.Config.Subjects,
			"messages":  info.State.Msgs,
			"bytes":     info.State.Bytes,
			"consumers": info.State.Consumers,
		}
		if !info.State.FirstTime.IsZero() {
			item["first_time"] = info.State.FirstTime.Format("2006-01-02 15:04:05")
		}
		if !info.State.LastTime.IsZero() {
			item["last_time"] = info.State.LastTime.Format("2006-01-02 15:04:05")
		}
		streams = append(streams, item)
	}
	if err := lister.Err(); err != nil {
		logger.Warnf("[monitor] 列举 NATS 流失败: %v", err)
	}
	out["streams"] = streams
	return out
}

// workflowTaskQueue 与 pkg/temporalflow.StartInterpreter 的口径一致:
// WORKFLOW_TASK_QUEUE → CENTER_CODE → "techbase"。
func workflowTaskQueue() string {
	if v := strings.TrimSpace(config.Config.Workflow.TaskQueue); v != "" {
		return v
	}
	if v := strings.TrimSpace(config.Config.CenterCode); v != "" {
		return v
	}
	return "techbase"
}

// statusCounts 把 `SELECT status, count(*)` 的行转成 {status: count}。
func statusCounts(sql string) map[string]int64 {
	out := map[string]int64{}
	rows, err := qList(sql)
	if err != nil {
		return out
	}
	for _, r := range rows {
		out[Str(r["status"])] = Int(r["count"])
	}
	return out
}

// maskURL 去掉 URL 里的账号口令,避免监控页泄露凭据。
func maskURL(raw string) string {
	if raw == "" {
		return ""
	}
	at := strings.LastIndex(raw, "@")
	if at < 0 {
		return raw
	}
	scheme := ""
	if i := strings.Index(raw, "://"); i >= 0 {
		scheme = raw[:i+3]
	}
	return scheme + "***@" + raw[at+1:]
}
