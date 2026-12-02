import { http, type PageResult } from '../request'

/** B 层 k8s_config 的数据形状，字段名逐字沿用参照实现。 */
export interface K8sOS {
  id: number
  os_type: string
  version: string
  name: string
  notes_url: string | null
  is_active: boolean
  sort_order: number
  remark: string | null
  created_at?: string | null
  updated_at?: string | null
}

export interface K8sVersion {
  id: number
  kubernetes_version: string
  kubeasz_version: string
  is_active: boolean
  sort_order: number
  remark: string | null
  supported_systems: K8sOS[]
  supported_system_ids: number[]
  created_at?: string | null
  updated_at?: string | null
}

export interface DeployOptions {
  versions: Array<Pick<K8sVersion, 'id' | 'kubernetes_version' | 'kubeasz_version' | 'supported_system_ids'>>
  systems: Array<Pick<K8sOS, 'id' | 'name' | 'os_type' | 'version' | 'notes_url'>>
}

export type VersionBody = Partial<Omit<K8sVersion, 'id' | 'supported_systems'>>
export type OSBody = Partial<Omit<K8sOS, 'id' | 'name'>>

export const baselineApi = {
  versions(params?: { page?: number; size?: number; q?: string }) {
    return http.get<PageResult<K8sVersion>>('/api/v1/version-baselines', params)
  },
  version(id: number) {
    return http.get<K8sVersion>(`/api/v1/version-baselines/${id}`)
  },
  createVersion(data: VersionBody) {
    return http.post<{ id: number }>('/api/v1/version-baselines', data)
  },
  updateVersion(id: number, data: VersionBody) {
    return http.put<null>(`/api/v1/version-baselines/${id}`, data)
  },
  deleteVersion(id: number) {
    return http.del<null>(`/api/v1/version-baselines/${id}`)
  },
  systems(params?: { page?: number; size?: number; q?: string }) {
    return http.get<PageResult<K8sOS>>('/api/v1/os-systems', params)
  },
  createOS(data: OSBody) {
    return http.post<{ id: number }>('/api/v1/os-systems', data)
  },
  updateOS(id: number, data: OSBody) {
    return http.put<null>(`/api/v1/os-systems/${id}`, data)
  },
  deleteOS(id: number) {
    return http.del<null>(`/api/v1/os-systems/${id}`)
  },
  deployOptions() {
    return http.get<DeployOptions>('/api/v1/deploy-options')
  },
}
