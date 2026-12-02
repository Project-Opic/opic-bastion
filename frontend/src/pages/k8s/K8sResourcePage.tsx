import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  Alert, Button, Card, Drawer, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tag, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import PodTerminal from './PodTerminal'
import {
  resourceApi, type K8sResourceItem, type ResourceGroupKey,
} from '../../api/k8s/resource'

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

function actionsFor(row: K8sResourceItem): string[] {
  switch (row.kind) {
    case 'Node': return row.status === 'Ready' ? ['cordon', 'drain'] : ['uncordon']
    case 'Deployment': case 'StatefulSet': return ['scale', 'restart', 'delete']
    case 'DaemonSet': return ['restart', 'delete']
    case 'CronJob': return [row.status === 'Suspended' ? 'trigger' : 'suspend', 'delete']
    case 'Pod': case 'Service': case 'Ingress': case 'ConfigMap':
    case 'PersistentVolumeClaim': return ['delete']
    case 'Secret': return ['reveal', 'delete']
    default: return ['delete']
  }
}

const ACTION_LABELS: Record<string, string> = {
  cordon: '不可调度', uncordon: '恢复调度', drain: '排空', scale: '扩缩容',
  restart: '重启', suspend: '暂停', trigger: '触发', reveal: '查看',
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
  const [autoRefresh, setAutoRefresh] = useState(false)
  const [detail, setDetail] = useState<K8sResourceItem | null>(null)
  const [logTarget, setLogTarget] = useState<K8sResourceItem | null>(null)
  const [logs, setLogs] = useState('')
  const [revealed, setRevealed] = useState<Record<string, string> | null>(null)
  const [scaleTarget, setScaleTarget] = useState<K8sResourceItem | null>(null)
  const [podTarget, setPodTarget] = useState<{ cluster?: number; namespace: string; pod: string; container?: string } | null>(null)
  const [createOpen, setCreateOpen] = useState(false)
  const [manifest, setManifest] = useState('')
  const [replicas, setReplicas] = useState(1)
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
    } catch {
      setRows([]); setTotal(0)
    } finally { setLoading(false) }
  }, [cluster, config.group, namespace, q, status, kind, page])

  useEffect(() => { void reload() }, [reload])
  useEffect(() => {
    if (!autoRefresh) return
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
      if (result && typeof result === 'object' && 'values' in result) {
        setRevealed((result as { values: Record<string, string> }).values)
      }
      void reload()
    } catch (error) {
      messageApi.error(error instanceof Error ? error.message : String(error))
    }
  }

  const doAction = (row: K8sResourceItem, action: string) => {
    if (action === 'scale') {
      setScaleTarget(row)
      setReplicas(Number(row.detail?.replicas ?? 1))
      return
    }
    void run(() => resourceApi.action(action, {
      cluster, kind: row.kind, namespace: row.namespace, name: row.name,
    }))
  }

  const openLogs = async (row: K8sResourceItem) => {
    setLogTarget(row)
    setLogs('读取中…')
    try {
      const result = await resourceApi.podLogs({ cluster, namespace: row.namespace, pod: row.name, tail: 300 })
      setLogs(result.logs || '（无日志）')
    } catch (error) {
      setLogs(error instanceof Error ? error.message : String(error))
    }
  }

  const columns = useMemo(() => {
    const base = buildColumns(config, setDetail)
    return [...base, {
      title: '操作', key: 'ops', width: 300, fixed: 'right' as const,
      render: (_: unknown, row: K8sResourceItem) => (
        <Space size={2} wrap>
          <Button size="small" type="link" onClick={() => setDetail(row)}>详情</Button>
          {row.kind === 'Pod' ? <Button size="small" type="link" onClick={() => void openLogs(row)}>日志</Button> : null}
          {row.kind === 'Pod' ? <Button size="small" type="link" onClick={() => setPodTarget({
            cluster, namespace: row.namespace, pod: row.name,
            container: listOf(row, 'containers').length === 1 ? listOf(row, 'containers')[0] : undefined,
          })}>终端</Button> : null}
          {actionsFor(row).filter((a) => a !== 'delete').map((action) => (
            <Button key={action} size="small" type="link" onClick={() => doAction(row, action)}>
              {ACTION_LABELS[action] ?? action}
            </Button>
          ))}
          {actionsFor(row).includes('delete') ? (
            <Popconfirm title={`确认删除 ${row.kind}/${row.name}？`}
              onConfirm={() => void run(() => resourceApi.remove({
                cluster, kind: row.kind, namespace: row.namespace, name: row.name,
              }), '资源已删除')}>
              <Button size="small" type="link" danger>删除</Button>
            </Popconfirm>
          ) : null}
        </Space>
      ),
    }]
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [config, cluster])

  return (
    <Card bodyStyle={{ padding: 16 }}>
      {contextHolder}
      <Space wrap style={{ marginBottom: 12 }}>
        <Select allowClear placeholder="选择集群" style={{ width: 210 }} value={cluster}
          onChange={(v) => { setCluster(v); setPage(1) }}
          options={clusters.map((item) => ({ value: item.id, label: item.name }))} />
        {config.kinds ? <Select allowClear placeholder="全部类型" style={{ width: 170 }} value={kind}
          onChange={(v) => { setKind(v); setPage(1) }} options={config.kinds} /> : null}
        {config.namespace ? <Select allowClear placeholder="全部命名空间" style={{ width: 190 }} value={namespace}
          onChange={(v) => { setNamespace(v); setPage(1) }}
          options={namespaces.map((item) => ({ value: item, label: item }))} /> : null}
        {config.status ? <Select allowClear placeholder="全部状态" style={{ width: 150 }} value={status}
          onChange={(v) => { setStatus(v); setPage(1) }}
          options={(config.statusOptions ?? ['Ready', 'Running', 'Pending', 'Failed', 'Configured'])
            .map((v) => ({ value: v, label: v }))} /> : null}
        <Input.Search allowClear placeholder="搜索名称 / 摘要" style={{ width: 230 }}
          value={q} onChange={(e) => { setQ(e.target.value); setPage(1) }} onSearch={() => void reload()} />
        <Button type="primary" onClick={() => void reload()} loading={loading}>查询</Button>
        {config.create ? <Button onClick={() => { setManifest(''); setCreateOpen(true) }}>新增</Button> : null}
        {config.autoRefresh ? <Button type={autoRefresh ? 'primary' : 'default'}
          onClick={() => setAutoRefresh((v) => !v)}>自动刷新：{autoRefresh ? '开启' : '关闭'}</Button> : null}
      </Space>
      {!cluster ? <Alert type="info" showIcon style={{ marginBottom: 12 }} message="请先接入并启用一个 K8s 集群" /> : null}
      <Table rowKey={(row) => `${row.kind}/${row.namespace}/${row.name}/${row.uid}`}
        columns={columns} dataSource={rows} loading={loading} size="small" scroll={{ x: 1350 }}
        pagination={{ current: page, pageSize: 10, total, showSizeChanger: false,
          onChange: (p) => setPage(p), showTotal: (t) => `共 ${t} 条` }} />

      <Drawer title={detail ? `${detail.kind} / ${detail.name}` : '资源详情'}
        width={780} open={!!detail} onClose={() => { setDetail(null); setRevealed(null) }}>
        {detail ? (
          <Space direction="vertical" style={{ width: '100%' }} size="middle">
            <div><Tag color="blue">{detail.kind}</Tag>
              <Tag color={statusColor(detail.status)}>{detail.status_display || detail.status}</Tag>
              <span style={{ color: '#8c8c8c' }}>{detail.summary}</span></div>
            {revealed ? <div><h4>Secret 明文（本次访问已记入审计）</h4>
              <pre style={{ background: '#f6f6f6', padding: 12, maxHeight: 260, overflow: 'auto' }}>
                {JSON.stringify(revealed, null, 2)}</pre></div> : null}
            <div><h4>关键信息</h4>
              <pre style={{ background: '#f6f6f6', padding: 12, maxHeight: 260, overflow: 'auto' }}>
                {JSON.stringify(detail.detail, null, 2)}</pre></div>
            <div><h4>YAML 摘要</h4>
              <pre style={{ background: '#f6f6f6', padding: 12, maxHeight: 420, overflow: 'auto' }}>
                {JSON.stringify(detail.yaml_summary, null, 2)}</pre></div>
          </Space>
        ) : null}
      </Drawer>

      <Modal title="查看日志" open={!!logTarget} onCancel={() => setLogTarget(null)} footer={null} width={900}>
        <pre style={{ background: '#1f1f1f', color: '#d9d9d9', padding: 12, maxHeight: 560, overflow: 'auto' }}>{logs}</pre>
      </Modal>
      <PodTerminal target={podTarget} onClose={() => setPodTarget(null)} />

      <Modal title="新增资源（YAML / JSON）" open={createOpen} onCancel={() => setCreateOpen(false)}
        onOk={() => void run(async () => {
          const parsed = JSON.parse(manifest) as Record<string, unknown>
          await resourceApi.create(config.group, parsed, cluster)
          setCreateOpen(false)
        }, '资源已创建')} width={760}>
        <Alert type="info" showIcon style={{ marginBottom: 12 }}
          message="粘贴资源清单（JSON）。写入真实集群，请确认目标集群与命名空间。" />
        <Input.TextArea rows={16} value={manifest} onChange={(e) => setManifest(e.target.value)}
          placeholder={'{\n  "apiVersion": "v1",\n  "kind": "Namespace",\n  "metadata": { "name": "demo" }\n}'} />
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
    </Card>
  )
}
