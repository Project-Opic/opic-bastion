/** 智能客服 API（会话/站点/技能组/统计/工单/待补充知识/低分/敏感词） */
import { http } from './request'
import type { Page } from './adminconsole'

export interface SkillGroupRow {
  id: number
  code: string
  name: string
  strategy: string
  members: string | null
  status: number
  active_count: number
  created_at: string
}

export interface SiteRow {
  id: number
  name: string
  site_key: string
  domain: string | null
  channel: string
  welcome: string | null
  status: number
  conversation_count: number
  created_at: string
}

export interface ConversationRow {
  id: number
  public_id: string
  visitor_name: string | null
  channel: string
  status: string
  priority: string
  last_message_preview: string | null
  last_message_at: string | null
  unread_count: number
  rating_score: number | null
  rating_comment: string | null
  close_reason: string | null
  created_at: string
  closed_at: string | null
  skill_group_name: string | null
  agent_name: string | null
}

export interface MessageRow {
  id: number
  sender_type: string
  sender_name: string | null
  content: string
  created_at: string
}

export interface SensitiveWordRow {
  id: number
  word: string
  category: string | null
  level: string
  action: string
  status: number
  created_at: string
}

export interface KbMissRow {
  id: number
  question: string
  hit_count: number
  last_asked_at: string
  status: string
  answer: string | null
  created_at: string
}

export interface TicketRow {
  id: number
  ticket_no: string
  title: string
  content: string | null
  category: string | null
  priority: string
  status: string
  requester: string | null
  assignee: string | null
  source: string
  conversation_id: number | null
  created_at: string
  updated_at: string | null
}

export interface CsStats {
  days: number
  overview: {
    total: number
    closed: number
    waiting: number
    active: number
    avg_rating: number
    rated: number
  }
  by_channel: { channel: string; n: number }[]
  by_skill_group: { name: string; n: number }[]
  by_agent: { name: string; n: number; avg_rating: number }[]
  trend: { date: string; n: number }[]
  tickets: { total: number; resolved: number }
}

export const csApi = {
  skillGroups: () => http.get<SkillGroupRow[]>('/api/admin/cs/skill-groups'),
  saveSkillGroup: (id: number, body: Partial<SkillGroupRow>) =>
    id === 0 ? http.post('/api/admin/cs/skill-groups', body) : http.put(`/api/admin/cs/skill-groups/${id}`, body),
  removeSkillGroup: (id: number) => http.del(`/api/admin/cs/skill-groups/${id}`),

  sites: () => http.get<SiteRow[]>('/api/admin/cs/sites'),
  saveSite: (id: number, body: Partial<SiteRow>) =>
    id === 0 ? http.post('/api/admin/cs/sites', body) : http.put(`/api/admin/cs/sites/${id}`, body),
  removeSite: (id: number) => http.del(`/api/admin/cs/sites/${id}`),

  conversations: (page = 1, size = 20, status = '', keyword = '') =>
    http.get<Page<ConversationRow>>('/api/admin/cs/conversations', { page, size, status, keyword }),
  conversation: (id: number) =>
    http.get<{ conversation: ConversationRow; messages: MessageRow[] }>(`/api/admin/cs/conversations/${id}`),
  reply: (id: number, content: string) =>
    http.post<{ content: string; masked: boolean; hits: string[] }>(`/api/admin/cs/conversations/${id}/reply`, { content }),
  assign: (id: number) => http.post(`/api/admin/cs/conversations/${id}/assign`),
  close: (id: number, reason: string) => http.post(`/api/admin/cs/conversations/${id}/close`, { reason }),
  rate: (id: number, score: number, comment: string) =>
    http.post(`/api/admin/cs/conversations/${id}/rate`, { score, comment }),
  lowRatings: (page = 1, size = 20) => http.get<Page<ConversationRow>>('/api/admin/cs/low-ratings', { page, size }),

  sensitiveWords: (page = 1, size = 20, keyword = '') =>
    http.get<Page<SensitiveWordRow>>('/api/admin/cs/sensitive-words', { page, size, keyword }),
  saveSensitiveWord: (id: number, body: Partial<SensitiveWordRow>) =>
    id === 0 ? http.post('/api/admin/cs/sensitive-words', body) : http.put(`/api/admin/cs/sensitive-words/${id}`, body),
  removeSensitiveWord: (id: number) => http.del(`/api/admin/cs/sensitive-words/${id}`),
  checkSensitive: (content: string) =>
    http.post<{ masked: string; hits: string[]; hit_count: number }>('/api/admin/cs/sensitive-words/check', { content }),

  kbMisses: (page = 1, size = 20, status = '') => http.get<Page<KbMissRow>>('/api/admin/cs/kb-misses', { page, size, status }),
  saveKbMiss: (id: number, answer: string, status: string) => http.put(`/api/admin/cs/kb-misses/${id}`, { answer, status }),
  removeKbMiss: (id: number) => http.del(`/api/admin/cs/kb-misses/${id}`),

  tickets: (page = 1, size = 20, status = '', keyword = '') =>
    http.get<Page<TicketRow>>('/api/admin/cs/tickets', { page, size, status, keyword }),
  saveTicket: (id: number, body: Partial<TicketRow>) =>
    id === 0 ? http.post('/api/admin/cs/tickets', body) : http.put(`/api/admin/cs/tickets/${id}`, body),
  removeTicket: (id: number) => http.del(`/api/admin/cs/tickets/${id}`),

  stats: (days = 7) => http.get<CsStats>('/api/admin/cs/stats', { days }),
}
