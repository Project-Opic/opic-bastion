import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  Alert, Button, Card, Checkbox, Form, Input, InputNumber, Modal, Select, Space, Table, Tag, message,
} from 'antd'
import {
  DeleteOutlined, DownloadOutlined, EditOutlined, EyeOutlined, FileTextOutlined, KeyOutlined,
  PlayCircleOutlined, PlusOutlined, PoweroffOutlined, ReloadOutlined, SearchOutlined,
  StopOutlined, SlidersOutlined, CodeOutlined,
} from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import { resourceApi, type K8sResourceItem, type ResourceGroupKey } from '../../api/k8s/resource'
import K8sActionMenu, { type K8sActionItem } from '../../components/k8s/K8sActionMenu'
import K8sDetailModal from '../../components/k8s/K8sDetailModal'
import KeyValueEditor, { type KvRow } from '../../components/k8s/KeyValueEditor'
import PodLogModal, { type PodLogTarget } from '../../components/k8s/PodLogModal'
import PodExecDialog, { type PodExecTarget } from '../../components/k8s/PodExecDialog'
import '../../styles/k8s-ux.css'

/** 参照站每个资源页的标题与筛选项配置；页面外壳共用，字段口径逐页对齐。 */
export interface ResourcePageConfig {
  group: ResourceGroupKey
  title: string
  kinds?: { value: string; label: string }[]
  namespace?: boolean
  status?: boolean
  statusOptions?: string[]
  create?: boolean
  autoRefresh?: boolean
}

export const RESOURCE_PAGE_CONFIGS: Record<string, ResourcePageConfig> = {
  nodes: { group: 'nodes', title: '节点管理', status: true, statusOptions: ['Ready', 'NotReady'] },
  namespaces: { group: 'namespaces', title: '命名空间', status: true, create: true,
    statusOptions: ['Active', 'Terminating'] },
  workloads: { group: 'workloads', title: '工作负载', namespace: true, status: true, create: true,
    kinds: ['Deployment', 'StatefulSet', 'DaemonSet', 'Job', 'CronJob', 'HorizontalPodAutoscaler', 'PodDisruptionBudget']
      .map((v) => ({ value: v, label: v })),
    statusOptions: ['Ready', 'Updating', 'Running', 'Succeeded', 'Failed', 'Active', 'Suspended'] },
  pods: { group: 'pods', title: 'Pod 管理', namespace: true, status: true, create: true,
    statusOptions: ['Running', 'Pending', 'Succeeded', 'Failed', 'Unknown'] },
  images: { group: 'images', title: '镜像管理', status: false },
  network: { group: 'network', title: '服务与入口', namespace: true, status: true, create: true,
    kinds: [{ value: 'Service', label: 'Service' }, { value: 'Ingress', label: 'Ingress' }] },
  configs: { group: 'configs', title: '配置与密钥', namespace: true, status: true, create: true,
    kinds: [{ value: 'ConfigMap', label: 'ConfigMap' }, { value: 'Secret', label: 'Secret' },
      { value: 'ServiceAccount', label: 'ServiceAccount' }, { value: 'Role', label: 'Role' },
      { value: 'RoleBinding', label: 'RoleBinding' }] },
  storage: { group: 'storage', title: '存储管理', namespace: true, status: true, create: true,
    kinds: [{ value: 'PersistentVolumeClaim', label: 'PVC' }, { value: 'PersistentVolume', label: 'PV' },
      { value: 'StorageClass', label: 'StorageClass' }],
    statusOptions: ['Bound', 'Pending', 'Released', 'Available', 'Configured'] },
  events: { group: 'events', title: '事件中心', namespace: true, status: true, autoRefresh: true,
    kinds: [{ value: 'Warning', label: 'Warning' }, { value: 'Normal', label: 'Normal' }] },
}

const CREATE_KINDS: Record<string, string[]> = {
  namespaces: ['Namespace'], pods: ['Pod'],
  workloads: ['Deployment', 'StatefulSet', 'DaemonSet', 'Job', 'CronJob'],
  network: ['Service', 'Ingress'],
  configs: ['ConfigMap', 'Secret', 'ServiceAccount', 'Role', 'RoleBinding'],
  storage: ['PersistentVolumeClaim', 'StorageClass'],
}
const STRUCTURED_KINDS = ['Namespace', 'ConfigMap', 'Secret', 'Service', 'Ingress', 'PersistentVolumeClaim', 'StorageClass']

const statusColor = (status: string): string => {
  const s = (status || '').toLowerCase()
  if (['ready', 'available', 'active', 'running', 'succeeded', 'cached', 'configured', 'bound', 'completed'].includes(s)) return 'green'
  if (['notready', 'failed', 'unavailable', 'error', 'crashloopbackoff', 'warning', 'terminating'].includes(s)) return 'red'
  if (['updating', 'scaling', 'pending', 'limited', 'suspended', 'released'].includes(s)) return 'orange'
  return 'default'
}

const dstr = (row: K8sResourceItem, key: string): string => {
  const value = row.detail?.[key]
  return value === undefined || value === null || value === '' ? '—' : String(value)
}
const dnum = (row: K8sResourceItem, key: string): number => Number(row.detail?.[key] ?? 0)
const listOf = (row: K8sResourceItem, key: string): string[] =>
  Array.isArray(row.detail?.[key]) ? (row.detail[key] as unknown[]).map((v) => String(v)) : []

const scalable = (row: K8sResourceItem) => ['Deployment', 'StatefulSet'].includes(row.kind)

function actionItems(row: K8sResourceItem): K8sActionItem[] {
  const items: K8sActionItem[] = [
    { key: 'detail', label: '详情', icon: <EyeOutlined /> },
    { key: 'yaml', label: 'YAML', icon: <DownloadOutlined /> },
  ]
  if (row.kind === 'Pod') {
    items.push({ key: 'exec', label: '进入容器', icon: <CodeOutlined /> })
    items.push({ key: 'logs', label: '查看日志', icon: <FileTextOutlined /> })
  }
  items.push({ key: 'edit', label: '编辑', icon: <EditOutlined /> })
  if (row.kind === 'Node') {
    items.push(row.status === 'Ready'
      ? { key: 'cordon', label: '禁止调度', icon: <StopOutlined /> }
      : { key: 'uncordon', label: '恢复调度', icon: <PoweroffOutlined /> })
    items.push({ key: 'drain', label: '驱逐', icon: <StopOutlined />, danger: true })
  }
  if (scalable(row)) {
    items.push({ key: 'scale', label: '扩缩容', icon: <SlidersOutlined /> })
    items.push({ key: 'restart', label: '重启', icon: <ReloadOutlined /> })
  }
  if (row.kind === 'CronJob') {
    items.push(row.status === 'Suspended'
      ? { key: 'trigger', label: '手动触发', icon: <PlayCircleOutlined /> }
      : { key: 'suspend', label: '暂停', icon: <PoweroffOutlined /> })
  }
  if (row.kind === 'Secret') items.push({ key: 'reveal', label: '查看 Secret', icon: <KeyOutlined /> })
  items.push({ key: 'delete', label: '删除', icon: <DeleteOutlined />, danger: true })
  return items
}

function yamlText(item: K8sResourceItem): string {
  const body = (value: unknown, indent = 0): string => {
    const pad = ' '.repeat(indent)
    if (Array.isArray(value)) return value.map((v) => `${pad}- ${typeof v === 'object' ? JSON.stringify(v) : String(v)}`).join('\n')
    if (value && typeof value === 'object') {
      return Object.entries(value as Record<string, unknown>).map(([k, v]) => {
        if (v && typeof v === 'object') return `${pad}${k}:\n${body(v, indent + 2)}`
        return `${pad}${k}: ${JSON.stringify(v)}`
      }).join('\n')
    }
    return `${pad}${JSON.stringify(value)}`
  }
  return body(item.yaml_summary ?? {})
}

function toMap(rows?: KvRow[]): Record<string, string> {
  const out: Record<string, string> = {}
  for (const row of rows ?? []) if (row.key.trim()) out[row.key.trim()] = row.value
  return out
}

function buildManifest(values: Record<string, unknown>): Record<string, unknown> {
  const kind = String(values.kind ?? '')
  const metadata: Record<string, unknown> = {
    name: String(values.name ?? ''),
    labels: toMap(values.labels as KvRow[]),
    annotations: toMap(values.annotations as KvRow[]),
  }
  if (values.namespace) metadata.namespace = values.namespace
  const data = toMap(values.data as KvRow[])
  const manifest: Record<string, unknown> = {
    apiVersion: kind === 'StorageClass' ? 'storage.k8s.io/v1' : kind === 'Role' || kind === 'RoleBinding' ? 'rbac.authorization.k8s.io/v1' : 'v1',
    kind, metadata,
  }
  if (kind === 'ConfigMap' || kind === 'Secret') manifest.data = data
  if (kind === 'Secret') manifest.type = String(values.secret_type || 'Opaque')
  if (kind === 'Service') {
    manifest.spec = {
      type: values.service_type || 'ClusterIP',
      selector: toMap(values.selector as KvRow[]),
      ports: [{ protocol: values.protocol || 'TCP', port: Number(values.port || 80),
        targetPort: Number(values.target_port || values.port || 80),
        ...(values.node_port ? { nodePort: Number(values.node_port) } : {}) }],
    }
  }
  if (kind === 'Ingress') {
    manifest.spec = { ingressClassName: values.ingress_class_name || undefined, rules: [{
      host: values.host, http: { paths: [{ path: values.path || '/', pathType: 'Prefix',
        backend: { service: { name: values.service_name, port: { number: Number(values.service_port || 80) } } } }] },
    }] }
  }
  if (kind === 'PersistentVolumeClaim') {
    manifest.spec = { accessModes: ['ReadWriteOnce'],
      resources: { requests: { storage: values.storage_size || '1Gi' } },
      ...(values.storage_class_name ? { storageClassName: values.storage_class_name } : {}) }
  }
  if (kind === 'StorageClass') {
    manifest.provisioner = values.provisioner || 'kubernetes.io/no-provisioner'
    manifest.reclaimPolicy = values.reclaim_policy || 'Delete'
  }
  return manifest
}

/** 逐页字段口径对齐参照站，而不是所有页共用一个「摘要」列。 */
function buildColumns(config: ResourcePageConfig, onOpen: (row: K8sResourceItem) => void): ColumnsType<K8sResourceItem> {
  const nameCol: ColumnsType<K8sResourceItem>[number] = {
    title: config.group === 'pods' ? 'Pod 名称' : config.group === 'images' ? '镜像名称' :
      config.group === 'namespaces' ? '命名空间' : config.group === 'nodes' ? '节点名称' : '资源名称',
    dataIndex: 'name', width: 260,
    render: (v: string, row) => <Button type="link" size="small" style={{ padding: 0, height: 'auto' }} onClick={() => onOpen(row)}>{v}</Button>,
  }
  const statusCol: ColumnsType<K8sResourceItem>[number] = {
    title: '状态', dataIndex: 'status', width: 130,
    render: (v: string, row) => <Tag color={statusColor(v)}>{row.status_display || v}</Tag>,
  }
  const createdCol: ColumnsType<K8sResourceItem>[number] = {
    title: config.group === 'events' ? '最后时间' : '创建时间', dataIndex: 'created_at', width: 175,
    render: (v: string) => v ? v.slice(0, 19).replace('T', ' ') : '—',
  }
  const namespaceCol: ColumnsType<K8sResourceItem>[number] = {
    title: '命名空间', dataIndex: 'namespace', width: 150,
    render: (v: string) => v || '—',
  }
  const kindCol: ColumnsType<K8sResourceItem>[number] = {
    title: '类型', dataIndex: 'kind', width: 150,
    render: (v: string) => <Tag color="blue">{v}</Tag>,
  }
  const byGroup: Record<string, ColumnsType<K8sResourceItem>> = {
    nodes: [nameCol, statusCol,
      { title: 'IP / Runtime', width: 230, render: (_, r) => `${dstr(r, 'internal_ip')} / ${dstr(r, 'runtime_version')}` },
      { title: 'Kubelet', width: 140, render: (_, r) => dstr(r, 'kubelet_version') }, createdCol],
    namespaces: [nameCol, statusCol,
      { title: '摘要', dataIndex: 'summary', ellipsis: true },
      { title: '标签', width: 200, render: (_, r) => Object.keys(r.labels ?? {}).join(', ') || '—' }, createdCol],
    workloads: [kindCol, nameCol, namespaceCol, statusCol, { title: '副本 / 摘要', dataIndex: 'summary', ellipsis: true }, createdCol],
    pods: [nameCol, namespaceCol, statusCol,
      { title: 'Pod IP / 重启', width: 180, render: (_, r) => `${dstr(r, 'pod_ip')} / ${dnum(r, 'restart_count')}` },
      { title: '所在节点', width: 180, render: (_, r) => dstr(r, 'node_name') }, createdCol],
    images: [nameCol, { title: '所在节点', width: 180, render: (_, r) => dstr(r, 'node_name') }, statusCol,
      { title: '镜像大小', width: 120, render: (_, r) => dstr(r, 'size') },
      { title: '别名数', width: 90, render: (_, r) => dnum(r, 'alias_count') }],
    network: [kindCol, nameCol, namespaceCol, statusCol, { title: '地址 / 端口', dataIndex: 'summary', ellipsis: true }, createdCol],
    configs: [kindCol, nameCol, namespaceCol, statusCol, { title: '摘要', dataIndex: 'summary', ellipsis: true }, createdCol],
    storage: [kindCol, nameCol, namespaceCol, statusCol,
      { title: '容量 / 绑定', dataIndex: 'summary', ellipsis: true }, createdCol],
    events: [kindCol, { title: '原因', width: 150, render: (_, r) => dstr(r, 'reason') || r.status }, namespaceCol,
      { title: '对象', dataIndex: 'summary', ellipsis: true },
      { title: '消息', width: 260, render: (_, r) => dstr(r, 'message') },
      { title: '次数', width: 80, render: (_, r) => dnum(r, 'count') }, createdCol],
  }
  return byGroup[config.group] ?? [kindCol, nameCol, namespaceCol, statusCol,
    { title: '摘要', dataIndex: 'summary', ellipsis: true }, createdCol]
}

export default function K8sResourcePage({ config }: { config: ResourcePageConfig }) {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  const [namespaces, setNamespaces] = useState<string[]>([])
  const [namespace, setNamespace] = useState<string | undefined>()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState<string | undefined>()
  const [kind, setKind] = useState<string | undefined>()
  const [rows, setRows] = useState<K8sResourceItem[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [autoRefresh, setAutoRefresh] = useState<string | undefined>()
  const [selectedKeys, setSelectedKeys] = useState<string[]>([])
  const [detail, setDetail] = useState<K8sResourceItem | null>(null)
  const [logTarget, setLogTarget] = useState<PodLogTarget | null>(null)
  const [execTarget, setExecTarget] = useState<PodExecTarget | null>(null)
  const [secretOpen, setSecretOpen] = useState(false)
  const [secretValues, setSecretValues] = useState<Record<string, string>>({})
  const [editTarget, setEditTarget] = useState<K8sResourceItem | null>(null)
  const [editLabels, setEditLabels] = useState<KvRow[]>([])
  const [editAnnotations, setEditAnnotations] = useState<KvRow[]>([])
  const [scaleTarget, setScaleTarget] = useState<K8sResourceItem | null>(null)
  const [replicas, setReplicas] = useState(1)
  const [batchResult, setBatchResult] = useState<Array<{ resource: string; namespace: string; status: string; message: string }> | null>(null)
  const [createOpen, setCreateOpen] = useState(false)
  const [manifestJson, setManifestJson] = useState('')
  const [form] = Form.useForm()
  const [createKind, setCreateKind] = useState<string>(CREATE_KINDS[config.group]?.[0] ?? 'ConfigMap')
  const [messageApi, contextHolder] = message.useMessage()

  useEffect(() => {
    void clusterApi.list({ page: 1, size: 200 }).then((result) => {
      const list = result?.list ?? []
      setClusters(list)
      const first = list.find((item) => item.status !== 'disabled')
      if (first && !cluster) setCluster(first.id)
    }).catch(() => setClusters([]))
  }, [cluster])

  useEffect(() => {
    if (!cluster || !config.namespace) { setNamespaces([]); return }
    void resourceApi.namespaceOptions(cluster).then((r) => setNamespaces(r.namespaces ?? [])).catch(() => setNamespaces([]))
  }, [cluster, config.namespace])

  const reload = useCallback(async () => {
    if (!cluster) { setRows([]); setTotal(0); return }
    setLoading(true)
    try {
      const result = await resourceApi.list(config.group, { cluster, namespace, q, status, kind, page })
      setRows(result.list ?? [])
      setTotal(result.total ?? 0)
      setSelectedKeys([])
    } catch {
      setRows([]); setTotal(0)
    } finally { setLoading(false) }
  }, [cluster, config.group, namespace, q, status, kind, page])

  useEffect(() => { void reload() }, [reload])
  useEffect(() => {
    if (autoRefresh !== '开启') return
    const timer = window.setInterval(() => { void reload() }, 10000)
    return () => window.clearInterval(timer)
  }, [autoRefresh, reload])

  const run = async (fn: () => Promise<unknown>, ok?: string) => {
    try {
      const result = await fn()
      if (ok) messageApi.success(ok)
      if (result && typeof result === 'object' && 'message' in result) {
        messageApi.success(String((result as { message: string }).message))
      }
      void reload()
      return result
    } catch (error) {
      messageApi.error(error instanceof Error ? error.message : String(error))
      return undefined
    }
  }

  const confirmAction = (title: string, content: string, action: () => Promise<unknown>, danger = false) => {
    Modal.confirm({
      title, content, okText: danger ? '确认删除' : '确认执行', cancelText: '取消',
      okButtonProps: danger ? { danger: true } : undefined,
      onOk: async () => { await run(action, '操作已完成') },
    })
  }

  const onAction = (row: K8sResourceItem, key: string) => {
    const base = { cluster, kind: row.kind, namespace: row.namespace, name: row.name }
    switch (key) {
      case 'detail': setDetail(row); return
      case 'yaml': {
        const blob = new Blob([yamlText(row)], { type: 'application/yaml;charset=utf-8' })
        const url = URL.createObjectURL(blob)
        const a = document.createElement('a')
        a.href = url
        a.download = `${row.kind}-${row.namespace || 'cluster'}-${row.name}.yaml`
        a.click(); URL.revokeObjectURL(url)
        return
      }
      case 'exec': setExecTarget({ cluster, namespace: row.namespace, pod: row.name, containers: listOf(row, 'containers') }); return
      case 'logs': setLogTarget({ cluster, namespace: row.namespace, pod: row.name, containers: listOf(row, 'containers') }); return
      case 'edit':
        setEditTarget(row)
        setEditLabels(Object.entries(row.labels ?? {}).map(([k, v]) => ({ key: k, value: String(v) })))
        setEditAnnotations(Object.entries(row.annotations ?? {}).map(([k, v]) => ({ key: k, value: String(v) })))
        return
      case 'scale': setScaleTarget(row); setReplicas(Number(row.detail?.replicas ?? 1)); return
      case 'delete':
        confirmAction('删除 K8s 资源',
          `确认删除 ${row.kind} ${row.namespace ? `${row.namespace}/` : ''}${row.name}？该操作会直接提交到 Kubernetes API。`,
          () => resourceApi.remove(base), true)
        return
      case 'cordon': confirmAction('禁止节点调度', `确认禁止调度节点 ${row.name}？`, () => resourceApi.action('cordon', base)); return
      case 'uncordon': confirmAction('恢复节点调度', `确认恢复节点 ${row.name} 的调度？`, () => resourceApi.action('uncordon', base)); return
      case 'drain': confirmAction('驱逐节点 Pod',
        `确认驱逐节点 ${row.name} 上的 Pod？该操作会禁止调度节点并驱逐非 DaemonSet Pod。`,
        () => resourceApi.action('drain', base), true); return
      case 'restart': confirmAction('滚动重启',
        `确认滚动重启 ${row.kind} ${row.namespace}/${row.name}？`, () => resourceApi.action('restart', base)); return
      case 'trigger': confirmAction('手动触发 CronJob',
        `确认立即触发 CronJob ${row.namespace}/${row.name} 创建一次 Job？`, () => resourceApi.action('trigger', base)); return
      case 'suspend': confirmAction('暂停 CronJob',
        `确认暂停 CronJob ${row.namespace}/${row.name}？`, () => resourceApi.action('suspend', base)); return
      case 'reveal':
        confirmAction('查看 Secret',
          `确认查看 Secret ${row.namespace}/${row.name} 的敏感值？该操作会写入敏感访问审计。`,
          async () => {
            const result = await resourceApi.action('reveal', base)
            if (result && typeof result === 'object' && 'values' in result) {
              setSecretValues((result as unknown as { values: Record<string, string> }).values)
              setSecretOpen(true)
            }
            return result
          })
        return
      default: return
    }
  }

  const batch = async (action: 'delete' | 'restart') => {
    const targets = rows.filter((row) => selectedKeys.includes(`${row.kind}/${row.namespace}/${row.name}/${row.uid}`))
    if (!targets.length) return
    confirmAction(action === 'delete' ? '批量删除 K8s 资源' : '批量重启工作负载',
      `确认对以下 ${targets.length} 个资源执行${action === 'delete' ? '删除' : '重启'}：${targets.map((r) => `${r.kind}/${r.namespace ? `${r.namespace}/` : ''}${r.name}`).join('，')}`,
      async () => {
        const results = await Promise.allSettled(targets.map((row) => action === 'delete'
          ? resourceApi.remove({ cluster, kind: row.kind, namespace: row.namespace, name: row.name })
          : resourceApi.action('restart', { cluster, kind: row.kind, namespace: row.namespace, name: row.name })))
        setBatchResult(results.map((result, index) => ({
          resource: `${targets[index].kind}/${targets[index].name}`,
          namespace: targets[index].namespace || '-',
          status: result.status === 'fulfilled' ? '成功' : '失败',
          message: result.status === 'fulfilled' ? '已完成' : String(result.reason?.message ?? result.reason),
        })))
        void reload()
        return { message: `批量${action === 'delete' ? '删除' : '重启'}已完成` }
      }, action === 'delete')
  }

  const columns = useMemo(() => {
    const base = buildColumns(config, setDetail)
    return [
      { title: '序号', width: 64, fixed: 'left' as const,
        render: (_: unknown, __: K8sResourceItem, index: number) => (page - 1) * 10 + index + 1 },
      ...base,
      {
        title: '操作', key: 'ops', width: 100, fixed: 'right' as const,
        render: (_: unknown, row: K8sResourceItem) => (
          <K8sActionMenu items={actionItems(row)} onAction={(key) => onAction(row, key)} />
        ),
      },
    ]
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [config, cluster, page])

  const submitCreate = async () => {
    const values = await form.validateFields()
    let manifest: Record<string, unknown>
    if (STRUCTURED_KINDS.includes(createKind)) {
      manifest = buildManifest({ ...values, kind: createKind })
    } else {
      try { manifest = JSON.parse(manifestJson) as Record<string, unknown> }
      catch { messageApi.error('JSON 清单格式不正确'); return }
    }
    const result = await run(() => resourceApi.create(config.group, manifest, cluster), '资源已创建')
    if (result) { setCreateOpen(false); form.resetFields(); setManifestJson('') }
  }

  const submitEdit = async () => {
    if (!editTarget) return
    const manifest = {
      apiVersion: 'v1', kind: editTarget.kind,
      metadata: { name: editTarget.name, namespace: editTarget.namespace,
        labels: toMap(editLabels), annotations: toMap(editAnnotations) },
    }
    const result = await run(() => resourceApi.patch(config.group, manifest, cluster), '元数据已保存')
    if (result) setEditTarget(null)
  }

  return (
    <div className="k8s-ux">
      {contextHolder}
      <Card bodyStyle={{ padding: 16 }} title={config.title}>
        <Space wrap style={{ marginBottom: 12 }}>
          {config.create ? <Button type="primary" icon={<PlusOutlined />}
            onClick={() => { form.resetFields(); setCreateKind(CREATE_KINDS[config.group]?.[0] ?? 'ConfigMap'); setManifestJson(''); setCreateOpen(true) }}>新增</Button> : null}
          {config.group === 'workloads' ? <Button icon={<ReloadOutlined />} onClick={() => void batch('restart')}>批量重启</Button> : null}
          {selectedKeys.length ? <span className="k8s-selection-count">已选 {selectedKeys.length} 项</span> : null}
          {selectedKeys.length ? <Button danger icon={<DeleteOutlined />} onClick={() => void batch('delete')}>批量删除</Button> : null}
          <Input.Search allowClear placeholder="搜索名称、命名空间" style={{ width: 230 }}
            value={q} onChange={(e) => { setQ(e.target.value); setPage(1) }} onSearch={() => void reload()} />
          {config.kinds ? <Select allowClear placeholder="全部类型" style={{ width: 170 }} value={kind}
            onChange={(v) => { setKind(v); setPage(1) }} options={config.kinds} /> : null}
          {config.namespace ? <Select allowClear placeholder="全部命名空间" style={{ width: 190 }} value={namespace}
            onChange={(v) => { setNamespace(v); setPage(1) }}
            options={namespaces.map((item) => ({ value: item, label: item }))} /> : null}
          {config.status ? <Select allowClear placeholder="全部状态" style={{ width: 150 }} value={status}
            onChange={(v) => { setStatus(v); setPage(1) }}
            options={(config.statusOptions ?? ['Ready', 'Running', 'Pending', 'Failed', 'Configured'])
              .map((v) => ({ value: v, label: v }))} /> : null}
          {config.autoRefresh ? <Select allowClear placeholder="自动刷新" style={{ width: 150 }} value={autoRefresh}
            onChange={(v) => setAutoRefresh(v)}
            options={[{ value: '开启', label: '自动刷新：开启' }, { value: '关闭', label: '自动刷新：关闭' }]} /> : null}
          <Button type="primary" icon={<SearchOutlined />} loading={loading} onClick={() => void reload()}>查询</Button>
        </Space>
        <Space wrap style={{ marginBottom: 12 }}>
          <Select allowClear placeholder="选择集群" style={{ width: 210 }} value={cluster}
            onChange={(v) => { setCluster(v); setPage(1) }}
            options={clusters.map((item) => ({ value: item.id, label: item.name }))} />
        </Space>
        {!cluster ? <Alert type="info" showIcon style={{ marginBottom: 12 }} message="请先接入并启用一个 K8s 集群" /> : null}
        <Table rowKey={(row) => `${row.kind}/${row.namespace}/${row.name}/${row.uid}`}
          columns={columns} dataSource={rows} loading={loading} size="small" scroll={{ x: 1500 }}
          rowSelection={{ selectedRowKeys: selectedKeys, onChange: (keys) => setSelectedKeys(keys.map(String)) }}
          rowClassName={(row) => row.status === 'Warning' ? 'k8s-row-warning' : ''}
          pagination={{ current: page, pageSize: 10, total, showSizeChanger: false,
            onChange: (p) => setPage(p), showTotal: (t) => `共 ${t} 条` }} />
      </Card>

      <K8sDetailModal item={detail} open={!!detail} onClose={() => setDetail(null)} />
      <PodLogModal target={logTarget} onClose={() => setLogTarget(null)} />
      <PodExecDialog target={execTarget} onClose={() => setExecTarget(null)} />

      <Modal title="Secret 明文（本次访问已记入审计）" open={secretOpen} onCancel={() => setSecretOpen(false)} footer={null} width={900}>
        <div className="k8s-kv-list">
          {Object.entries(secretValues).map(([key, value], index) => (
            <div className="k8s-kv-row" key={key}>
              <span className="idx">{index + 1}</span><span className="key">{key}</span><span className="value">{value}</span>
            </div>
          ))}
        </div>
      </Modal>

      <Modal title={editTarget ? `编辑 ${editTarget.kind} / ${editTarget.name}` : '编辑资源'}
        open={!!editTarget} onCancel={() => setEditTarget(null)} onOk={() => void submitEdit()}
        okText="保存" width={760}>
        <div className="k8s-detail-section"><h4>元数据</h4>
          <div style={{ marginBottom: 10 }}><span style={{ fontSize: 12, color: '#64748b' }}>Labels</span>
            <KeyValueEditor value={editLabels} onChange={setEditLabels} emptyText="暂无 labels" /></div>
          <div><span style={{ fontSize: 12, color: '#64748b' }}>Annotations</span>
            <KeyValueEditor value={editAnnotations} onChange={setEditAnnotations} emptyText="暂无 annotations" /></div>
        </div>
      </Modal>

      <Modal title={`新增${config.title}`} open={createOpen} onCancel={() => setCreateOpen(false)}
        onOk={() => void submitCreate()} okText="创建" width={780}>
        <Form form={form} layout="vertical" initialValues={{ kind: createKind, port: 80, target_port: 80,
          storage_size: '1Gi', provisioner: 'kubernetes.io/no-provisioner', reclaim_policy: 'Delete' }}>
          <div className="k8s-detail-section"><h4>基础信息</h4>
            <Form.Item label="资源类型" name="kind">
              <Select options={(config.kinds?.length ? config.kinds.map((k) => k.value) : CREATE_KINDS[config.group] ?? [])
                .map((k) => ({ value: k, label: k }))}
                onChange={(v) => setCreateKind(v)} />
            </Form.Item>
            <Form.Item label="名称" name="name" rules={[{ required: true, message: '请填写资源名称' }]}>
              <Input placeholder="资源名称" />
            </Form.Item>
            {config.namespace ? <Form.Item label="命名空间" name="namespace">
              <Select allowClear options={namespaces.map((n) => ({ value: n, label: n }))} />
            </Form.Item> : null}
          </div>
          {STRUCTURED_KINDS.includes(createKind) ? (
            <>
              {createKind === 'Secret' ? <Form.Item label="Secret 类型" name="secret_type"><Input placeholder="Opaque" /></Form.Item> : null}
              {createKind === 'Service' ? <>
                <div className="k8s-detail-section"><h4>Service 规格</h4></div>
                <Form.Item label="服务类型" name="service_type"><Select options={['ClusterIP', 'NodePort', 'LoadBalancer'].map((v) => ({ value: v, label: v }))} /></Form.Item>
                <Form.Item label="协议" name="protocol"><Select options={['TCP', 'UDP'].map((v) => ({ value: v, label: v }))} /></Form.Item>
                <Form.Item label="端口" name="port"><InputNumber min={1} max={65535} /></Form.Item>
                <Form.Item label="目标端口" name="target_port"><InputNumber min={1} max={65535} /></Form.Item>
                <Form.Item label="NodePort" name="node_port"><InputNumber min={30000} max={32767} placeholder="可选" /></Form.Item>
                <Form.Item label="Selector" name="selector"><KeyValueEditor emptyText="暂无 selector" /></Form.Item>
              </> : null}
              {createKind === 'Ingress' ? <>
                <div className="k8s-detail-section"><h4>Ingress 规格</h4></div>
                <Form.Item label="域名" name="host"><Input placeholder="app.example.com" /></Form.Item>
                <Form.Item label="路径" name="path"><Input placeholder="/" /></Form.Item>
                <Form.Item label="后端 Service" name="service_name"><Input /></Form.Item>
                <Form.Item label="后端端口" name="service_port"><InputNumber min={1} max={65535} /></Form.Item>
                <Form.Item label="IngressClass" name="ingress_class_name"><Input placeholder="可选" /></Form.Item>
              </> : null}
              {createKind === 'PersistentVolumeClaim' ? <>
                <div className="k8s-detail-section"><h4>PVC 规格</h4></div>
                <Form.Item label="容量" name="storage_size"><Input placeholder="1Gi" /></Form.Item>
                <Form.Item label="StorageClass" name="storage_class_name"><Input placeholder="可选" /></Form.Item>
              </> : null}
              {createKind === 'StorageClass' ? <>
                <div className="k8s-detail-section"><h4>StorageClass 规格</h4></div>
                <Form.Item label="Provisioner" name="provisioner"><Input /></Form.Item>
                <Form.Item label="回收策略" name="reclaim_policy"><Select options={['Delete', 'Retain', 'Recycle'].map((v) => ({ value: v, label: v }))} /></Form.Item>
              </> : null}
              {['ConfigMap', 'Secret'].includes(createKind) ? <Form.Item label="数据" name="data">
                <KeyValueEditor emptyText="暂无数据" password={createKind === 'Secret'} /></Form.Item> : null}
              <div className="k8s-detail-section"><h4>元数据</h4></div>
              <Form.Item label="Labels" name="labels"><KeyValueEditor emptyText="暂无 labels" /></Form.Item>
              <Form.Item label="Annotations" name="annotations"><KeyValueEditor emptyText="暂无 annotations" /></Form.Item>
            </>
          ) : (
            <Alert type="info" showIcon style={{ marginBottom: 10 }}
              message="该资源类型使用 JSON 清单创建，字段与 Kubernetes API 一致。" />
          )}
          {!STRUCTURED_KINDS.includes(createKind) ? <Input.TextArea rows={12} value={manifestJson}
            onChange={(e) => setManifestJson(e.target.value)} placeholder='{"apiVersion":"apps/v1","kind":"Deployment",...}' /> : null}
        </Form>
      </Modal>

      <Modal title="调整副本数" open={!!scaleTarget} onCancel={() => setScaleTarget(null)}
        onOk={() => void run(async () => {
          if (!scaleTarget) return
          await resourceApi.action('scale', { cluster, kind: scaleTarget.kind,
            namespace: scaleTarget.namespace, name: scaleTarget.name, replicas })
          setScaleTarget(null)
        }, '已调整')}>
        <InputNumber min={0} max={1000} value={replicas} onChange={(v) => setReplicas(Number(v ?? 0))} />
      </Modal>

      <Modal title="批量操作结果" open={!!batchResult} onCancel={() => setBatchResult(null)} footer={null} width={820}>
        <Table rowKey={(_, index) => String(index)} size="small" pagination={false} dataSource={batchResult ?? []}
          columns={[
            { title: '资源', dataIndex: 'resource' }, { title: '命名空间', dataIndex: 'namespace' },
            { title: '状态', dataIndex: 'status', render: (v: string) => <Tag color={v === '成功' ? 'green' : 'red'}>{v}</Tag> },
            { title: '结果', dataIndex: 'message', ellipsis: true },
          ]} />
      </Modal>
    </div>
  )
}
