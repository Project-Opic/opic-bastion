import { useEffect, useState } from 'react'
import { Alert, Card, Col, Progress, Row, Select, Space, Statistic, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type CertificateSummary, type K8sCluster } from '../../api/k8s/cluster'
import { governanceApi, type AuditRow, type K8sDashboard } from '../../api/k8s/governance'

const colorOf = (status: string): string => {
  if (status === 'ok') return 'green'
  if (status === 'warning') return 'orange'
  if (status === 'danger' || status === 'expired') return 'red'
  return 'default'
}

export default function Dashboard() {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  const [summary, setSummary] = useState<Awaited<ReturnType<typeof clusterApi.summary>> | null>(null)
  const [data, setData] = useState<K8sDashboard | null>(null)
  const [certificates, setCertificates] = useState<CertificateSummary[]>([])
  const [audits, setAudits] = useState<AuditRow[]>([])
  const [error, setError] = useState('')

  useEffect(() => {
    void clusterApi.list({ page: 1, size: 200 }).then((r) => {
      const list = r?.list ?? []
      setClusters(list)
      const first = list.find((item) => item.status !== 'disabled')
      if (first && !cluster) setCluster(first.id)
    }).catch(() => setClusters([]))
  }, [cluster])

  useEffect(() => {
    setError('')
    void clusterApi.summary().then(setSummary).catch(() => setSummary(null))
    void clusterApi.certificates().then((r) => setCertificates(r.items ?? [])).catch(() => setCertificates([]))
    void governanceApi.audits('operations', { page: 1, size: 200 }).then((r) => setAudits(r.list ?? [])).catch(() => setAudits([]))
    if (!cluster) { setData(null); return }
    void governanceApi.dashboard(cluster).then(setData).catch((e: Error) => {
      setData(null)
      setError(e.message)
      void message.error(e.message)
    })
  }, [cluster])

  const certColumns: ColumnsType<CertificateSummary> = [
    { title: '集群', dataIndex: 'cluster_name', width: 220 },
    { title: '证书状态', dataIndex: 'status', width: 130,
      render: (v: string, row) => <Tag color={colorOf(v)}>{row.message || v}</Tag> },
    { title: '最近到期', dataIndex: ['next', 'label'], width: 180,
      render: (_: unknown, row) => row.next?.label || '—' },
    { title: '到期时间', width: 180, render: (_, row) => row.next?.not_after || '—' },
    { title: '剩余天数', width: 110, render: (_, row) => row.days_left === null ? '—' : `${row.days_left} 天` },
  ]

  const cards: Array<[string, number | string, string]> = [
    ['接入集群', summary?.total ?? 0, `${summary?.available ?? 0} 个可用`],
    ['节点规模', summary?.node_count ?? 0, '来自最近同步'],
    ['命名空间', data?.namespace_count ?? 0, '跨当前集群'],
    ['Pod', data?.pod_count ?? 0, `${data?.abnormal_pod_count ?? 0} 个异常`],
    ['工作负载', data?.workload_count ?? 0, 'Deployment / Job'],
    ['Warning 事件', data?.warning_event_count ?? 0, '最近事件'],
  ]

  return (
    <Card className="k8s-ux" bodyStyle={{ padding: 16 }}>
      <Space wrap style={{ marginBottom: 12 }}>
        <Select allowClear placeholder="选择集群" style={{ width: 240 }} value={cluster}
          onChange={setCluster}
          options={clusters.map((item) => ({ value: item.id, label: item.name }))} />
      </Space>
      {error ? <Alert type="warning" showIcon style={{ marginBottom: 12 }} message={error} /> : null}
      <Row gutter={[12, 12]}>
        {cards.map(([label, value, hint]) => (
          <Col xs={12} sm={8} md={6} lg={4} key={label}>
            <Card size="small"><Statistic title={label} value={value} suffix={<span style={{ fontSize: 11, color: '#8c8c8c' }}>{hint}</span>} /></Card>
          </Col>
        ))}
      </Row>
      <Row gutter={[12, 12]} style={{ marginTop: 12 }}>
        <Col xs={24} md={8}>
          <Card size="small" title="集群运行状态">
            <Space wrap>
              <Tag color="green">可用 {summary?.available ?? 0}</Tag>
              <Tag color="red">不可用 {summary?.unavailable ?? 0}</Tag>
              <Tag>已禁用 {summary?.disabled ?? 0}</Tag>
            </Space>
          </Card>
        </Col>
        <Col xs={24} md={8}>
          <Card size="small" title="资源规模（跨全部集群）">
            <Space wrap>
              <Tag>网络 {data?.network_count ?? 0}</Tag>
              <Tag>配置 {data?.config_count ?? 0}</Tag>
              <Tag>存储 {data?.storage_count ?? 0}</Tag>
              <Tag>事件 {data?.event_count ?? 0}</Tag>
            </Space>
          </Card>
        </Col>
        <Col xs={24} md={8}>
          <Card size="small" title="运维操作趋势（最近 7 天）">
            {(() => {
              const days = Array.from({ length: 7 }, (_, i) => {
                const d = new Date()
                d.setDate(d.getDate() - (6 - i))
                return d.toISOString().slice(0, 10)
              })
              const counts = days.map((day) => audits.filter((a) => String(a.created_at).startsWith(day)).length)
              return <Space wrap>{days.map((day, i) => <Tag key={day}>{day.slice(5)}：{counts[i]}</Tag>)}</Space>
            })()}
          </Card>
        </Col>
      </Row>
      <Row gutter={[12, 12]} style={{ marginTop: 12 }}>
        <Col xs={24} md={12}>
          <Card size="small" title="Pod 状态分布">
            {data && Object.keys(data.pod_status ?? {}).length
              ? Object.entries(data.pod_status).map(([name, value]) => (
                <div key={name} style={{ marginBottom: 8 }}>
                  <Tag>{name}</Tag><Progress percent={Math.min(100, Math.round(value * 100 / Math.max(1, data.pod_count)))} size="small" style={{ width: '78%' }} /> {value}
                </div>))
              : <span style={{ color: '#bfbfbf' }}>暂无 Pod 数据</span>}
          </Card>
        </Col>
        <Col xs={24} md={12}>
          <Card size="small" title="工作负载类型">
            {data && Object.keys(data.workload_kind ?? {}).length
              ? Object.entries(data.workload_kind).map(([name, value]) => (
                <div key={name}><Tag>{name}</Tag><b>{value}</b></div>))
              : <span style={{ color: '#bfbfbf' }}>暂无工作负载数据</span>}
          </Card>
        </Col>
      </Row>
      <Card size="small" title="证书到期（30 / 90 天提醒）" style={{ marginTop: 12 }}>
        <Table rowKey="cluster_id" size="small" dataSource={certificates} columns={certColumns}
          pagination={false} scroll={{ x: 900 }} />
      </Card>
    </Card>
  )
}
