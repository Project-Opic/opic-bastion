/** 系统监控 API（服务器/数据库/Redis/指标趋势/告警/定时任务/链路） */
import { http } from './request'
import type { Page } from './adminconsole'

export interface ServerInfo {
  hostname?: string
  os?: string
  go_version: string
  goroutines: number
  num_cpu: number
  heap_mb: number
  sys_mb: number
  alloc_mb: number
  total_alloc: number
  gc_count: number
  uptime_sec: number
  started_at: string
  load1?: number
  load5?: number
  load15?: number
  mem_total_mb?: number
  mem_avail_mb?: number
  mem_used_pct?: number
  disk_total_gb?: number
  disk_free_gb?: number
  disk_used_pct?: number
}

export interface DbTableRow {
  table_name: string
  row_est: number
  seq_scan: number
  idx_scan: number
}

export interface DbInfo {
  version?: string
  database?: string
  schema?: string
  size?: string
  cache_hit_pct?: number
  connections?: { total: number; active: number; idle: number; idle_tx: number }
  activity?: Record<string, number>
  tables?: DbTableRow[]
  slow_queries?: Record<string, unknown>[]
  slow_queries_hint?: string
}

export interface RedisInfo {
  enabled: boolean
  hint?: string
  error?: string
  dbsize?: number
  server?: Record<string, string>
  clients?: Record<string, string>
  memory?: Record<string, string>
  stats?: Record<string, string>
  persistence?: Record<string, string>
}

export interface TemporalRunRow {
  code: string
  def_name: string
  run_id: string
  status: string
  outcome: string
  created_at: string
}

export interface TemporalMonitorInfo {
  driver: string
  enabled: boolean
  address: string
  namespace: string
  task_queue: string
  connected: boolean
  error?: string
  server_version?: string
  latency_ms?: number
  workflows?: Record<string, number>
  pollers?: number
  backlog?: number
  backlog_age_sec?: number
  add_rate?: number
  dispatch_rate?: number
  runs: Record<string, number>
  tasks: Record<string, number>
  recent: TemporalRunRow[]
}

export interface NatsStreamRow {
  name: string
  subjects: string[]
  messages: number
  bytes: number
  consumers: number
  first_time?: string
  last_time?: string
}

export interface NatsMonitorInfo {
  driver: string
  enabled: boolean
  url: string
  connected: boolean
  error?: string
  rtt_ms?: number
  server_version?: string
  memory_bytes?: number
  storage_bytes?: number
  stream_count?: number
  consumer_count?: number
  streams?: NatsStreamRow[]
}

export interface MetricDef {
  metric: string
  label: string
  unit: string
}

export interface TrendPoint {
  bucket: string
  value: number
  max_value: number
}

export interface AlertRuleRow {
  id: number
  name: string
  metric: string
  operator: string
  threshold: number
  duration_sec: number
  severity: string
  channel: string
  enabled: number
  last_state: string
  last_value: number | null
  last_evaluated_at: string | null
  created_at: string
}

export interface AlertEventRow {
  id: number
  rule_id: number | null
  rule_name: string
  metric: string
  value: number
  threshold: number
  severity: string
  status: string
  message: string
  created_at: string
  resolved_at: string | null
}

export interface JobRow {
  id: number
  name: string
  cron: string
  handler: string
  params: string | null
  enabled: number
  last_run_at: string | null
  last_status: string | null
  run_count: number
  fail_count: number
}

export interface JobRunRow {
  id: number
  job_id: number
  job_name: string
  status: string
  started_at: string
  finished_at: string | null
  duration_ms: number | null
  output: string | null
  error: string | null
}

export interface TraceRow {
  trace_id: string
  method: string
  path: string
  status_code: number
  duration_ms: number
  username: string
  client_ip: string
  created_at: string
}

export interface TraceSummary {
  samples: number
  p50: number
  p95: number
  p99: number
  slow_ratio: number
  req_per_min: number
}

export const monitorApi = {
  server: () => http.get<ServerInfo>('/api/admin/monitor/server'),
  database: () => http.get<DbInfo>('/api/admin/monitor/database'),
  redis: () => http.get<RedisInfo>('/api/admin/monitor/redis'),
  temporal: () => http.get<TemporalMonitorInfo>('/api/admin/monitor/temporal'),
  nats: () => http.get<NatsMonitorInfo>('/api/admin/monitor/nats'),
  metrics: () => http.get<MetricDef[]>('/api/admin/monitor/metrics'),
  trend: (metric: string, range: string) =>
    http.get<{ metric: string; points: TrendPoint[] }>('/api/admin/monitor/trend', { metric, range }),
  overview: () =>
    http.get<{
      server: ServerInfo
      database?: DbInfo
      redis: RedisInfo
      trace: TraceSummary
      metrics: MetricDef[]
      scheduler: { running: boolean; last_tick_at: number }
    }>('/api/admin/monitor/overview'),
}

export const alertApi = {
  rules: (page = 1, size = 20, keyword = '') =>
    http.get<Page<AlertRuleRow>>('/api/admin/alerts/rules', { page, size, keyword }),
  saveRule: (id: number, body: Partial<AlertRuleRow>) =>
    id === 0 ? http.post('/api/admin/alerts/rules', body) : http.put(`/api/admin/alerts/rules/${id}`, body),
  removeRule: (id: number) => http.del(`/api/admin/alerts/rules/${id}`),
  events: (page = 1, size = 20, status = '') =>
    http.get<Page<AlertEventRow>>('/api/admin/alerts/events', { page, size, status }),
  summary: () =>
    http.get<{ rules_by_state: { state: string; n: number }[]; firing_by_severity: { severity: string; n: number }[] }>(
      '/api/admin/alerts/summary',
    ),
  evaluate: () => http.post<{ message: string }>('/api/admin/alerts/evaluate'),
}

export const jobApi = {
  list: (page = 1, size = 20) => http.get<Page<JobRow>>('/api/admin/jobs', { page, size }),
  save: (id: number, body: Partial<JobRow>) =>
    id === 0 ? http.post('/api/admin/jobs', body) : http.put(`/api/admin/jobs/${id}`, body),
  remove: (id: number) => http.del(`/api/admin/jobs/${id}`),
  run: (id: number) =>
    http.post<{ id: number; status: string; output: string; duration_ms: number }>(`/api/admin/jobs/${id}/run`),
  runs: (jobId = 0, page = 1, size = 20) => http.get<Page<JobRunRow>>('/api/admin/jobs/runs', { job_id: jobId || '', page, size }),
}

export const traceApi = {
  list: (minDuration = 0, path = '', limit = 100) =>
    http.get<{ list: TraceRow[]; total: number; buffered: number }>('/api/admin/traces', {
      min_duration: minDuration || '',
      path,
      limit,
    }),
  summary: () => http.get<TraceSummary>('/api/admin/traces/summary'),
}
