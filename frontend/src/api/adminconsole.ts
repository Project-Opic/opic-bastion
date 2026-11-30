/** 管理控制台补齐 API（日志审计/在线用户/公告/错误码/系统监控） */
import { http } from './request'

export interface Page<T = Record<string, unknown>> {
  list: T[]
  total: number
  page: number
  size: number
}

export interface AuditLogRow {
  id: number
  username: string
  action: string
  detail: string
  created_at: string
  ip?: string | null
  region?: string | null
  user_agent?: string | null
}

export interface OnlineUserRow {
  session_id?: string
  username: string
  ip?: string | null
  region?: string | null
  user_agent?: string | null
  login_at?: string | null
  last_active_at?: string | null
}

export interface LoginRegionStat {
  region: string
  cnt: number
}

/** 登录地域分布：城市级落点（含经纬度） */
export interface LoginGeoPoint {
  country: string
  province: string
  city: string
  lng: number
  lat: number
  total: number
  failed: number
}

/** 登录地域分布：无法落图的来源（内网/解析失败） */
export interface LoginGeoUnlocated {
  name: string
  total: number
  failed: number
}

export interface LoginGeoStats {
  days: number
  overview: { total: number; success: number; failed: number; today_users: number }
  points: LoginGeoPoint[]
  provinces: Record<string, number>
  unlocated: LoginGeoUnlocated[]
}

export interface NoticeRow {
  id: number
  title: string
  content: string
  status: number
  created_by_name: string
  created_at: string
  updated_at: string
}

export interface NamedCode {
  code: string
  desc: string
}

export const adminConsoleApi = {
  operationLogs: (page = 1, size = 20) =>
    http.get<Page<AuditLogRow>>(`/api/admin/logs/operation`, { params: { page, size } }),
  loginLogs: (page = 1, size = 20) =>
    http.get<Page<AuditLogRow>>(`/api/admin/logs/login`, { params: { page, size } }),
  auditLogs: (page = 1, size = 20) =>
    http.get<Page<AuditLogRow>>(`/api/admin/logs/audit`, { params: { page, size } }),
  onlineUsers: () => http.get<OnlineUserRow[]>('/api/admin/online-users'),
  loginRegionStats: () => http.get<LoginRegionStat[]>('/api/admin/logs/login/region'),
  loginGeoStats: (days = 7) => http.get<LoginGeoStats>('/api/admin/logs/login/geo', { params: { days } }),
  noticeList: (page = 1, size = 20) => http.get<Page<NoticeRow>>('/api/admin/notice', { params: { page, size } }),
  noticeSave: (id: number, body: { title: string; content: string; status: number }) =>
    id === 0
      ? http.post<{ affected: number; id: number }>('/api/admin/notice', body)
      : http.put<{ affected: number; id: number }>(`/api/admin/notice/${id}`, body),
  noticeDelete: (id: number) => http.del<{ affected: number }>(`/api/admin/notice/${id}`),
  errCodes: () => http.get<NamedCode[]>('/api/admin/errcodes'),
  systemStats: () => http.get<Record<string, unknown>>('/api/admin/system-stats'),
}
