import { useCallback, useEffect, useState } from 'react'
import {
  Alert, Button, Card, Input, Modal, Popconfirm, Select, Space, Table, Tag, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import { resourceApi } from '../../api/k8s/resource'
import { governanceApi, type HelmRelease } from '../../api/k8s/governance'

export default function Helm() {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  const [namespaces, setNamespaces] = useState<string[]>([])
  const [namespace, setNamespace] = useState<string | undefined>()
  const [q, setQ] = useState('')
  const [rows, setRows] = useState<HelmRelease[]>([])
  const [target, setTarget] = useState<HelmRelease | null>(null)
  const [chart, setChart] = useState('')
  const [messageApi, contextHolder] = message.useMessage()

  useEffect(() => {
    void clusterApi.list({ page: 1, size: 200 }).then((r) => {
      const list = r?.list ?? []
      setClusters(list)
      const first = list.find((c) => c.status !== 'disabled')
      if (first && !cluster) setCluster(first.id)
    }).catch(() => setClusters([]))
  }, [cluster])

  useEffect(() => {
    if (!cluster) { setNamespaces([]); return }
    void resourceApi.namespaceOptions(cluster).then((r) => setNamespaces(r.namespaces ?? [])).catch(() => setNamespaces([]))
  }, [cluster])

  const reload = useCallback(async () => {
    if (!cluster) { setRows([]); return }
    try {
      const result = await governanceApi.helm({ cluster, namespace, q })
      setRows(result.list ?? [])
    } catch { setRows([]) }
  }, [cluster, namespace, q])
  useEffect(() => { void reload() }, [reload])

  const run = async (fn: () => Promise<unknown>, ok: string) => {
    try { await fn(); messageApi.success(ok); void reload() }
    catch (e) { messageApi.error(e instanceof Error ? e.message : String(e)) }
  }

  const columns: ColumnsType<HelmRelease> = [
    { title: 'Release 名称', dataIndex: 'name', width: 200 },
    { title: '命名空间', dataIndex: 'namespace', width: 150 },
    { title: '状态', dataIndex: 'status', width: 120,
      render: (v: string) => <Tag color={v === 'deployed' ? 'green' : 'orange'}>{v || '—'}</Tag> },
    { title: 'Chart', dataIndex: 'chart_display', width: 220 },
    { title: 'Revision', dataIndex: 'revision', width: 90 },
    { title: 'App 版本', dataIndex: 'app_version', width: 120 },
    { title: '更新时间', dataIndex: 'updated_at', width: 180 },
    { title: '描述', dataIndex: 'description', ellipsis: true },
    { title: '操作', width: 140, fixed: 'right', render: (_, row) => (
      <Space size={2}>
        <Button size="small" type="link" onClick={() => { setTarget(row); setChart(row.chart_display) }}>更新</Button>
        <Popconfirm title={`确认卸载 ${row.name}？`} onConfirm={() => void run(() =>
          governanceApi.helmAction('uninstall', { cluster, namespace: row.namespace, name: row.name }), '已卸载')}>
          <Button size="small" type="link" danger>卸载</Button>
        </Popconfirm>
      </Space>) },
  ]

  return (
    <Card bodyStyle={{ padding: 16 }}>
      {contextHolder}
      <Space wrap style={{ marginBottom: 12 }}>
        <Select allowClear placeholder="选择集群" style={{ width: 220 }} value={cluster} onChange={setCluster}
          options={clusters.map((c) => ({ value: c.id, label: c.name }))} />
        <Select allowClear placeholder="全部命名空间" style={{ width: 190 }} value={namespace} onChange={setNamespace}
          options={namespaces.map((n) => ({ value: n, label: n }))} />
        <Input.Search allowClear placeholder="搜索 Release" style={{ width: 220 }}
          value={q} onChange={(e) => setQ(e.target.value)} onSearch={() => void reload()} />
        <Button type="primary" onClick={() => void reload()}>查询</Button>
      </Space>
      {!cluster ? <Alert type="info" showIcon style={{ marginBottom: 12 }} message="请先接入并启用一个 K8s 集群" /> : null}
      <Table rowKey={(r) => `${r.namespace}/${r.name}`} size="small" dataSource={rows}
        columns={columns} scroll={{ x: 1500 }} pagination={{ pageSize: 20 }} />

      <Modal title="更新 Helm Release" open={!!target} onCancel={() => setTarget(null)}
        onOk={() => void run(async () => {
          if (!target) return
          await governanceApi.helmAction('update', { cluster, namespace: target.namespace, name: target.name, chart })
        }, '已提交更新')}>
        <Space direction="vertical" style={{ width: '100%' }}>
          <span>Chart / 版本：{target?.chart_display}</span>
          <Input value={chart} onChange={(e) => setChart(e.target.value)} placeholder="chart 引用或版本" />
        </Space>
      </Modal>
    </Card>
  )
}
