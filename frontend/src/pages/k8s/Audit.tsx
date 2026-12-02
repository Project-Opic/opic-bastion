import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Drawer, Descriptions, Input, Select, Space, Table, Tabs, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import { governanceApi, type AuditRow } from '../../api/k8s/governance'

function download(name: string, rows: AuditRow[]) {
  if (!rows.length) return
  const keys: Array<keyof AuditRow> = ['id', 'cluster_id', 'namespace', 'action', 'resource', 'operator', 'status', 'created_at']
  const csv = [keys.join(','), ...rows.map((r) => keys.map((k) => JSON.stringify(r[k] ?? '')).join(','))].join('\n')
  const url = URL.createObjectURL(new Blob([`\ufeff${csv}`], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = name
  a.click()
  URL.revokeObjectURL(url)
}

export default function Audit() {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  const [type, setType] = useState<'operations' | 'secrets'>('operations')
  const [status, setStatus] = useState<string | undefined>()
  const [q, setQ] = useState('')
  const [rows, setRows] = useState<AuditRow[]>([])
  const [detail, setDetail] = useState<AuditRow | null>(null)

  useEffect(() => {
    void clusterApi.list({ page: 1, size: 200 }).then((r) => {
      const list = r?.list ?? []
      setClusters(list)
      const first = list.find((c) => c.status !== 'disabled')
      if (first && !cluster) setCluster(first.id)
    }).catch(() => setClusters([]))
  }, [cluster])

  const reload = useCallback(async () => {
    if (!cluster) { setRows([]); return }
    try {
      const result = await governanceApi.audits(type, { cluster, q, status })
      setRows(result.list ?? [])
    } catch { setRows([]) }
  }, [cluster, type, q, status])
  useEffect(() => { void reload() }, [reload])

  const columns: ColumnsType<AuditRow> = [
    { title: '集群', width: 180, render: (_, r) => clusters.find((c) => c.id === r.cluster_id)?.name ?? r.cluster_id },
    { title: '命名空间', dataIndex: 'namespace', width: 150,
      render: (v: string) => v && v !== '-' ? v : '—' },
    { title: '资源', width: 260, render: (_, r) => type === 'secrets' ? r.secret_name : r.resource },
    { title: '动作', dataIndex: 'action', width: 160, render: (v: string) => <Tag color="blue">{v}</Tag> },
    { title: '状态', dataIndex: 'status', width: 120, render: (v: string) => <Tag color={v === 'completed' || v === 'success' ? 'green' : 'default'}>{v}</Tag> },
    { title: '操作者', dataIndex: 'operator', width: 130 },
    { title: '时间', dataIndex: 'created_at', width: 180 },
    { title: '操作', width: 100, fixed: 'right', render: (_, r) => (
      <Button size="small" type="link" onClick={() => setDetail(r)}>详情</Button>) },
  ]

  return (
    <Card className="k8s-ux" bodyStyle={{ padding: 16 }}>
      <Space wrap style={{ marginBottom: 12 }}>
        <Select allowClear placeholder="选择集群" style={{ width: 220 }} value={cluster} onChange={setCluster}
          options={clusters.map((c) => ({ value: c.id, label: c.name }))} />
        <Select allowClear placeholder="全部状态" style={{ width: 160 }} value={status} onChange={setStatus}
          options={[{ value: 'completed', label: '已完成' }, { value: 'failed', label: '失败' }]} />
        <Input.Search allowClear placeholder="搜索资源 / 动作" style={{ width: 230 }}
          value={q} onChange={(e) => setQ(e.target.value)} onSearch={() => void reload()} />
        <Button type="primary" onClick={() => void reload()}>查询</Button>
        <Button onClick={() => download(`k8s-audit-${type}.csv`, rows)}>导出</Button>
      </Space>
      <Tabs activeKey={type} onChange={(k) => setType(k as 'operations' | 'secrets')} items={[
        { key: 'operations', label: '操作审计' }, { key: 'secrets', label: 'Secret 访问' },
      ]} />
      <Table rowKey="id" size="small" dataSource={rows} columns={columns}
        scroll={{ x: 1400 }} pagination={{ pageSize: 20 }} />

      <Drawer title="审计详情" width={620} open={!!detail} onClose={() => setDetail(null)}>
        {detail ? <Descriptions bordered size="small" column={1}>
          <Descriptions.Item label="ID">{detail.id}</Descriptions.Item>
          <Descriptions.Item label="集群">{detail.cluster_id}</Descriptions.Item>
          <Descriptions.Item label="命名空间">{detail.namespace || '—'}</Descriptions.Item>
          <Descriptions.Item label="资源">{detail.resource || detail.secret_name}</Descriptions.Item>
          <Descriptions.Item label="动作">{detail.action}</Descriptions.Item>
          <Descriptions.Item label="操作者">{detail.operator}</Descriptions.Item>
          <Descriptions.Item label="状态">{detail.status}</Descriptions.Item>
          <Descriptions.Item label="时间">{detail.created_at}</Descriptions.Item>
          <Descriptions.Item label="详情"><pre style={{ whiteSpace: 'pre-wrap', margin: 0 }}>{detail.detail || '—'}</pre></Descriptions.Item>
        </Descriptions> : null}
      </Drawer>
    </Card>
  )
}
