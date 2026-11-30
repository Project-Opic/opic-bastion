// Package service —— 系统监控:定时任务、调度器、链路追踪。
//
// 调度器为进程内轻量实现(与底座"零依赖可降级"口径一致):每 20 秒对齐分钟边界,
// 命中 cron 表达式且本分钟未执行过则执行一次;执行记录落 monitor_job_run。
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gitcode.com/opic-ontology/opic-techbase/pkg/errcode"
)

// ---------- 定时任务 ----------

// JobList 定时任务分页。
func JobList(page, size int) (*Page, error) {
	page, size = adminPage(page, size)
	total, err := qCount(`SELECT COUNT(*) FROM monitor_job`)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT j.id, j.name, j.cron, j.handler, j.params, j.enabled, j.last_run_at,
		j.last_status, j.created_at,
		(SELECT COUNT(*) FROM monitor_job_run r WHERE r.job_id = j.id) AS run_count,
		(SELECT COUNT(*) FROM monitor_job_run r WHERE r.job_id = j.id AND r.status = 'failed') AS fail_count
		FROM monitor_job j ORDER BY j.id LIMIT %d OFFSET %d`, size, (page-1)*size))
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// JobSave 新建/更新定时任务(handler 限定内置处理器,避免任意命令执行)。
func JobSave(id int64, name, cron, handler, params string, enabled int) (int64, error) {
	name = strings.TrimSpace(name)
	cron = strings.TrimSpace(cron)
	if name == "" || cron == "" {
		return 0, Fail(errcode.ErrParam, "任务名称与 cron 必填")
	}
	if !cronValid(cron) {
		return 0, Fail(errcode.ErrParam, "cron 表达式非法(支持 5 段:* 与 */n 与数值)")
	}
	if !handlerAllowed(handler) {
		return 0, Fail(errcode.ErrParam, "不支持的处理器(仅 collect_metrics/evaluate_alerts/purge_traces)")
	}
	if id == 0 {
		return qExec(`INSERT INTO monitor_job (name, cron, handler, params, enabled) VALUES (?, ?, ?, ?, ?)`,
			name, cron, handler, params, enabled)
	}
	return qExec(`UPDATE monitor_job SET name = ?, cron = ?, handler = ?, params = ?, enabled = ?,
		updated_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS') WHERE id = ?`, name, cron, handler, params, enabled, id)
}

// JobDelete 删除定时任务及其执行记录。
func JobDelete(id int64) (int64, error) {
	if _, err := qExec(`DELETE FROM monitor_job_run WHERE job_id = ?`, id); err != nil {
		return 0, err
	}
	return qExec(`DELETE FROM monitor_job WHERE id = ?`, id)
}

// JobRunList 执行记录分页。
func JobRunList(jobID int64, page, size int) (*Page, error) {
	page, size = adminPage(page, size)
	cond, args := "1=1", []any{}
	if jobID > 0 {
		cond = "job_id = ?"
		args = append(args, jobID)
	}
	total, err := qCount(`SELECT COUNT(*) FROM monitor_job_run WHERE `+cond, args...)
	if err != nil {
		return nil, err
	}
	rows, err := qList(fmt.Sprintf(`SELECT id, job_id, job_name, status, started_at, finished_at, duration_ms, output, error
		FROM monitor_job_run WHERE %s ORDER BY id DESC LIMIT %d OFFSET %d`, cond, size, (page-1)*size), args...)
	if err != nil {
		return nil, err
	}
	return &Page{List: rows, Total: total, PageV: page, Size: size}, nil
}

// JobRunNow 立即执行一次(手工触发)。
func JobRunNow(id int64) (map[string]any, error) {
	job, err := qOne(`SELECT id, name, handler FROM monitor_job WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	if job == nil {
		return nil, Fail(errcode.ErrNotFound, "任务不存在")
	}
	return runJob(Int(job["id"]), Str(job["name"]), Str(job["handler"]))
}

// runJob 执行并落执行记录。
func runJob(id int64, name, handler string) (map[string]any, error) {
	started := time.Now()
	res, err := qExec(`INSERT INTO monitor_job_run (job_id, job_name, status) VALUES (?, ?, 'running')`, id, name)
	if err != nil {
		return nil, err
	}
	_ = res
	runID, err := lastRunID()
	if err != nil {
		return nil, err
	}
	output, runErr := dispatchHandler(handler)
	status := "succeeded"
	errMsg := ""
	if runErr != nil {
		status, errMsg = "failed", runErr.Error()
	}
	duration := time.Since(started).Milliseconds()
	if _, err := qExec(`UPDATE monitor_job_run SET status = ?, finished_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
		duration_ms = ?, output = ?, error = ? WHERE id = ?`, status, duration, truncate(output, 500), truncate(errMsg, 500), runID); err != nil {
		return nil, err
	}
	if _, err := qExec(`UPDATE monitor_job SET last_run_at = to_char(now(), 'YYYY-MM-DD HH24:MI:SS'), last_status = ? WHERE id = ?`,
		status, id); err != nil {
		return nil, err
	}
	return map[string]any{"id": runID, "status": status, "output": output, "duration_ms": duration}, nil
}

func lastRunID() (int64, error) {
	row, err := qOne(`SELECT MAX(id) AS id FROM monitor_job_run`)
	if err != nil || row == nil {
		return 0, err
	}
	return Int(row["id"]), nil
}

// dispatchHandler 处理器白名单(不执行任意命令/代码)。
func dispatchHandler(handler string) (string, error) {
	switch handler {
	case "collect_metrics":
		return CollectMetrics()
	case "evaluate_alerts":
		return EvaluateAlerts()
	case "purge_traces":
		return PurgeTraces(72)
	case "purge_metrics":
		return PurgeMetrics(metricRetentionHours())
	}
	return "", fmt.Errorf("未知处理器: %s", handler)
}

func handlerAllowed(h string) bool {
	switch h {
	case "collect_metrics", "evaluate_alerts", "purge_traces", "purge_metrics":
		return true
	}
	return false
}

// metricRetentionHours 指标保留时长(取系统设置,缺省 72 小时)。
func metricRetentionHours() int {
	v := SettingGet("monitor.metric_retention_hours")
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n <= 0 || n > 24*365 {
		return 72
	}
	return n
}

// PurgeMetrics 清理超期指标采样(防止 monitor_metric 无界增长)。
func PurgeMetrics(keepHours int) (string, error) {
	if keepHours <= 0 {
		keepHours = 72
	}
	n, err := qExec(fmt.Sprintf(`DELETE FROM monitor_metric
		WHERE recorded_at < to_char(now() - interval '%d hours', 'YYYY-MM-DD HH24:MI:SS')`, keepHours))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("清理 %d 条超期指标(保留 %d 小时)", n, keepHours), nil
}

// ---------- cron(5 段:分 时 日 月 周;支持 *、*/n、数值) ----------

func cronValid(expr string) bool {
	f := strings.Fields(expr)
	if len(f) != 5 {
		return false
	}
	for _, part := range f {
		if !fieldValid(part) {
			return false
		}
	}
	return true
}

func fieldValid(p string) bool {
	if p == "*" {
		return true
	}
	if strings.HasPrefix(p, "*/") {
		n, err := strconv.Atoi(strings.TrimPrefix(p, "*/"))
		return err == nil && n > 0 && n <= 60
	}
	n, err := strconv.Atoi(p)
	return err == nil && n >= 0 && n <= 59
}

// cronMatch 判断某时刻是否命中表达式(日/月/周仅支持 *)。
func cronMatch(expr string, t time.Time) bool {
	f := strings.Fields(expr)
	if len(f) != 5 {
		return false
	}
	return matchField(f[0], t.Minute()) && matchField(f[1], t.Hour())
}

func matchField(p string, v int) bool {
	if p == "*" {
		return true
	}
	if strings.HasPrefix(p, "*/") {
		n, err := strconv.Atoi(strings.TrimPrefix(p, "*/"))
		if err != nil || n <= 0 {
			return false
		}
		return v%n == 0
	}
	n, err := strconv.Atoi(p)
	return err == nil && n == v
}

// ---------- 调度器 ----------

var (
	schedOnce   sync.Once
	schedCancel context.CancelFunc
	schedTick   atomic.Int64
)

// StartScheduler 启动进程内调度器(幂等)。main 在装配完成后调用一次。
func StartScheduler() {
	schedOnce.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		schedCancel = cancel
		go func() {
			lastMinute := ""
			ticker := time.NewTicker(20 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case now := <-ticker.C:
					schedTick.Store(now.Unix())
					minute := now.Format("2006-01-02 15:04")
					if minute == lastMinute {
						continue
					}
					lastMinute = minute
					runDueJobs(now)
				}
			}
		}()
		log.Printf("[monitor] 调度器已启动(20s 对齐,任务粒度 1 分钟)")
	})
}

// StopScheduler 停止调度器(优雅退出)。
func StopScheduler() {
	if schedCancel != nil {
		schedCancel()
	}
}

func runDueJobs(now time.Time) {
	jobs, err := qList(`SELECT id, name, cron, handler FROM monitor_job WHERE enabled = 1`)
	if err != nil {
		log.Printf("[monitor] 读取任务失败: %v", err)
		return
	}
	for _, j := range jobs {
		expr := Str(j["cron"])
		if !cronMatch(expr, now) {
			continue
		}
		if _, err := runJob(Int(j["id"]), Str(j["name"]), Str(j["handler"])); err != nil {
			log.Printf("[monitor] 任务 %s 执行失败: %v", Str(j["name"]), err)
		}
	}
}

// SchedulerStatus 调度器状态(监控页展示)。
func SchedulerStatus() map[string]any {
	return map[string]any{
		"running":      schedCancel != nil,
		"last_tick_at": schedTick.Load(),
	}
}

// ---------- 链路追踪 ----------

// Trace 一条请求链路。
type Trace struct {
	TraceID    string `json:"trace_id"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	StatusCode int    `json:"status_code"`
	DurationMs int    `json:"duration_ms"`
	Username   string `json:"username"`
	ClientIP   string `json:"client_ip"`
	CreatedAt  string `json:"created_at"`
}

const traceBufSize = 1024

var (
	traceCh     chan Trace
	traceOnce   sync.Once
	traceRing   []Trace
	traceRingMu sync.RWMutex
	traceTotal  atomic.Int64
)

// RecordTrace 记录请求链路(非阻塞;缓冲满则丢弃,避免拖慢请求)。
func RecordTrace(t Trace) {
	traceOnce.Do(func() {
		traceCh = make(chan Trace, traceBufSize)
		go traceWriter()
	})
	traceTotal.Add(1)
	traceRingMu.Lock()
	traceRing = append(traceRing, t)
	if len(traceRing) > 500 {
		traceRing = traceRing[len(traceRing)-500:]
	}
	traceRingMu.Unlock()
	select {
	case traceCh <- t:
	default:
	}
}

func traceWriter() {
	batch := make([]Trace, 0, 32)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		for _, t := range batch {
			if _, err := qExec(`INSERT INTO monitor_trace (trace_id, method, path, status_code, duration_ms, username, client_ip, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, t.TraceID, t.Method, t.Path, t.StatusCode, t.DurationMs, t.Username, t.ClientIP, t.CreatedAt); err != nil {
				log.Printf("[trace] 落库失败: %v", err)
				break
			}
		}
		batch = batch[:0]
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case t := <-traceCh:
			batch = append(batch, t)
			if len(batch) >= 32 {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

// NewTraceID 生成链路 ID(16 字节随机十六进制)。
func NewTraceID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("t%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

// TraceList 链路查询(内存最近 500 条 + 条件过滤;含慢请求统计)。
func TraceList(minDuration int, pathKeyword string, limit int) map[string]any {
	traceRingMu.RLock()
	defer traceRingMu.RUnlock()
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	out := make([]Trace, 0, limit)
	for i := len(traceRing) - 1; i >= 0 && len(out) < limit; i-- {
		t := traceRing[i]
		if t.DurationMs < minDuration {
			continue
		}
		if pathKeyword != "" && !strings.Contains(t.Path, pathKeyword) {
			continue
		}
		out = append(out, t)
	}
	return map[string]any{"list": out, "total": traceTotal.Load(), "buffered": len(traceRing)}
}

// TraceSummary 链路概览(样本内 P50/P95/P99、慢请求比例、每分钟请求数)。
func TraceSummary() map[string]any {
	traceRingMu.RLock()
	sample := append([]Trace(nil), traceRing...)
	traceRingMu.RUnlock()
	if len(sample) == 0 {
		return map[string]any{"samples": 0, "p50": 0, "p95": 0, "p99": 0, "slow_ratio": 0, "req_per_min": 0}
	}
	durations := make([]int, 0, len(sample))
	slow := 0
	for _, t := range sample {
		durations = append(durations, t.DurationMs)
		if t.DurationMs >= 500 {
			slow++
		}
	}
	for i := 1; i < len(durations); i++ {
		for j := i; j > 0 && durations[j] < durations[j-1]; j-- {
			durations[j], durations[j-1] = durations[j-1], durations[j]
		}
	}
	pick := func(p float64) int {
		idx := int(float64(len(durations)-1) * p)
		return durations[idx]
	}
	return map[string]any{
		"samples":     len(sample),
		"p50":         pick(0.50),
		"p95":         pick(0.95),
		"p99":         pick(0.99),
		"slow_ratio":  round2(float64(slow) / float64(len(sample))),
		"req_per_min": TraceReqPerMin(),
	}
}

// TraceSlowRatio 样本内慢请求(>=500ms)比例。
func TraceSlowRatio() float64 {
	traceRingMu.RLock()
	defer traceRingMu.RUnlock()
	if len(traceRing) == 0 {
		return 0
	}
	slow := 0
	for _, t := range traceRing {
		if t.DurationMs >= 500 {
			slow++
		}
	}
	return round2(float64(slow) / float64(len(traceRing)))
}

// TraceReqPerMin 按样本时间跨度估算每分钟请求数。
func TraceReqPerMin() float64 {
	traceRingMu.RLock()
	defer traceRingMu.RUnlock()
	if len(traceRing) < 2 {
		return 0
	}
	first, err1 := time.Parse("2006-01-02 15:04:05", traceRing[0].CreatedAt)
	last, err2 := time.Parse("2006-01-02 15:04:05", traceRing[len(traceRing)-1].CreatedAt)
	if err1 != nil || err2 != nil {
		return 0
	}
	minutes := last.Sub(first).Minutes()
	if minutes < 1 {
		minutes = 1
	}
	return round2(float64(len(traceRing)) / minutes)
}

// PurgeTraces 清理超期链路(DB 保留窗口)。
func PurgeTraces(keepHours int) (string, error) {
	if keepHours <= 0 {
		keepHours = 72
	}
	n, err := qExec(fmt.Sprintf(`DELETE FROM monitor_trace
		WHERE created_at < to_char(now() - interval '%d hours', 'YYYY-MM-DD HH24:MI:SS')`, keepHours))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("清理 %d 条超期链路(保留 %d 小时)", n, keepHours), nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
