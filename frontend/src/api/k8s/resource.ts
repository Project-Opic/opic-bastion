import { http, type PageResult } from '../request'

/** 与上游 K8sResourceListView 的列表项字段逐项对齐。 */
export interface K8sResourceItem {
  kind: string
  name: string
  namespace: string
  labels: Record<string, string>
  annotations: Record<string, string>
  created_at: string
  uid: string
  status: string
  status_display: string
  summary: string
  detail: Record<string, unknown>
  yaml_summary: Record<string, unknown>
}

export const RESOURCE_GROUPS = [
  { key: 'namespaces', label: '命名空间' },
  { key: 'nodes', label: '节点' },
  { key: 'images', label: '镜像' },
  { key: 'pods', label: 'Pod' },
  { key: 'workloads', label: '工作负载' },
  { key: 'network', label: '网络' },
  { key: 'configs', label: '配置' },
  { key: 'storage', label: '存储' },
  { key: 'events', label: '事件' },
] as const

export type ResourceGroupKey = typeof RESOURCE_GROUPS[number]['key']

export interface ResourceQuery {
  cluster?: number
  namespace?: string
  q?: string
  status?: string
  kind?: string
  page?: number
}

export const resourceApi = {
  list(group: ResourceGroupKey, params: ResourceQuery) {
    return http.get<PageResult<K8sResourceItem>>(`/api/v1/k8s/resources/${group}`, { ...params })
  },
  namespaceOptions(cluster?: number) {
    return http.get<{ namespaces: string[] }>('/api/v1/k8s/resources/namespace-options', { cluster })
  },
  item(group: ResourceGroupKey, params: { cluster?: number; namespace?: string; name: string; kind?: string; apiVersion?: string }) {
    return http.get<Record<string, unknown>>(`/api/v1/k8s/resources/${group}/item`, params)
  },
  patch(group: ResourceGroupKey, manifest: Record<string, unknown>, cluster?: number) {
    return http.put<Record<string, unknown>>(`/api/v1/k8s/resources/${group}/item`, { ...manifest, cluster })
  },
  create(group: ResourceGroupKey, manifest: Record<string, unknown>, cluster?: number) {
    return http.post<Record<string, unknown>>(`/api/v1/k8s/resources/${group}`, { ...manifest, cluster })
  },
  // 删除统一走 actions/delete：底座 http.del 不带请求体，而 K8s 对象需要 kind/namespace/name。
  remove(data: { cluster?: number; kind: string; namespace?: string; name: string }) {
    return resourceApi.action('delete', data as Record<string, unknown>)
  },
  action(action: string, data: Record<string, unknown>) {
    return http.post<{ message: string; [key: string]: unknown }>(`/api/v1/k8s/actions/${action}`, data)
  },
  podLogs(params: { cluster?: number; namespace: string; pod: string; container?: string; tail?: number; previous?: boolean }) {
    return http.get<{ logs: string }>('/api/v1/k8s/logs/pods', params)
  },
  podExecPreflight(cluster?: number) {
    return http.get<{ available: boolean; reason: string }>('/api/v1/k8s/pods/exec/preflight', { cluster })
  },
}
