/** 租户与租户套餐 API(gopherforge 系统管理:租户/租户套餐) */
import { http } from './request'
import type { Page } from './adminconsole'

export interface TenantPackageRow {
  id: number
  code: string
  name: string
  plan: string
  user_limit: number
  storage_quota_mb: number
  price_monthly: number
  permission_codes: string | null
  status: number
  remark: string | null
  tenant_count: number
  created_at: string
}

export interface TenantRow {
  id: number
  code: string
  name: string
  plan: string
  max_users: number
  effective_user_limit: number
  package_id: number | null
  package_name: string | null
  package_user_limit: number | null
  contact: string | null
  phone: string | null
  email: string | null
  expire_at: string | null
  status: number
  remark: string | null
  user_count: number
  created_at: string
}

export interface TenantUserRow {
  id: number
  username: string
  real_name: string | null
  email: string | null
  phone: string | null
  status: number
  created_at: string
}

export interface TenantStats {
  overview: { total: number; enabled: number; without_package: number }
  by_plan: { plan: string; n: number }[]
  users: { total: number; unbound: number }
  expiring: { id: number; name: string; expire_at: string }[]
}

export const tenantApi = {
  list: (page = 1, size = 20, keyword = '') =>
    http.get<Page<TenantRow>>('/api/admin/tenants', { page, size, keyword }),
  save: (id: number, body: Partial<TenantRow>) =>
    id === 0 ? http.post('/api/admin/tenants', body) : http.put(`/api/admin/tenants/${id}`, body),
  remove: (id: number) => http.del(`/api/admin/tenants/${id}`),
  users: (id: number, page = 1, size = 50) =>
    http.get<Page<TenantUserRow>>(`/api/admin/tenants/${id}/users`, { page, size }),
  bindUsers: (id: number, usernames: string[]) =>
    http.post<{ bound: number; skipped: number; limit: number }>(`/api/admin/tenants/${id}/users`, { usernames }),
  unbindUser: (id: number, userId: number) => http.del(`/api/admin/tenants/${id}/users/${userId}`),
  stats: () => http.get<TenantStats>('/api/admin/tenant-stats'),
}

export const tenantPackageApi = {
  list: () => http.get<TenantPackageRow[]>('/api/admin/tenant-packages'),
  options: () =>
    http.get<{ id: number; code: string; name: string; plan: string; user_limit: number }[]>('/api/admin/tenant-package-options'),
  save: (id: number, body: Partial<TenantPackageRow>) =>
    id === 0 ? http.post('/api/admin/tenant-packages', body) : http.put(`/api/admin/tenant-packages/${id}`, body),
  remove: (id: number) => http.del(`/api/admin/tenant-packages/${id}`),
}
