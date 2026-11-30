// Package adminconsole —— 系统监控端点(服务器/数据库/Redis/指标趋势/告警/定时任务/链路)。
package adminconsole

import (
	"github.com/gin-gonic/gin"

	"gitcode.com/opic-ontology/opic-techbase/internal/service"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// ServerInfo GET /api/admin/monitor/server
func ServerInfo(c *gin.Context) {
	ok(c, service.ServerInfo())
}

// DBInfo GET /api/admin/monitor/database
func DBInfo(c *gin.Context) {
	info, err := service.DBInfo()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, info)
}

// RedisInfo GET /api/admin/monitor/redis
func RedisInfo(c *gin.Context) { ok(c, service.RedisInfo()) }

// MetricTrend GET /api/admin/monitor/trend?metric=&range=
func MetricTrend(c *gin.Context) {
	metric := c.Query("metric")
	if metric == "" {
		c.JSON(200, errcode.Error(errcode.ErrParam, "metric 必填"))
		return
	}
	rows, err := service.MetricTrend(metric, c.DefaultQuery("range", "24h"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"metric": metric, "points": rows})
}

// MetricNames GET /api/admin/monitor/metrics
func MetricNames(c *gin.Context) { ok(c, service.MetricNames()) }

// MonitorOverview GET /api/admin/monitor/overview(实时看板聚合)
func MonitorOverview(c *gin.Context) {
	out := gin.H{
		"server":    service.ServerInfo(),
		"trace":     service.TraceSummary(),
		"metrics":   service.MetricNames(),
		"scheduler": service.SchedulerStatus(),
	}
	if db, err := service.DBInfo(); err == nil {
		out["database"] = db
	}
	out["redis"] = service.RedisInfo()
	ok(c, out)
}

// TemporalMonitor GET /api/admin/monitor/temporal（Temporal 工作流运行时）
func TemporalMonitor(c *gin.Context) {
	ok(c, service.TemporalMonitor())
}

// NatsMonitor GET /api/admin/monitor/nats（NATS 事件总线运行时）
func NatsMonitor(c *gin.Context) {
	ok(c, service.NatsMonitor())
}

// ---------- 告警 ----------

// AlertRuleList GET /api/admin/alerts/rules
func AlertRuleList(c *gin.Context) {
	page, err := service.AlertRuleList(queryInt(c, "page", 1), queryInt(c, "size", 20), c.Query("keyword"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

type alertRuleBody struct {
	Name        string  `json:"name"`
	Metric      string  `json:"metric"`
	Operator    string  `json:"operator"`
	Threshold   float64 `json:"threshold"`
	DurationSec int     `json:"duration_sec"`
	Severity    string  `json:"severity"`
	Channel     string  `json:"channel"`
	Enabled     int     `json:"enabled"`
}

// AlertRuleSave POST/PUT /api/admin/alerts/rules
func AlertRuleSave(c *gin.Context) {
	var b alertRuleBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.AlertRuleSave(paramID(c), b.Name, b.Metric, b.Operator, b.Threshold, b.DurationSec,
		b.Severity, b.Channel, b.Enabled)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// AlertRuleDelete DELETE /api/admin/alerts/rules/:id
func AlertRuleDelete(c *gin.Context) {
	n, err := service.AlertRuleDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// AlertEvents GET /api/admin/alerts/events
func AlertEvents(c *gin.Context) {
	page, err := service.AlertEventList(queryInt(c, "page", 1), queryInt(c, "size", 20), c.Query("status"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

// AlertSummary GET /api/admin/alerts/summary
func AlertSummary(c *gin.Context) {
	s, err := service.AlertSummary()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, s)
}

// AlertEvaluate POST /api/admin/alerts/evaluate(手工触发评估)
func AlertEvaluate(c *gin.Context) {
	msg, err := service.EvaluateAlerts()
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"message": msg})
}

// ---------- 定时任务 ----------

// JobList GET /api/admin/jobs
func JobList(c *gin.Context) {
	page, err := service.JobList(queryInt(c, "page", 1), queryInt(c, "size", 20))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

type jobBody struct {
	Name    string `json:"name"`
	Cron    string `json:"cron"`
	Handler string `json:"handler"`
	Params  string `json:"params"`
	Enabled int    `json:"enabled"`
}

// JobSave POST/PUT /api/admin/jobs
func JobSave(c *gin.Context) {
	var b jobBody
	if err := c.ShouldBindJSON(&b); err != nil {
		c.JSON(200, errcode.Error(errcode.ErrParam, "请求体格式错误"))
		return
	}
	n, err := service.JobSave(paramID(c), b.Name, b.Cron, b.Handler, b.Params, b.Enabled)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// JobDelete DELETE /api/admin/jobs/:id
func JobDelete(c *gin.Context) {
	n, err := service.JobDelete(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"affected": n})
}

// JobRun POST /api/admin/jobs/:id/run
func JobRun(c *gin.Context) {
	res, err := service.JobRunNow(paramID(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, res)
}

// JobRuns GET /api/admin/jobs/runs
func JobRuns(c *gin.Context) {
	page, err := service.JobRunList(queryInt64(c, "job_id", 0), queryInt(c, "page", 1), queryInt(c, "size", 20))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, page)
}

// ---------- 链路追踪 ----------

// Traces GET /api/admin/traces?min_duration=&path=&limit=
func Traces(c *gin.Context) {
	ok(c, service.TraceList(queryInt(c, "min_duration", 0), c.Query("path"), queryInt(c, "limit", 100)))
}

// TraceSummary GET /api/admin/traces/summary
func TraceSummary(c *gin.Context) { ok(c, service.TraceSummary()) }
