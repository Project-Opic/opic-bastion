import { useCallback, useEffect, useState } from 'react'
import {
  Alert, Button, Card, Col, Form, Input, Modal, Popconfirm, Progress, Row, Select, Space,
  Statistic, Table, Tabs, Tag, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import {
  governanceApi,
  type AuditRow, type HelmRelease, type HostUsageRow, type K8sDashboard,
  type K8sStatistics, type NamespacePolicy, type PolicyBody,
} from '../../api/k8s/governance'

type TabKey = 'dashboard' | 'statistics' | 'hosts' | 'policies' | 'helm' | 'audits'

const pctColor = (v: number | null): string => {
  if (v === null) return '#bfbfbf'
  if (v >= 90) return '#cf1322'
  if (v >= 80) return '#d46b08'
  return '#1677ff'
}

/** 没采到显示「—」，与后端 nil 语义一致；绝不把 nil 画成 0%。 */
function PercentCell({ value }: { value: number | null }) {
  if (value === null) return <span style={{ color: '#bfbfbf' }}>—</span>
  return <Progress percent={Math.round(value)} size="small" strokeColor={pctColor(value)} style={{ width: 110 }} />
}

export default function Governance() {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  const [tab, setTab] = useState<TabKey>('dashboard')
  const [dashboard, setDashboard] = useState<K8sDashboard | null>(null)
  const [stats, setStats] = useState<K8sStatistics | null>(null)
  const [hosts, setHosts] = useState<HostUsageRow[]>([])
  const [metricsAvailable, setMetricsAvailable] = useState(true)
  const [policies, setPolicies] = useState<NamespacePolicy[]>([])
  const [helms, setHelms] = useState<HelmRelease[]>([])
  const [audits, setAudits] = useState<AuditRow[]>([])
  const [auditType, setAuditType] = useState<'operations' | 'secrets'>('operations')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const [policyOpen, setPolicyOpen] = useState(false)
  const [editingPolicy, setEditingPolicy] = useState<NamespacePolicy | null>(null)
  const [helmTarget, setHelmTarget] = useState<HelmRelease | null>(null)
  const [chartRef, setChartRef] = useState('')
  const [form] = Form.useForm<PolicyBody>()
  const [messageApi, contextHolder] = message.useMessage()

  useEffect(() => {
    void clusterApi.list({ page: 1, size: 200 }).then((result) => {
      const list = result?.list ?? []
      setClusters(list)
      const first = list.find((item) => item.status !== 'disabled')
      if (first && !cluster) setCluster(first.id)
    }).catch(() => setClusters([]))
  }, [cluster])

  const reload = useCallback(async () => {
    if (!cluster) { setError('请先接入并启用一个 K8s 集群'); return }
    setLoading(true)
    setError('')
    try {
      if (tab === 'dashboard') setDashboard(await governanceApi.dashboard(cluster))
      if (tab === 'statistics') setStats(await governanceApi.statistics(cluster))
      if (tab === 'hosts') {
        const result = await governanceApi.hostUsage(cluster)
        setHosts(result.items ?? [])
        setMetricsAvailable(result.metrics_available)
      }
      if (tab === 'policies') {
        const result = await governanceApi.policies({ cluster, page: 1, size: 100 })
        setPolicies(result.list ?? [])
      }
      if (tab === 'helm') {
        const result = await governanceApi.helm({ cluster })
        setHelms(result.list ?? [])
      }
      if (tab === 'audits') {
        const result = await governanceApi.audits(auditType, { cluster })
        setAudits(result.list ?? [])
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }, [cluster, tab, auditType])

  useEffect(() => { void reload() }, [reload])

  const run = async (fn: () => Promise<unknown>, ok: string) => {
    try {
      await fn()
      messageApi.success(ok)
      void reload()
    } catch (e) {
      messageApi.error(e instanceof Error ? e.message : String(e))
    }
  }

  const policyColumns: ColumnsType<NamespacePolicy> = [
    { title: '策略名称', dataIndex: 'name', width: 180 },
    { title: '命名空间', dataIndex: 'namespace', width: 160, render: (v: string) => v || '*' },
    { title: '用户', dataIndex: 'users', width: 200, render: (v: string[]) => v.length ? v.join(', ') : '全部' },
    {
      title: '权限范围', dataIndex: 'permissions', width: 220,
      render: (v: string[]) => v.length ? v.map((p) => <Tag key={p} color="blue">{p}</Tag>) : <Tag>read</Tag>,
    },
    { title: '状态', dataIndex: 'status', width: 100, render: (v: string) => <Tag color={v === 'active' ? 'green' : 'default'}>{v}</Tag> },
    { title: '备注', dataIndex: 'remark', ellipsis: true },
    {
      title: '操作', width: 130,
      render: (_, row) => (
        <Space>
          <Button size="small" type="link" onClick={() => {
            setEditingPolicy(row)
            form.setFieldsValue({
              name: row.name, cluster_id: row.cluster_id, namespace: row.namespace,
              users: row.users, permissions: row.permissions, status: row.status, remark: row.remark,
            })
            setPolicyOpen(true)
          }}>编辑</Button>
          <Popconfirm title="确认删除该策略？" onConfirm={() => void run(() => governanceApi.deletePolicy(row.id), '已删除')}>
            <Button size="small" type="link" danger>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const hostColumns: ColumnsType<HostUsageRow> = [
    { title: '节点', dataIndex: 'name', width: 200 },
    { title: 'InternalIP', dataIndex: 'internal_ip', width: 150 },
    {
      title: '状态', dataIndex: 'status', width: 110,
      render: (v: string) => <Tag color={v === 'Ready' ? 'green' : 'red'}>{v}</Tag>,
    },
    { title: 'kubelet', dataIndex: 'kubelet_version', width: 130 },
    { title: 'CPU 容量', dataIndex: 'cpu_capacity', width: 110 },
    { title: '内存容量', dataIndex: 'memory_capacity', width: 130 },
    { title: 'CPU 使用', dataIndex: 'cpu_percent', width: 150, render: (v: number | null) => <PercentCell value={v} /> },
    { title: '内存使用', dataIndex: 'memory_percent', width: 150, render: (v: number | null) => <PercentCell value={v} /> },
  ]

  const helmColumns: ColumnsType<HelmRelease> = [
    { title: 'Release', dataIndex: 'name', width: 200 },
    { title: '命名空间', dataIndex: 'namespace', width: 150 },
    { title: 'Chart', dataIndex: 'chart_display', width: 220 },
    { title: 'Revision', dataIndex: 'revision', width: 90 },
    {
      title: '状态', dataIndex: 'status', width: 120,
      render: (v: string) => <Tag color={v === 'deployed' ? 'green' : 'orange'}>{v || '—'}</Tag>,
    },
    { title: '更新时间', dataIndex: 'updated_at', width: 180 },
    { title: '说明', dataIndex: 'description', ellipsis: true },
    {
      title: '操作', width: 140,
      render: (_, row) => (
        <Space>
          <Button size="small" type="link" onClick={() => { setHelmTarget(row); setChartRef(row.chart_display) }}>更新</Button>
          <Popconfirm title={`确认卸载 ${row.name}？`} onConfirm={() => void run(
            () => governanceApi.helmAction('uninstall', { cluster, namespace: row.namespace, name: row.name }),
            '已卸载')}>
            <Button size="small" type="link" danger>卸载</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const auditColumns: ColumnsType<AuditRow> = [
    { title: '时间', dataIndex: 'created_at', width: 180 },
    { title: '动作', dataIndex: 'action', width: 180, render: (v: string) => <Tag color="blue">{v}</Tag> },
    { title: '资源', dataIndex: auditType === 'secrets' ? 'secret_name' : 'resource', width: 260 },
    ...(auditType === 'secrets' ? [{ title: '命名空间', dataIndex: 'namespace' as const, width: 140 }] : []),
    { title: '操作人', dataIndex: 'operator', width: 120 },
    { title: '结果', dataIndex: 'status', width: 100, render: (v: string) => <Tag>{v}</Tag> },
  ]

  const renderDistribution = (title: string, data?: Array<{ name: string; value: number }>) => (
    <Col xs={24} sm={12} md={8} key={title}>
      <Card size="small" title={title}>
        {data?.length ? data.map((item) => (
          <Space key={item.name} style={{ marginRight: 16, marginBottom: 8 }}>
            <Tag>{item.name}</Tag><b>{item.value}</b>
          </Space>
        )) : <span style={{ color: '#bfbfbf' }}>暂无数据</span>}
      </Card>
    </Col>
  )

  return (
    <Card className="k8s-ux" bodyStyle={{ padding: 16 }}>
      {contextHolder}
      <Space wrap style={{ marginBottom: 12 }}>
        <Select
          allowClear placeholder="选择集群" style={{ width: 220 }} value={cluster}
          onChange={(v) => setCluster(v)}
          options={clusters.map((item) => ({ value: item.id, label: item.name }))}
        />
        <Button onClick={() => void reload()} loading={loading}>刷新</Button>
      </Space>
      {error ? <Alert type="warning" showIcon message={error} style={{ marginBottom: 12 }} /> : null}
      <Tabs activeKey={tab} onChange={(key) => setTab(key as TabKey)} items={[
        {
          key: 'dashboard', label: '总览大盘', children: dashboard ? (
            <Row gutter={[12, 12]}>
              {[
                ['命名空间', dashboard.namespace_count], ['Pod', dashboard.pod_count],
                ['工作负载', dashboard.workload_count], ['网络', dashboard.network_count],
                ['配置', dashboard.config_count], ['存储', dashboard.storage_count],
                ['异常 Pod', dashboard.abnormal_pod_count], ['警告事件', dashboard.warning_event_count],
              ].map(([label, value]) => (
                <Col xs={12} sm={8} md={6} lg={4} key={String(label)}>
                  <Card size="small"><Statistic title={String(label)} value={Number(value)} /></Card>
                </Col>
              ))}
              {renderDistribution('Pod 状态分布', Object.entries(dashboard.pod_status).map(([name, value]) => ({ name, value })))}
              {renderDistribution('工作负载类型', Object.entries(dashboard.workload_kind).map(([name, value]) => ({ name, value })))}
            </Row>
          ) : null,
        },
        {
          key: 'statistics', label: '资源统计', children: stats ? (
            <Space direction="vertical" style={{ width: '100%' }}>
              <Alert type="info" showIcon message={`统计生成时间：${stats.generated_at}`} />
              <Row gutter={[12, 12]}>
                {renderDistribution('Pod 状态', stats.pod_status_distribution)}
                {renderDistribution('工作负载类型', stats.workload_kind_distribution)}
                {renderDistribution('警告原因', stats.warning_reason_distribution)}
                <Col xs={24} md={12}>
                  <Card size="small" title="命名空间 Pod 数">
                    <Table size="small" pagination={false} rowKey="namespace" dataSource={stats.namespace_stats}
                      columns={[
                        { title: '命名空间', dataIndex: 'namespace' },
                        { title: 'Pod 数', dataIndex: 'pod_count', width: 100 },
                      ]} />
                  </Card>
                </Col>
                <Col xs={24} md={12}>
                  <Card size="small" title="镜像使用 Top 20">
                    <Table size="small" pagination={false} rowKey="image" dataSource={stats.image_usage}
                      columns={[
                        { title: '镜像', dataIndex: 'image', ellipsis: true },
                        { title: '次数', dataIndex: 'count', width: 80 },
                      ]} />
                  </Card>
                </Col>
              </Row>
            </Space>
          ) : null,
        },
        {
          key: 'hosts', label: '主机水位', children: (
            <>
              {!metricsAvailable ? (
                <Alert type="warning" showIcon style={{ marginBottom: 12 }}
                  message="当前集群未部署 metrics-server，CPU / 内存使用率显示为「—」" />
              ) : null}
              <Table rowKey="name" size="small" dataSource={hosts} columns={hostColumns} loading={loading}
                scroll={{ x: 1200 }} pagination={{ pageSize: 20 }} />
            </>
          ),
        },
        {
          key: 'policies', label: '命名空间授权', children: (
            <>
              <Button type="primary" style={{ marginBottom: 12 }} onClick={() => {
                setEditingPolicy(null)
                form.resetFields()
                form.setFieldsValue({ cluster_id: cluster, status: 'active', users: [], permissions: [] })
                setPolicyOpen(true)
              }}>新增策略</Button>
              <Table rowKey="id" size="small" dataSource={policies} columns={policyColumns}
                pagination={{ pageSize: 20 }} />
            </>
          ),
        },
        {
          key: 'helm', label: 'Helm 发布', children: (
            <Table rowKey={(row) => `${row.namespace}/${row.name}`} size="small" dataSource={helms}
              columns={helmColumns} scroll={{ x: 1200 }} pagination={{ pageSize: 20 }} />
          ),
        },
        {
          key: 'audits', label: '审计日志', children: (
            <>
              <Select value={auditType} onChange={setAuditType} style={{ width: 180, marginBottom: 12 }}
                options={[
                  { value: 'operations', label: '操作审计' },
                  { value: 'secrets', label: 'Secret 访问审计' },
                ]} />
              <Table rowKey="id" size="small" dataSource={audits} columns={auditColumns}
                pagination={{ pageSize: 20 }} scroll={{ x: 1000 }} />
            </>
          ),
        },
      ]} />

      <Modal title={editingPolicy ? '编辑命名空间策略' : '新增命名空间策略'}
        open={policyOpen} onCancel={() => setPolicyOpen(false)}
        onOk={() => void run(async () => {
          const values = await form.validateFields()
          if (editingPolicy) await governanceApi.updatePolicy(editingPolicy.id, values)
          else await governanceApi.createPolicy(values)
          setPolicyOpen(false)
        }, '策略已保存')}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="策略名称" rules={[{ required: true, message: '请填写策略名称' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="cluster_id" label="集群" rules={[{ required: true, message: '请选择集群' }]}>
            <Select options={clusters.map((item) => ({ value: item.id, label: item.name }))} />
          </Form.Item>
          <Form.Item name="namespace" label="命名空间（留空或 * 表示全部）"><Input /></Form.Item>
          <Form.Item name="users" label="授权用户"><Select mode="tags" placeholder="输入用户名后回车" /></Form.Item>
          <Form.Item name="permissions" label="权限范围"><Select mode="multiple" options={[
            { value: 'read', label: 'read' }, { value: 'write', label: 'write' }, { value: 'admin', label: 'admin' },
          ]} /></Form.Item>
          <Form.Item name="status" label="状态">
            <Select options={[{ value: 'active', label: '启用' }, { value: 'disabled', label: '停用' }]} />
          </Form.Item>
          <Form.Item name="remark" label="备注"><Input.TextArea rows={2} /></Form.Item>
        </Form>
      </Modal>

      <Modal title={`更新 Helm Release：${helmTarget?.name ?? ''}`}
        open={!!helmTarget} onCancel={() => setHelmTarget(null)}
        onOk={() => void run(async () => {
          if (!helmTarget) return
          await governanceApi.helmAction('update', {
            cluster, namespace: helmTarget.namespace, name: helmTarget.name, chart_ref: chartRef,
          })
          setHelmTarget(null)
        }, 'Helm Release 已更新')}
      >
        <Form layout="vertical">
          <Form.Item label="Chart 引用（仓库/chart 或本地路径）"><Input value={chartRef} onChange={(e) => setChartRef(e.target.value)} /></Form.Item>
        </Form>
      </Modal>
    </Card>
  )
}
