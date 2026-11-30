/** 系统管理补全 API（部门/岗位/字典/系统设置/通知模板/站内信/短信） */
import { http } from './request'
import type { Page } from './adminconsole'

export interface DeptRow {
  id: number
  parent_id: number
  name: string
  code: string
  leader: string | null
  phone: string | null
  sort_order: number
  status: number
  user_count: number
  created_at: string
}

export interface PostRow {
  id: number
  code: string
  name: string
  sort_order: number
  status: number
  remark: string | null
  created_at: string
}

export interface DictTypeRow {
  id: number
  code: string
  name: string
  status: number
  remark: string | null
  item_count: number
  created_at: string
}

export interface DictItemRow {
  id: number
  type_code: string
  label: string
  value: string
  tag_color: string | null
  sort_order: number
  status: number
}

export interface SettingRow {
  key: string
  value: string | null
  group_name: string
  label: string | null
  updated_by: string | null
  updated_at: string | null
}

export interface NotifyTemplateRow {
  id: number
  code: string
  name: string
  channel: string
  title_tpl: string | null
  content_tpl: string | null
  status: number
  created_at: string
  updated_at: string | null
}

export interface InboxRow {
  id: number
  title: string
  content: string | null
  sender: string | null
  read_at: string | null
  created_at: string
}

export interface SmsRow {
  id: number
  phone: string
  template_code: string | null
  content: string | null
  status: string
  provider_msg: string | null
  created_by: string | null
  created_at: string
}

const affected = (r: { affected?: number }) => r

export const deptApi = {
  list: () => http.get<DeptRow[]>('/api/admin/depts'),
  save: (id: number, body: Partial<DeptRow>) =>
    id === 0 ? http.post('/api/admin/depts', body) : http.put(`/api/admin/depts/${id}`, body),
  remove: (id: number) => http.del(`/api/admin/depts/${id}`).then(affected),
}

export const postApi = {
  list: (page = 1, size = 20) => http.get<Page<PostRow>>('/api/admin/posts', { page, size }),
  save: (id: number, body: Partial<PostRow>) =>
    id === 0 ? http.post('/api/admin/posts', body) : http.put(`/api/admin/posts/${id}`, body),
  remove: (id: number) => http.del(`/api/admin/posts/${id}`).then(affected),
}

export const dictApi = {
  types: () => http.get<DictTypeRow[]>('/api/admin/dicts'),
  items: (code: string) => http.get<DictItemRow[]>(`/api/admin/dicts/${encodeURIComponent(code)}/items`),
  saveType: (id: number, body: Partial<DictTypeRow>) =>
    id === 0 ? http.post('/api/admin/dicts', body) : http.put(`/api/admin/dicts/${id}`, body),
  removeType: (id: number) => http.del(`/api/admin/dicts/${id}`).then(affected),
  saveItem: (id: number, body: Partial<DictItemRow>) =>
    id === 0 ? http.post('/api/admin/dict-items', body) : http.put(`/api/admin/dict-items/${id}`, body),
  removeItem: (id: number) => http.del(`/api/admin/dict-items/${id}`).then(affected),
}

export const settingApi = {
  list: () => http.get<SettingRow[]>('/api/admin/settings'),
  save: (items: Record<string, string>) => http.put<{ affected: number }>('/api/admin/settings', { items }),
}

export const notifyTemplateApi = {
  list: (page = 1, size = 20) => http.get<Page<NotifyTemplateRow>>('/api/admin/notify-templates', { page, size }),
  save: (id: number, body: Partial<NotifyTemplateRow>) =>
    id === 0 ? http.post('/api/admin/notify-templates', body) : http.put(`/api/admin/notify-templates/${id}`, body),
  remove: (id: number) => http.del(`/api/admin/notify-templates/${id}`).then(affected),
}

export const inboxApi = {
  list: (page = 1, size = 20, unread = false) =>
    http.get<Page<InboxRow> & { unread: number }>('/api/admin/inbox', { page, size, unread: unread ? 1 : '' }),
  send: (usernames: string[], title: string, content: string) =>
    http.post<{ delivered: number }>('/api/admin/inbox', { usernames, title, content }),
  read: (id: number) => http.put(`/api/admin/inbox/${id}/read`).then(affected),
  readAll: () => http.put<{ affected: number }>('/api/admin/inbox/read-all'),
}

export const smsApi = {
  list: (page = 1, size = 20) => http.get<Page<SmsRow>>('/api/admin/sms', { page, size }),
  send: (phone: string, templateCode: string, content: string) =>
    http.post<{ affected: number }>('/api/admin/sms', { phone, template_code: templateCode, content }),
}
