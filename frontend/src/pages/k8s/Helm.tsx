import { useCallback, useEffect, useState } from 'react'
import {
  Alert, Button, Card, Checkbox, Input, Modal, Select, Space, Table, Tag, message,
} from 'antd'
import { DeleteOutlined, EditOutlined, EyeOutlined, SearchOutlined } from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import { resourceApi } from '../../api/k8s/resource'
import { governanceApi, type HelmRelease } from '../../api/k8s/governance'
import K8sActionMenu, { type K8sActionItem } from '../../components/k8s/K8sActionMenu'
import '../../styles/k8s-ux.css'

const menuItems: K8sActionItem[] = [
  { key: 'detail', label: '详情', icon: <EyeOutlined /> },
  { key: 'edit', label: '编辑', icon: <EditOutlined /> },
  { key: 'delete', label: '删除', icon: <DeleteOutlined />, danger: true },
]

export default function Helm() {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  const [namespaces, setNamespaces] = useState<string[]>([])
  const [namespace, setNamespace] = useState<string | undefined>()
  const [q, setQ] = useState('')
  const [rows, setRows] = useState<HelmRelease[]>([])
  const [detail, setDetail] = useState<HelmRelease | null>(null)
  const [target, setTarget] = useState<HelmRelease | null>(null)
  const [chartRef, setChartRef] = useState('')
  const [reuseValues, setReuseValues] = useState(true)
  const [valuesYaml, setValuesYaml] = useState('')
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

  const onAction = (row: HelmRelease, key: string) => {
    if (key === 'detail') { setDetail(row); return }
    if (key === 'edit') {
      setTarget(row)
      setChartRef(row.chart_display || '')
      setReuseValues(true)
      setValuesYaml('')
      return
    }
    if (key === 'delete') Modal.confirm({
      title: '卸载 Helm Release',
      content: `确认卸载 ${row.namespace}/${row.name}？`,
      okText: '确认卸载', okButtonProps: { danger: true }, cancelText: '取消',
      onOk: () => run(() => governanceApi.helmAction('uninstall', {
        cluster, namespace: row.namespace, name: row.name,
      }), '已卸载'),
    })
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
    { title: '操作', width: 100, fixed: 'right',
      render: (_, row) => <K8sActionMenu items={menuItems} onAction={(key) => onAction(row, key)} /> },
  ]

  return (
    <div className="k8s-ux">
      {contextHolder}
      <Card bodyStyle={{ padding: 16 }} title="Helm 管理">
        <Space wrap style={{ marginBottom: 12 }}>
          <Select allowClear placeholder="选择集群" style={{ width: 220 }} value={cluster} onChange={setCluster}
            options={clusters.map((c) => ({ value: c.id, label: c.name }))} />
          <Select allowClear placeholder="全部命名空间" style={{ width: 190 }} value={namespace} onChange={setNamespace}
            options={namespaces.map((n) => ({ value: n, label: n }))} />
          <Input.Search allowClear placeholder="搜索 Release" style={{ width: 220 }}
            value={q} onChange={(e) => setQ(e.target.value)} onSearch={() => void reload()} />
          <Button type="primary" icon={<SearchOutlined />} onClick={() => void reload()}>查询</Button>
        </Space>
        {!cluster ? <Alert type="info" showIcon style={{ marginBottom: 12 }} message="请先接入并启用一个 K8s 集群" /> : null}
        <Table rowKey={(r) => `${r.namespace}/${r.name}`} size="small" dataSource={rows}
          columns={columns} scroll={{ x: 1500 }} pagination={{ pageSize: 10 }} />
      </Card>

      <Modal title={detail ? `${detail.namespace}/${detail.name}` : 'Helm Release 详情'}
        open={!!detail} onCancel={() => setDetail(null)} footer={null} width={920}>
        {detail ? <>
          <div className="k8s-detail-grid">
            <div><span>Release</span><strong>{detail.name}</strong></div>
            <div><span>命名空间</span><strong>{detail.namespace}</strong></div>
            <div><span>状态</span><strong>{detail.status}</strong></div>
            <div><span>Revision</span><strong>{detail.revision}</strong></div>
            <div><span>Chart</span><strong>{detail.chart_display}</strong></div>
            <div><span>App 版本</span><strong>{detail.app_version}</strong></div>
            <div><span>Secret</span><strong>{detail.secret_name}</strong></div>
            <div><span>更新时间</span><strong>{detail.updated_at}</strong></div>
          </div>
          <div className="k8s-detail-section"><h4>描述</h4><p>{detail.description || '-'}</p></div>
        </> : null}
      </Modal>

      <Modal title="编辑 Helm Release" open={!!target} onCancel={() => setTarget(null)} okText="保存"
        onOk={() => void run(async () => {
          if (!target) return
          await governanceApi.helmAction('update', {
            cluster, namespace: target.namespace, name: target.name,
            chart_ref: chartRef, reuse_values: reuseValues, values_yaml: valuesYaml,
          })
          setTarget(null)
        }, '已保存')} width={820}>
        <Space direction="vertical" style={{ width: '100%' }}>
          <span>Release 名称：{target?.name}　命名空间：{target?.namespace}</span>
          <span style={{ fontSize: 12, color: '#64748b' }}>Chart 引用</span>
          <Input value={chartRef} onChange={(e) => setChartRef(e.target.value)}
            placeholder="例如 bitnami/nginx、oci://registry/repo/chart 或本地 chart 路径" />
          <Checkbox checked={reuseValues} onChange={(e) => setReuseValues(e.target.checked)}>复用现有 Values</Checkbox>
          <span style={{ fontSize: 12, color: '#64748b' }}>Values YAML</span>
          <Input.TextArea rows={10} value={valuesYaml} onChange={(e) => setValuesYaml(e.target.value)} />
        </Space>
      </Modal>
    </div>
  )
}
