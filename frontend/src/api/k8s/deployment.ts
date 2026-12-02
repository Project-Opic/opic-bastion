import { http, type PageResult } from '../request'
import type { K8sMachine } from './machine'

export interface DeploymentNode {
  id: number
  machine_id: number
  name: string
  ip_address: string
  ssh_port: number
  ssh_user: string
  roles: string[]
  node_name: string
  status: string
  message: string
}

export interface Deployment {
  id: number
  cluster_id: number
  name: string
  slug: string
  task_type: string
  task_type_display: string
  status: string
  status_display: string
  execution_mode: 'simulated' | 'native'
  spec: string
  request_snapshot: string
  message: string
  operator: string
  created_at: string
  updated_at: string
  started_at: string
  finished_at: string
  nodes?: DeploymentNode[]
  events?: StreamItem[]
  logs?: StreamItem[]
}

export interface StreamItem {
  id: number
  level: string
  message: string
  created_at: string
  event?: string
}

export interface DeploymentBody {
  name: string
  slug?: string
  task_type: string
  execution_mode: 'simulated' | 'native'
  machine_ids: number[]
  kubernetes_version: string
  kubeasz_version?: string
  topology_mode?: string
  runtime?: string
  cni_plugin?: string
  kube_proxy_mode?: string
  pod_cidr?: string
  service_cidr?: string
  api_server_port?: number
  [key: string]: unknown
}

export const deploymentApi = {
  list(params?: { page?: number; size?: number; q?: string; status?: string; task_type?: string }) {
    return http.get<PageResult<Deployment>>('/api/v1/k8s/deployments', { ...params })
  },
  options() {
    return http.get<{
      task_types: Array<{ value: string; label: string }>
      statuses: Record<string, string>
    }>('/api/v1/k8s/deployments/options')
  },
  get(id: number) {
    return http.get<Deployment>(`/api/v1/k8s/deployments/${id}`)
  },
  create(data: DeploymentBody) {
    return http.post<Deployment>('/api/v1/k8s/deployments', data)
  },
  start(id: number) {
    return http.post<{ message: string }>(`/api/v1/k8s/deployments/${id}/start`, {})
  },
  cancel(id: number) {
    return http.post<{ message: string }>(`/api/v1/k8s/deployments/${id}/cancel`, {})
  },
  retry(id: number) {
    return http.post<{ message: string }>(`/api/v1/k8s/deployments/${id}/retry`, {})
  },
  dryRun(id: number) {
    return http.post<Record<string, unknown>>(`/api/v1/k8s/deployments/${id}/dry-run`, {})
  },
  remove(id: number) {
    return http.del<null>(`/api/v1/k8s/deployments/${id}`)
  },
  batchRemove(ids: number[]) {
    return http.post<{ deleted: number; skipped: number[] }>('/api/v1/k8s/deployments/batch-delete', { ids })
  },
}

export type { K8sMachine }
