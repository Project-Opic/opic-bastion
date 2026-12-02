import { http, type PageResult } from '../request'

export interface Distribution { name: string; value: number }

export interface K8sDashboard {
  cluster_id: number
  namespace_count: number
  pod_count: number
  workload_count: number
  network_count: number
  config_count: number
  storage_count: number
  event_count: number
  abnormal_pod_count: number
  warning_event_count: number
  pod_status: Record<string, number>
  workload_kind: Record<string, number>
}

export interface K8sStatistics {
  summary: Record<string, number>
  namespace_stats: Array<{ namespace: string; pod_count: number }>
  pod_status_distribution: Distribution[]
  workload_kind_distribution: Distribution[]
  warning_reason_distribution: Distribution[]
  image_usage: Array<{ image: string; count: number }>
  restart_risks: Array<{ namespace: string; name: string; restart_count: number }>
  generated_at: string
}

export interface HostUsageRow {
  name: string
  internal_ip: string
  status: string
  kubelet_version: string
  os_image: string
  cpu_capacity: string
  memory_capacity: string
  cpu_percent: number | null
  memory_percent: number | null
}

export interface NamespacePolicy {
  id: number
  name: string
  cluster_id: number
  namespace: string
  scope: string
  resource_types: string[]
  action_scope: string
  users: string[]
  permissions: string[]
  department_id: number | null
  role: string
  valid_from: string
  valid_until: string
  status: string
  remark: string
  created_at: string
  updated_at: string
}

export interface HelmRelease {
  name: string
  namespace: string
  revision: string
  status: string
  chart_display: string
  app_version: string
  updated_at: string
  description: string
  secret_name: string
}

export interface AuditRow {
  id: number
  cluster_id: number
  action: string
  resource: string
  detail: string
  operator: string
  status: string
  created_at: string
  namespace?: string
  secret_name?: string
}

export interface PolicyBody {
  name: string
  cluster_id: number
  namespace: string
  scope?: string
  resource_types?: string[]
  action_scope?: string
  users: string[]
  permissions: string[]
  department_id?: number | null
  role?: string
  valid_from?: string
  valid_until?: string
  status: string
  remark: string
}

export const governanceApi = {
  dashboard(cluster?: number) {
    return http.get<K8sDashboard>('/api/v1/k8s/dashboard', { cluster })
  },
  statistics(cluster?: number) {
    return http.get<K8sStatistics>('/api/v1/k8s/statistics', { cluster })
  },
  hostUsage(cluster?: number) {
    return http.get<{ metrics_available: boolean; items: HostUsageRow[]; generated_at: string }>(
      '/api/v1/k8s/host-usage', { cluster })
  },
  policies(params?: { page?: number; size?: number; cluster?: number; namespace?: string; q?: string }) {
    return http.get<PageResult<NamespacePolicy>>('/api/v1/k8s/namespace-policies', { ...params })
  },
  policyScope(cluster?: number) {
    return http.get<{ all_namespaces: boolean; namespaces: string[]; policy_count: number }>(
      '/api/v1/k8s/namespace-policies/scope', { cluster })
  },
  createPolicy(data: PolicyBody) {
    return http.post<NamespacePolicy>('/api/v1/k8s/namespace-policies', data)
  },
  updatePolicy(id: number, data: PolicyBody) {
    return http.put<NamespacePolicy>(`/api/v1/k8s/namespace-policies/${id}`, data)
  },
  deletePolicy(id: number) {
    return http.del<null>(`/api/v1/k8s/namespace-policies/${id}`)
  },
  helm(params?: { cluster?: number; namespace?: string; q?: string }) {
    return http.get<PageResult<HelmRelease>>('/api/v1/k8s/platform/helm/releases', { ...params })
  },
  helmAction(action: 'update' | 'uninstall', data: Record<string, unknown>) {
    return http.post<{ message: string; result: string }>(`/api/v1/k8s/platform/helm/releases/${action}`, data)
  },
  audits(type: 'operations' | 'secrets', params?: { cluster?: number; q?: string; status?: string; page?: number; size?: number }) {
    return http.get<PageResult<AuditRow>>(`/api/v1/k8s/audits/${type}`, { ...params })
  },
  refreshSnapshot(cluster?: number) {
    return http.post<{ generated_at: string }>('/api/v1/k8s/resource-snapshots/refresh', { cluster })
  },
}
