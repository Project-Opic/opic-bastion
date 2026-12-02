import { http, type PageResult } from '../request'

/** B 层 k8s_machine 的数据形状，字段名逐字沿用参照实现 MachineSerializer。 */
export interface K8sMachine {
  id: number
  organization: number
  name: string
  ip_address: string
  ssh_port: number
  ssh_user: string
  has_password: boolean
  password_rotated_at: string
  roles: string[]
  role_display: string
  cluster_name: string
  cluster_display_name: string
  status: 'unknown' | 'available' | 'unavailable' | 'disabled'
  status_display: string
  last_test_message: string
  last_tested_at: string
  remark: string
  created_at: string
  updated_at: string
}

export interface MachineSummary {
  total: number
  master: number
  node: number
  etcd: number
  loadbalancer: number
  unassigned: number
  available: number
  unavailable: number
  unknown: number
}

/** 水位：0 与「没采到」严格区分，null 表示这一项没采到（界面显示「—」）。 */
export interface MachineUsageItem {
  machine_id: number
  status: 'ok' | 'failed'
  error: string
  hostname: string
  cpu_percent: number | null
  memory_percent: number | null
  disk_percent: number | null
  sampled_at: string
}

export interface MachineBody {
  name?: string
  ip_address?: string
  ssh_port?: number
  ssh_user?: string
  roles?: string[]
  password?: string
  remark?: string
  status?: string
}

export const MACHINE_ROLE_OPTIONS = [
  { value: 'master', label: 'master' },
  { value: 'node', label: 'node' },
  { value: 'etcd', label: 'etcd' },
  { value: 'loadbalancer', label: '负载均衡' },
]

export const machineApi = {
  list(params?: { page?: number; size?: number; q?: string; status?: string; role?: string }) {
    return http.get<PageResult<K8sMachine>>('/api/v1/machines/servers', params)
  },
  get(id: number) {
    return http.get<K8sMachine>(`/api/v1/machines/servers/${id}`)
  },
  create(data: MachineBody) {
    return http.post<K8sMachine>('/api/v1/machines/servers', data)
  },
  update(id: number, data: MachineBody) {
    return http.put<K8sMachine>(`/api/v1/machines/servers/${id}`, data)
  },
  remove(id: number) {
    return http.del<null>(`/api/v1/machines/servers/${id}`)
  },
  summary(params?: { q?: string; status?: string; role?: string }) {
    return http.get<MachineSummary>('/api/v1/machines/servers/summary', params)
  },
  test(id: number) {
    return http.post<K8sMachine>(`/api/v1/machines/servers/${id}/test`, {})
  },
  usage(ids: number[]) {
    return http.get<{ sampled_at: string; items: MachineUsageItem[] }>('/api/v1/machines/servers/usage', {
      ids: ids.join(','),
    })
  },
  assign(clusterName: string, nodes: Array<{ id: number; roles: string[] }>) {
    return http.post<{ cluster_name: string; assigned: number; machines: K8sMachine[] }>(
      '/api/v1/machines/servers/assign',
      { cluster_name: clusterName, nodes },
    )
  },
  unassign(clusterName: string, ids: number[]) {
    return http.post<{ unassigned: number; ids: number[] }>('/api/v1/machines/servers/unassign', {
      cluster_name: clusterName,
      ids,
    })
  },
}
