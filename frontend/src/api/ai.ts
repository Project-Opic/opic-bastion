/** AI 与智能体 API（知识库/智能体/用量/配额） */
import { http } from './request'
import type { Page } from './adminconsole'

export interface KbDocRow {
  id: number
  title: string
  source: string | null
  excerpt: string | null
  content?: string | null
  chunk_count: number
  status: string
  created_at: string
  updated_at: string | null
}

export interface KbChunkRow {
  id: number
  seq: number
  content: string
  tokens: number
}

export interface KbHit {
  doc_id: number
  seq: number
  title: string
  content: string
  score: number
}

export interface AgentRow {
  id: number
  code: string
  name: string
  description: string | null
  model: string | null
  system_prompt: string | null
  tools: string | null
  temperature: number
  status: number
  run_count: number
  last_run_at: string | null
  created_at: string
}

export interface AgentRunResult {
  agent_id: number
  agent_name: string
  answer: string
  model: string
  used_llm: boolean
  tokens: number
  duration_ms: number
  references: KbHit[]
}

export interface AgentRunRow {
  id: number
  agent_id: number
  agent_name: string
  input: string
  output: string
  status: string
  tokens: number
  duration_ms: number
  created_by: string | null
  created_at: string
}

export interface UsageReport {
  days: number
  overview: { calls: number; tokens: number; prompt_tokens: number; completion_tokens: number; cost: number }
  trend: { date: string; calls: number; tokens: number }[]
  by_model: { model: string; calls: number; tokens: number }[]
  by_scene: { scene: string; calls: number; tokens: number }[]
  by_user: { username: string; calls: number; tokens: number }[]
}

export interface QuotaRow {
  id: number
  scope: string
  scope_value: string
  period: string
  limit_tokens: number
  used_tokens: number
  enabled: number
  used_pct: number
  created_at: string
  updated_at: string | null
}

export const kbApi = {
  list: (page = 1, size = 20, keyword = '') => http.get<Page<KbDocRow>>('/api/admin/ai/kb', { page, size, keyword }),
  get: (id: number) => http.get<{ doc: KbDocRow; chunks: KbChunkRow[] }>(`/api/admin/ai/kb/${id}`),
  save: (id: number, body: { title: string; source: string; content: string }) =>
    id === 0 ? http.post('/api/admin/ai/kb', body) : http.put(`/api/admin/ai/kb/${id}`, body),
  remove: (id: number) => http.del(`/api/admin/ai/kb/${id}`),
  search: (q: string, limit = 5) => http.get<KbHit[]>('/api/admin/ai/kb/search', { q, limit }),
}

export const agentApi = {
  list: () => http.get<AgentRow[]>('/api/admin/ai/agents'),
  save: (id: number, body: Partial<AgentRow>) =>
    id === 0 ? http.post('/api/admin/ai/agents', body) : http.put(`/api/admin/ai/agents/${id}`, body),
  remove: (id: number) => http.del(`/api/admin/ai/agents/${id}`),
  run: (id: number, input: string) => http.post<AgentRunResult>(`/api/admin/ai/agents/${id}/run`, { input }),
  runs: (agentId = 0, page = 1, size = 20) =>
    http.get<Page<AgentRunRow>>('/api/admin/ai/agents/runs', { agent_id: agentId || '', page, size }),
}

export const usageApi = {
  report: (days = 30) => http.get<UsageReport>('/api/admin/ai/usage', { days }),
}

export const quotaApi = {
  list: () => http.get<QuotaRow[]>('/api/admin/ai/quotas'),
  save: (id: number, body: Partial<QuotaRow>) =>
    id === 0 ? http.post('/api/admin/ai/quotas', body) : http.put(`/api/admin/ai/quotas/${id}`, body),
  remove: (id: number) => http.del(`/api/admin/ai/quotas/${id}`),
  reset: (id: number) => http.post(`/api/admin/ai/quotas/${id}/reset`),
}
