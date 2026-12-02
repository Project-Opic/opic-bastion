import { useCallback, useEffect, useState } from 'react'
import {
  Button, Card, Drawer, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tabs, Tag, Tooltip, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import PodTerminal from './PodTerminal'
import {
  RESOURCE_GROUPS, resourceApi,
  type K8sResourceItem, type ResourceGroupKey,
} from '../../api/k8s/resource'

const statusColor = (status: string): string => {
  const s = (status || '').toLowerCase()
  if (['ready', 'available', 'active', 'running', 'succeeded', 'cached', 'configured', 'bound'].includes(s)) return 'green'
  if (['notready', 'failed', 'unavailable', 'error', 'crashloopbackoff'].includes(s)) return 'red'
  if (['updating', 'scaling', 'pending', 'limited', 'suspended'].includes(s)) return 'orange'
  return 'default'
}

/** 资源动作按 Kind 给出，口径与上游 K8S_ACTION_PERMISSION_PAGES 一致。 */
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

export default function ResourceList() {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  const [group, setGroup] = useState<ResourceGroupKey>('pods')
  const [namespaces, setNamespaces] = useState<string[]>([])
  const [namespace, setNamespace] = useState<string | undefined>()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState<string | undefined>()
  const [rows, setRows] = useState<K8sResourceItem[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [detail, setDetail] = useState<K8sResourceItem | null>(null)
  const [logTarget, setLogTarget] = useState<K8sResourceItem | null>(null)
  const [logs, setLogs] = useState('')
  const [revealed, setRevealed] = useState<Record<string, string> | null>(null)
  const [scaleTarget, setScaleTarget] = useState<K8sResourceItem | null>(null)
  const [podTarget, setPodTarget] = useState<{ cluster?: number; namespace: string; pod: string; container?: string } | null>(null)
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

  const loadNamespaces = useCallback(async () => {
    if (!cluster) { setNamespaces([]); return }
    try {
      const result = await resourceApi.namespaceOptions(cluster)
      setNamespaces(result.namespaces ?? [])
    } catch { setNamespaces([]) }
  }, [cluster])

  useEffect(() => { void loadNamespaces() }, [loadNamespaces])

  const reload = useCallback(async () => {
    if (!cluster) { setRows([]); setTotal(0); return }
    setLoading(true)
    try {
      const result = await resourceApi.list(group, { cluster, namespace, q, status, page })
      setRows(result.list ?? [])
      setTotal(result.total ?? 0)
    } catch {
      setRows([]); setTotal(0)
    } finally { setLoading(false) }
  }, [cluster, group, namespace, q, status, page])

  useEffect(() => { void reload() }, [reload])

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

  const columns: ColumnsType<K8sResourceItem> = [
    { title: '类型', dataIndex: 'kind', width: 130, render: (v: string) => <Tag color="blue">{v}</Tag> },
    {
      title: '名称', dataIndex: 'name', width: 240,
      render: (v: string, row) => (
        <Space direction="vertical" size={0}>
          <Button type="link" size="small" style={{ padding: 0, height: 'auto' }} onClick={() => setDetail(row)}>{v}</Button>
          {row.uid ? <span style={{ fontSize: 11, color: '#bfbfbf' }}>{row.uid.slice(0, 20)}</span> : null}
        </Space>
      ),
    },
    { title: '命名空间', dataIndex: 'namespace', width: 150, render: (v: string) => v || <span style={{ color: '#bfbfbf' }}>—</span> },
    {
      title: '状态', dataIndex: 'status', width: 130,
      render: (v: string, row) => <Tag color={statusColor(v)}>{row.status_display || v}</Tag>,
    },
    { title: '摘要', dataIndex: 'summary', ellipsis: true },
    { title: '创建时间', dataIndex: 'created_at', width: 170, render: (v: string) => v ? v.slice(0, 19).replace('T', ' ') : '—' },
    {
      title: '操作', key: 'ops', width: 280, fixed: 'right',
      render: (_, row) => (
        <Space size={2} wrap>
          <Button size="small" type="link" onClick={() => setDetail(row)}>详情</Button>
          {row.kind === 'Pod' ? <Button size="small" type="link" onClick={() => void openLogs(row)}>日志</Button> : null}
          {row.kind === 'Pod' ? <Button size="small" type="link" onClick={() => setPodTarget({
            cluster, namespace: row.namespace, pod: row.name,
            container: Array.isArray(row.detail?.containers) && row.detail.containers.length === 1
              ? String(row.detail.containers[0]) : undefined,
          })}>终端</Button> : null}
          {actionsFor(row).filter((a) => a !== 'delete').map((action) => (
            <Button key={action} size="small" type="link" onClick={() => doAction(row, action)}>
              {{ cordon: '不可调度', uncordon: '恢复调度', drain: '排空', scale: '扩缩容', restart: '重启', suspend: '暂停', trigger: '触发', reveal: '查看' }[action] ?? action}
            </Button>
          ))}
          <Popconfirm
            title={`确认删除 ${row.kind}/${row.name}？`}
            onConfirm={() => void run(() => resourceApi.remove({
              cluster, kind: row.kind, namespace: row.namespace, name: row.name,
            }), '资源已删除')}
          >
            <Button size="small" type="link" danger>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <Card className="k8s-ux" bodyStyle={{ padding: 16 }}>
      {contextHolder}
      <Tabs
        activeKey={group}
        onChange={(key) => { setGroup(key as ResourceGroupKey); setPage(1); setNamespace(undefined) }}
        items={RESOURCE_GROUPS.map((item) => ({ key: item.key, label: item.label }))}
      />
      <Space wrap style={{ marginBottom: 12 }}>
        <Select
          allowClear placeholder="选择集群" style={{ width: 200 }}
          value={cluster} onChange={(v) => { setCluster(v); setPage(1) }}
          options={clusters.map((item) => ({ value: item.id, label: item.name }))}
        />
        <Select
          allowClear placeholder="全部命名空间" style={{ width: 200 }}
          value={namespace} onChange={(v) => { setNamespace(v); setPage(1) }}
          options={namespaces.map((item) => ({ value: item, label: item }))}
        />
        <Input.Search
          allowClear placeholder="搜索名称 / 标签 / 摘要" style={{ width: 260 }}
          value={q} onChange={(e) => { setQ(e.target.value); setPage(1) }}
          onSearch={() => void reload()}
        />
        <Select
          allowClear placeholder="状态" style={{ width: 140 }}
          value={status} onChange={(v) => { setStatus(v); setPage(1) }}
          options={['Ready', 'NotReady', 'Running', 'Pending', 'Failed', 'Succeeded', 'Updating', 'Configured', 'Active', 'Suspended']
            .map((v) => ({ value: v, label: v }))}
        />
        <Button onClick={() => void reload()} loading={loading}>刷新</Button>
        <Tooltip title="页面数据直接读 Kubernetes API，不写回业务库">
          <span style={{ color: '#8c8c8c', fontSize: 12 }}>实时资源 · {total} 条</span>
        </Tooltip>
      </Space>
      <Table
        rowKey={(row) => `${row.kind}/${row.namespace}/${row.name}/${row.uid}`}
        columns={columns} dataSource={rows} loading={loading} size="small" scroll={{ x: 1200 }}
        pagination={{
          current: page, pageSize: 10, total, showSizeChanger: false,
          onChange: (p) => setPage(p), showTotal: (t) => `共 ${t} 条`,
        }}
      />

      <Drawer
        title={detail ? `${detail.kind} / ${detail.name}` : '资源详情'}
        width={760} open={!!detail} onClose={() => { setDetail(null); setRevealed(null) }}
      >
        {detail ? (
          <Space direction="vertical" style={{ width: '100%' }} size="middle">
            <div>
              <Tag color="blue">{detail.kind}</Tag>
              <Tag color={statusColor(detail.status)}>{detail.status_display || detail.status}</Tag>
              <span style={{ color: '#8c8c8c' }}>{detail.summary}</span>
            </div>
            {revealed ? (
              <div>
                <h4>Secret 明文（本次访问已记入审计）</h4>
                <pre style={{ background: '#f6f6f6', padding: 12, maxHeight: 260, overflow: 'auto' }}>
                  {JSON.stringify(revealed, null, 2)}
                </pre>
              </div>
            ) : null}
            <div>
              <h4>关键信息</h4>
              <pre style={{ background: '#f6f6f6', padding: 12, maxHeight: 260, overflow: 'auto' }}>
                {JSON.stringify(detail.detail, null, 2)}
              </pre>
            </div>
            <div>
              <h4>YAML 摘要（可编辑字段）</h4>
              <pre style={{ background: '#f6f6f6', padding: 12, maxHeight: 420, overflow: 'auto' }}>
                {JSON.stringify(detail.yaml_summary, null, 2)}
              </pre>
            </div>
          </Space>
        ) : null}
      </Drawer>

      <Modal title="查看 Pod 日志" open={!!logTarget} onCancel={() => setLogTarget(null)} footer={null} width={900}>
        <pre style={{ background: '#1f1f1f', color: '#d9d9d9', padding: 12, maxHeight: 560, overflow: 'auto' }}>{logs}</pre>
      </Modal>

      <PodTerminal target={podTarget} onClose={() => setPodTarget(null)} />

      <Modal title="调整副本数" open={!!scaleTarget} onCancel={() => setScaleTarget(null)}
        onOk={() => {
          if (!scaleTarget) return
          void run(() => resourceApi.action('scale', {
            cluster, kind: scaleTarget.kind, namespace: scaleTarget.namespace,
            name: scaleTarget.name, replicas,
          }))
          setScaleTarget(null)
        }}
      >
        <Space>
          <span>目标副本数</span>
          <InputNumber min={0} max={1000} value={replicas} onChange={(v) => setReplicas(Number(v ?? 0))} />
        </Space>
      </Modal>
    </Card>
  )
}
