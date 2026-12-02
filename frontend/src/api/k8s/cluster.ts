import { http, type PageResult } from '../request'

/** B 层 k8s_cluster 的数据形状，字段名逐字沿用参照实现。 */
export interface K8sCluster {
  id: number
  organization: number
  name: string
  slug: string
  origin: 'imported' | 'deployed'
  origin_display: string
  cluster_name: string
  context_name: string
  user_name: string
  api_server: string
  public_api_server: string
  internal_api_server: string
  api_server_vip: string
  lb_mode: string
  auth_type: string
  auth_type_display: string
  has_kubeconfig: boolean
  credential_source_path: string
  credential_fingerprint: string
  credential_rotated_at: string
  kube_version: string
  runtime_version: string
  network_plugin: string
  node_count: number
  status: string
  status_display: string
  last_test_status: string
  last_test_message: string
  last_tested_at: string
  last_synced_at: string
  remark: string
}

export interface ClusterSummary {
  total: number
  available: number
  disabled: number
  unavailable: number
  configured: number
  deploying: number
  credential_count: number
  node_count: number
  last_checked_at: string
  last_check_message: string
}

export interface CertificateInfo {
  label: string
  common_name: string
  not_before: string
  not_after: string
  days_left: number
  status: 'ok' | 'warning' | 'danger' | 'expired'
}

export interface CertificateSummary {
  cluster_id: number
  cluster_name: string
  status: 'ok' | 'warning' | 'danger' | 'expired' | 'unknown'
  message: string
  days_left: number | null
  next: Pick<CertificateInfo, 'label' | 'common_name' | 'not_after' | 'days_left'> | null
  certificates: CertificateInfo[]
}

export interface ClusterBody {
  name?: string
  api_server?: string
  public_api_server?: string
  internal_api_server?: string
  api_server_vip?: string
  kubeconfig?: string
  auth_type?: string
  remark?: string
}

export const clusterApi = {
  list(params?: { page?: number; size?: number; q?: string; status?: string }) {
    return http.get<PageResult<K8sCluster>>('/api/v1/k8s/clusters', params)
  },
  get(id: number) {
    return http.get<K8sCluster>(`/api/v1/k8s/clusters/${id}`)
  },
  create(data: ClusterBody) {
    return http.post<K8sCluster>('/api/v1/k8s/clusters', data)
  },
  update(id: number, data: ClusterBody) {
    return http.put<K8sCluster>(`/api/v1/k8s/clusters/${id}`, data)
  },
  remove(id: number) {
    return http.del<null>(`/api/v1/k8s/clusters/${id}`)
  },
  summary(params?: { q?: string }) {
    return http.get<ClusterSummary>('/api/v1/k8s/clusters/summary', params)
  },
  certificates() {
    return http.get<{ generated_at: string; items: CertificateSummary[] }>('/api/v1/k8s/clusters/certificates')
  },
  test(id: number) {
    return http.post<K8sCluster>(`/api/v1/k8s/clusters/${id}/test`, {})
  },
  sync(id: number) {
    return http.post<K8sCluster>(`/api/v1/k8s/clusters/${id}/sync`, {})
  },
  setStatus(id: number, status: 'disabled' | 'configured') {
    return http.post<K8sCluster>(`/api/v1/k8s/clusters/${id}/${status === 'disabled' ? 'disable' : 'enable'}`, {})
  },
  reveal(id: number) {
    return http.post<{ kubeconfig: string }>(`/api/v1/k8s/clusters/${id}/reveal-kubeconfig`, {})
  },
  healthChecks(id?: number) {
    return http.get<{ list: Array<Record<string, unknown>>; total: number }>(
      '/api/v1/k8s/cluster-health-checks', { cluster: id })
  },
}
