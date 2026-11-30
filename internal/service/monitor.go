// Package service —— 系统监控(gopherforge 基准:服务器/数据库/Redis/指标趋势/告警)。
//
// 数据来源全部为真实采集:Go runtime、/proc(可用时)、pg_stat_*、Redis INFO;
// 采集失败按"不可用"返回,不填充伪造数值。
package service

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"gitcode.com/opic-ontology/opic-techbase/internal/config"
	"gitcode.com/opic-ontology/opic-techbase/internal/store"
	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
	"gitcode.com/opic-ontology/opic-techbase/pkg/redisx"
)

// ---------- 服务器监控 ----------

// ServerInfo 服务器监控快照。
func ServerInfo() map[string]any {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	out := map[string]any{
		"go_version":  runtime.Version(),
		"goroutines":  runtime.NumGoroutine(),
		"num_cpu":     runtime.NumCPU(),
		"heap_mb":     round2(float64(mem.HeapAlloc) / 1024 / 1024),
		"sys_mb":      round2(float64(mem.Sys) / 1024 / 1024),
		"uptime_sec":  int64(time.Since(processStart).Seconds()),
		"started_at":  processStart.Format("2006-01-02 15:04:05"),
		"gc_count":    mem.NumGC,
		"alloc_mb":    round2(float64(mem.Alloc) / 1024 / 1024),
		"total_alloc": round2(float64(mem.TotalAlloc) / 1024 / 1024),
	}
	if host, err := os.Hostname(); err == nil {
		out["hostname"] = host
	}
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		f := strings.Fields(string(b))
		if len(f) >= 3 {
			out["load1"], _ = strconv.ParseFloat(f[0], 64)
			out["load5"], _ = strconv.ParseFloat(f[1], 64)
			out["load15"], _ = strconv.ParseFloat(f[2], 64)
		}
	}
	if memTotal, memAvail, err := readMemInfo(); err == nil && memTotal > 0 {
		out["mem_total_mb"] = round2(float64(memTotal) / 1024)
		out["mem_avail_mb"] = round2(float64(memAvail) / 1024)
		out["mem_used_pct"] = round2(float64(memTotal-memAvail) / float64(memTotal) * 100)
	}
	if total, free, err := diskUsage("/"); err == nil && total > 0 {
		out["disk_total_gb"] = round2(float64(total) / 1024 / 1024 / 1024)
		out["disk_free_gb"] = round2(float64(free) / 1024 / 1024 / 1024)
		out["disk_used_pct"] = round2(float64(total-free) / float64(total) * 100)
	}
	if b, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				out["os"] = strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
			}
		}
	}
	return out
}

// readMemInfo 读取 /proc/meminfo(非 Linux 返回错误,调用方忽略)。
func readMemInfo() (totalKB, availKB uint64, err error) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, err
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		v, _ := strconv.ParseUint(f[1], 10, 64)
		switch f[0] {
		case "MemTotal:":
			totalKB = v
		case "MemAvailable:":
			availKB = v
		}
	}
	return totalKB, availKB, nil
}

// diskUsage 磁盘容量(根分区)。
func diskUsage(path string) (total, free uint64, err error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, err
	}
	return st.Blocks * uint64(st.Bsize), st.Bavail * uint64(st.Bsize), nil
}

// ---------- 数据库监控 ----------

// DBInfo PostgreSQL 监控(版本/连接/命中率/表统计/库大小)。
func DBInfo() (map[string]any, error) {
	out := map[string]any{}
	if v, err := qOne(`SELECT version() AS v`); err == nil && v != nil {
		out["version"] = Str(v["v"])
	}
	if v, err := qOne(`SELECT current_database() AS db, current_schema() AS schema,
		pg_size_pretty(pg_database_size(current_database())) AS size`); err == nil && v != nil {
		out["database"] = Str(v["db"])
		out["schema"] = Str(v["schema"])
		out["size"] = Str(v["size"])
	}
	conn, err := qOne(`SELECT count(*) AS total,
		COALESCE(SUM(CASE WHEN state = 'active' THEN 1 ELSE 0 END), 0) AS active,
		COALESCE(SUM(CASE WHEN state = 'idle' THEN 1 ELSE 0 END), 0) AS idle,
		COALESCE(SUM(CASE WHEN state = 'idle in transaction' THEN 1 ELSE 0 END), 0) AS idle_tx
		FROM pg_stat_activity WHERE datname = current_database()`)
	if err != nil {
		return nil, err
	}
	out["connections"] = conn
	hit, err := qOne(`SELECT COALESCE(SUM(blks_hit), 0) AS hit, COALESCE(SUM(blks_read), 0) AS read
		FROM pg_stat_database WHERE datname = current_database()`)
	if err != nil {
		return nil, err
	}
	h, r := float64(Int(hit["hit"])), float64(Int(hit["read"]))
	ratio := 0.0
	if h+r > 0 {
		ratio = round2(h / (h + r) * 100)
	}
	out["cache_hit_pct"] = ratio
	tables, err := qList(`SELECT relname AS table_name, n_live_tup AS row_est,
		COALESCE(seq_scan, 0) AS seq_scan, COALESCE(idx_scan, 0) AS idx_scan
		FROM pg_stat_user_tables ORDER BY n_live_tup DESC LIMIT 20`)
	if err != nil {
		return nil, err
	}
	out["tables"] = tables
	if st, err := qOne(`SELECT numbackends AS backends, xact_commit AS commits, xact_rollback AS rollbacks,
		tup_inserted AS inserts, tup_updated AS updates, tup_deleted AS deletes
		FROM pg_stat_database WHERE datname = current_database()`); err == nil && st != nil {
		out["activity"] = st
	}
	// 慢查询需 pg_stat_statements 扩展;未安装时返回空数组而非报错
	if rows, err := qList(`SELECT query, calls, round(total_exec_time::numeric, 2) AS total_ms,
		round(mean_exec_time::numeric, 2) AS mean_ms
		FROM pg_stat_statements ORDER BY mean_exec_time DESC LIMIT 10`); err == nil {
		out["slow_queries"] = rows
	} else {
		out["slow_queries"] = []map[string]any{}
		out["slow_queries_hint"] = "未安装 pg_stat_statements 扩展"
	}
	return out, nil
}

// ---------- Redis 监控 ----------

// RedisInfo Redis 监控(未启用时 enabled=false,不伪造数据)。
func RedisInfo() map[string]any {
	if !redisx.Enabled() {
		return map[string]any{"enabled": false, "hint": "Redis 未启用(redis.enabled=false 或连接失败)"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	raw, err := redisx.Client.Info(ctx).Result()
	if err != nil {
		return map[string]any{"enabled": true, "error": err.Error()}
	}
	fields := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.Index(line, ":"); i > 0 {
			fields[line[:i]] = line[i+1:]
		}
	}
	dbsize, _ := redisx.Client.DBSize(ctx).Result()
	pick := func(keys ...string) map[string]string {
		out := map[string]string{}
		for _, k := range keys {
			if v, ok := fields[k]; ok {
				out[k] = v
			}
		}
		return out
	}
	return map[string]any{
		"enabled":    true,
		"dbsize":     dbsize,
		"server":     pick("redis_version", "uptime_in_seconds", "tcp_port", "os", "process_id"),
		"clients":    pick("connected_clients", "blocked_clients", "maxclients"),
		"memory":     pick("used_memory", "used_memory_human", "maxmemory", "maxmemory_human", "mem_fragmentation_ratio"),
		"stats":      pick("total_connections_received", "total_commands_processed", "instantaneous_ops_per_sec", "keyspace_hits", "keyspace_misses", "expired_keys", "evicted_keys"),
		"persistence": pick("rdb_last_save_time", "rdb_changes_since_last_save", "aof_enabled"),
	}
}

// ---------- 指标采集与趋势 ----------

// MetricNames 支持的指标(告警规则下拉同源)。
func MetricNames() []map[string]any {
	return []map[string]any{
		{"metric": "heap_mb", "label": "堆内存(MB)", "unit": "MB"},
		{"metric": "goroutines", "label": "Goroutine 数", "unit": "个"},
		{"metric": "db_conns", "label": "数据库连接数", "unit": "个"},
		{"metric": "slow_ratio", "label": "慢请求比例", "unit": "ratio"},
		{"metric": "req_per_min", "label": "每分钟请求数", "unit": "req"},
		{"metric": "mem_used_pct", "label": "主机内存使用率", "unit": "%"},
		{"metric": "disk_used_pct", "label": "磁盘使用率", "unit": "%"},
	}
}

// CurrentMetric 当前指标值(采集口径与 collect_metrics 任务一致)。
func CurrentMetric(metric string) (float64, bool) {
	switch metric {
	case "heap_mb":
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return round2(float64(m.HeapAlloc) / 1024 / 1024), true
	case "goroutines":
		return float64(runtime.NumGoroutine()), true
	case "db_conns":
		if store.DB == nil {
			return 0, false
		}
		sqlDB, err := store.DB.DB()
		if err != nil {
			return 0, false
		}
		return float64(sqlDB.Stats().InUse), true
	case "slow_ratio":
		return TraceSlowRatio(), true
	case "req_per_min":
		return TraceReqPerMin(), true
	case "mem_used_pct":
		if total, avail, err := readMemInfo(); err == nil && total > 0 {
			return round2(float64(total-avail) / float64(total) * 100), true
		}
		return 0, false
	case "disk_used_pct":
		if total, free, err := diskUsage("/"); err == nil && total > 0 {
			return round2(float64(total-free) / float64(total) * 100), true
		}
		return 0, false
	}
	return 0, false
}

// CollectMetrics 采集一轮全部指标并落库(定时任务 handler)。
func CollectMetrics() (string, error) {
	var ok, fail int
	for _, m := range MetricNames() {
		name := Str(m["metric"])
		v, available := CurrentMetric(name)
		if !available {
			fail++
			continue
		}
		if _, err := qExec(`INSERT INTO monitor_metric (metric, value) VALUES (?, ?)`, name, v); err != nil {
			return "", err
		}
		ok++
	}
	return fmt.Sprintf("采集成功 %d 项,跳过 %d 项", ok, fail), nil
}

// MetricTrend 指标趋势(range: 1h/24h/7d;按分钟或小时降采样)。
func MetricTrend(metric, rng string) ([]map[string]any, error) {
	var since string
	var bucketExpr string
	switch rng {
	case "1h":
		since = "1 hour"
		bucketExpr = "substr(recorded_at, 1, 16)"
	case "7d":
		since = "7 days"
		bucketExpr = "substr(recorded_at, 1, 13)"
	default: // 24h
		since = "24 hours"
		bucketExpr = "substr(recorded_at, 1, 13)"
	}
	return qList(fmt.Sprintf(`SELECT %s AS bucket, round(AVG(value)::numeric, 2) AS value, MAX(value) AS max_value
		FROM monitor_metric WHERE metric = ? AND recorded_at >= to_char(now() - interval '%s', 'YYYY-MM-DD HH24:MI:SS')
		GROUP BY 1 ORDER BY 1`, bucketExpr, since), metric)
}

// ---------- 告警规则 ----------

// AlertRuleList 告警规则分页。
func AlertRuleList(page, size int, keyword string) (*Page, error) {
	page, size = adminPage(page, size)
	cond, args := "1=1", []any{}
	if k := strings.TrimSpace(keyword); k != "" {
		cond += " AND (name ILIKE ? OR metric ILIKE ?)"
		args = append(args, "%"+k+"%", "%"+k+"%")
	}
	total, err := qCount(`SELECT COUNT(*) FROM monitor_alert_rule WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, name, metric, operator, threshold, duration_sec, severity, channel,
		enabled, last_state, last_value, last_evaluated_at, created_at
		FROM monitor_alert_rule WHERE %s ORDER BY id LIMIT %d OFFSET %d`, cond, size, (page-1)*size), args...)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// AlertRuleSave 新建/更新告警规则。
func AlertRuleSave(id int64, name, metric, operator string, threshold float64, durationSec int, severity, channel string, enabled int) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, Fail(errcode.ErrParam, "规则名称必填")
	}
	switch operator {
	case "gt", "gte", "lt", "lte":
	default:
		return 0, Fail(errcode.ErrParam, "比较符仅支持 gt/gte/lt/lte")
	}
	switch severity {
	case "info", "warning", "critical":
	default:
		return 0, Fail(errcode.ErrParam, "级别仅支持 info/warning/critical")
	}
	switch channel {
	case "station", "email", "wecom", "webhook":
	default:
		channel = "station"
	}
	if _, ok := CurrentMetric(metric); !ok && metric != "" {
		if _, err := qOne(`SELECT 1 FROM monitor_alert_rule WHERE metric = ? LIMIT 1`, metric); err != nil {
			return 0, err
		}
	}
	if id == 0 {
		return qExec(`INSERT INTO monitor_alert_rule (name, metric, operator, threshold, duration_sec, severity, channel, enabled)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, name, metric, operator, threshold, durationSec, severity, channel, enabled)
	}
	return qExec(`UPDATE monitor_alert_rule SET name = ?, metric = ?, operator = ?, threshold = ?, duration_sec = ?,
		severity = ?, channel = ?, enabled = ?, updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`,
		name, metric, operator, threshold, durationSec, severity, channel, enabled, id)
}

// AlertRuleDelete 删除告警规则。
func AlertRuleDelete(id int64) (int64, error) { return qExec(`DELETE FROM monitor_alert_rule WHERE id = ?`, id) }

// AlertEventList 告警事件分页(status: firing/resolved)。
func AlertEventList(page, size int, status string) (*Page, error) {
	page, size = adminPage(page, size)
	cond, args := "1=1", []any{}
	if status == "firing" || status == "resolved" {
		cond = "status = ?"
		args = append(args, status)
	}
	total, err := qCount(`SELECT COUNT(*) FROM monitor_alert_event WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, rule_id, rule_name, metric, value, threshold, severity, status, message,
		created_at, resolved_at FROM monitor_alert_event WHERE %s ORDER BY id DESC LIMIT %d OFFSET %d`,
		cond, size, (page-1)*size), args...)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// AlertSummary 告警概览(状态计数 + 级别分布)。
func AlertSummary() (map[string]any, error) {
	state, err := qList(`SELECT COALESCE(last_state, 'ok') AS state, COUNT(*) AS n
		FROM monitor_alert_rule GROUP BY 1`)
	if err != nil {
		return nil, err
	}
	sev, err := qList(`SELECT COALESCE(severity, 'warning') AS severity, COUNT(*) AS n
		FROM monitor_alert_event WHERE status = 'firing' GROUP BY 1`)
	if err != nil {
		return nil, err
	}
	return map[string]any{"rules_by_state": state, "firing_by_severity": sev}, nil
}

// EvaluateAlerts 评估全部启用规则(定时任务 handler);状态变化时落事件。
func EvaluateAlerts() (string, error) {
	rules, err := qList(`SELECT id, name, metric, operator, threshold, severity FROM monitor_alert_rule WHERE enabled = 1`)
	if err != nil {
		return "", err
	}
	var firing, resolved int
	for _, r := range rules {
		metric := Str(r["metric"])
		v, ok := CurrentMetric(metric)
		if !ok {
			continue
		}
		threshold := float64Of(r["threshold"])
		hit := compare(v, Str(r["operator"]), threshold)
		state := "ok"
		if hit {
			state = "firing"
		}
		prev := "ok"
		if old, err := qOne(`SELECT last_state FROM monitor_alert_rule WHERE id = ?`, Int(r["id"])); err == nil && old != nil {
			prev = Str(old["last_state"])
		}
		if _, err := qExec(`UPDATE monitor_alert_rule SET last_state = ?, last_value = ?,
			last_evaluated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`, state, v, Int(r["id"])); err != nil {
			return "", err
		}
		if state == prev {
			continue
		}
		if state == "firing" {
			firing++
			msg := fmt.Sprintf("%s = %v 触发阈值(%s %v)", metric, v, Str(r["operator"]), threshold)
			if _, err := qExec(`INSERT INTO monitor_alert_event (rule_id, rule_name, metric, value, threshold, severity, status, message)
				VALUES (?, ?, ?, ?, ?, ?, 'firing', ?)`, Int(r["id"]), Str(r["name"]), metric, v, threshold, Str(r["severity"]), msg); err != nil {
				return "", err
			}
			notifyAdmins(fmt.Sprintf("【%s】%s 告警", Str(r["severity"]), Str(r["name"])), msg)
		} else {
			resolved++
			if _, err := qExec(`UPDATE monitor_alert_event SET status = 'resolved',
				resolved_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
				WHERE rule_id = ? AND status = 'firing'`, Int(r["id"])); err != nil {
				return "", err
			}
		}
	}
	return fmt.Sprintf("评估 %d 条规则,新触发 %d 条,恢复 %d 条", len(rules), firing, resolved), nil
}

// notifyAdmins 告警站内信(投递给 admin 角色用户;失败静默,不影响评估)。
func notifyAdmins(title, content string) {
	rows, err := qList(`SELECT u.username FROM sys_user u
		JOIN sys_user_role ur ON ur.user_id = u.id
		JOIN sys_role r ON r.id = ur.role_id
		WHERE r.code = 'admin' AND u.status = 1`)
	if err != nil {
		return
	}
	names := make([]string, 0, len(rows))
	for _, r := range rows {
		names = append(names, Str(r["username"]))
	}
	_, _ = InboxSend(names, title, content, "监控告警")
}

func compare(v float64, op string, threshold float64) bool {
	switch op {
	case "gt":
		return v > threshold
	case "gte":
		return v >= threshold
	case "lt":
		return v < threshold
	case "lte":
		return v <= threshold
	}
	return false
}

func float64Of(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int64:
		return float64(x)
	case int:
		return float64(x)
	case []byte:
		f, _ := strconv.ParseFloat(string(x), 64)
		return f
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	}
	return 0
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}

// configRef 保持 config 包引用(监控页展示中心标识/环境)。
func configRef() map[string]any {
	return map[string]any{
		"app":    config.Config.App.Name,
		"center": config.Config.CenterCode,
		"port":   config.Config.App.Port,
	}
}
