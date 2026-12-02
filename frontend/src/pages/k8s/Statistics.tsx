import { useEffect, useState } from 'react'
import { Alert, Button, Card, Col, Row, Select, Space, Table, Tag, message } from 'antd'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import { governanceApi, type K8sStatistics } from '../../api/k8s/governance'

function download(name: string, rows: Array<Record<string, unknown>>) {
  if (!rows.length) return
  const keys = Object.keys(rows[0])
  const csv = [keys.join(','), ...rows.map((r) => keys.map((k) => JSON.stringify(r[k] ?? '')).join(','))].join('\n')
  const url = URL.createObjectURL(new Blob([`\ufeff${csv}`], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = name
  a.click()
  URL.revokeObjectURL(url)
}

export default function Statistics() {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  const [data, setData] = useState<K8sStatistics | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    void clusterApi.list({ page: 1, size: 200 }).then((r) => {
      const list = r?.list ?? []
      setClusters(list)
      const first = list.find((c) => c.status !== 'disabled')
      if (first && !cluster) setCluster(first.id)
    }).catch(() => setClusters([]))
  }, [cluster])

  const load = async () => {
    if (!cluster) { setData(null); return }
    setError('')
    try { setData(await governanceApi.statistics(cluster)) }
    catch (e) { setData(null); setError(e instanceof Error ? e.message : String(e)) }
  }
  useEffect(() => { void load() }, [cluster])

  const refresh = async () => {
    if (!cluster) return
    try {
      await governanceApi.refreshSnapshot(cluster)
      void message.success('快照已刷新')
      await load()
    } catch (e) { void message.error(e instanceof Error ? e.message : String(e)) }
  }

  const distColumns = [
    { title: '名称', dataIndex: 'name' }, { title: '数量', dataIndex: 'value', width: 100 },
  ]

  return (
    <Card className="k8s-ux" bodyStyle={{ padding: 16 }}>
      <Space wrap style={{ marginBottom: 12 }}>
        <Select allowClear placeholder="选择集群" style={{ width: 240 }} value={cluster} onChange={setCluster}
          options={clusters.map((c) => ({ value: c.id, label: c.name }))} />
        <Button onClick={refresh}>刷新快照</Button>
        <Button onClick={() => void load()}>查询</Button>
        <Button type="primary" onClick={() => download('k8s-statistics.csv', [
          ...Object.entries(data?.summary ?? {}).map(([name, value]) => ({ 类别: name, 数量: value })),
          ...(data?.pod_status_distribution ?? []).map((x) => ({ 类别: `Pod:${x.name}`, 数量: x.value })),
        ])}>导出</Button>
      </Space>
      {error ? <Alert type="warning" showIcon style={{ marginBottom: 12 }} message={error} /> : null}
      {data ? (
        <Row gutter={[12, 12]}>
          <Col span={24}><Card size="small" title="资源汇总">
            <Space wrap>{Object.entries(data.summary ?? {}).map(([name, value]) => (
              <Tag key={name} color="blue">{name}：{value}</Tag>))}</Space>
          </Card></Col>
          {[
            ['Pod 状态', data.pod_status_distribution], ['工作负载类型', data.workload_kind_distribution],
            ['警告原因', data.warning_reason_distribution],
          ].map(([title, rows]) => (
            <Col xs={24} md={8} key={String(title)}><Card size="small" title={String(title)}>
              <Table rowKey="name" size="small" pagination={false} dataSource={rows as typeof data.pod_status_distribution}
                columns={distColumns} /></Card></Col>))}
          <Col xs={24} md={12}><Card size="small" title="命名空间 Pod 数">
            <Table rowKey="namespace" size="small" pagination={false} dataSource={data.namespace_stats}
              columns={[{ title: '命名空间', dataIndex: 'namespace' }, { title: 'Pod 数', dataIndex: 'pod_count', width: 100 }]} />
          </Card></Col>
          <Col xs={24} md={12}><Card size="small" title="镜像使用 Top 20">
            <Table rowKey="image" size="small" pagination={false} dataSource={data.image_usage}
              columns={[{ title: '镜像', dataIndex: 'image', ellipsis: true }, { title: '次数', dataIndex: 'count', width: 80 }]} />
          </Card></Col>
          <Col span={24}><Alert type="info" showIcon message={`统计生成时间：${data.generated_at}`} /></Col>
        </Row>
      ) : <Alert type="info" showIcon message="请选择集群以查看资源统计" />}
    </Card>
  )
}
