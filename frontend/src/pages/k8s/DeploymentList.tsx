import { useCallback, useEffect, useState } from 'react'
import {
  Alert, Button, Card, Drawer, Form, Input, InputNumber, Modal, Popconfirm, Select, Space,
  Steps, Table, Tabs, Tag, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { deploymentApi, type Deployment, type DeploymentBody, type StreamItem } from '../../api/k8s/deployment'
import { machineApi, type K8sMachine } from '../../api/k8s/machine'
import type { K8sCluster } from '../../api/k8s/cluster'
import { clusterApi } from '../../api/k8s/cluster'

const statusColor = (status: string): string => ({
  succeeded: 'green', running: 'processing', queued: 'blue', validating: 'blue',
  failed: 'red', cancelled: 'default', draft: 'default', rollback_required: 'orange',
}[status] ?? 'default')

const FINAL_STATUSES = new Set(['succeeded', 'failed', 'cancelled', 'rollback_required'])

export default function DeploymentList() {
  const [rows, setRows] = useState<Deployment[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [q, setQ] = useState('')
  const [status, setStatus] = useState<string | undefined>()
  const [loading, setLoading] = useState(false)
  const [taskTypes, setTaskTypes] = useState<Array<{ value: string; label: string }>>([])
  const [machines, setMachines] = useState<K8sMachine[]>([])
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [open, setOpen] = useState(false)
  const [detail, setDetail] = useState<Deployment | null>(null)
  const [dryRun, setDryRun] = useState<Record<string, unknown> | null>(null)
  const [form] = Form.useForm<DeploymentBody>()
  const [messageApi, contextHolder] = message.useMessage()

  useEffect(() => {
    void deploymentApi.options().then((r) => setTaskTypes(r.task_types ?? [])).catch(() => undefined)
    void machineApi.list({ page: 1, size: 200 }).then((r) => setMachines(r.list ?? [])).catch(() => undefined)
    void clusterApi.list({ page: 1, size: 200 }).then((r) => setClusters(r.list ?? [])).catch(() => undefined)
  }, [])

  const reload = useCallback(async () => {
    setLoading(true)
    try {
      const result = await deploymentApi.list({ page, size: 20, q, status })
      setRows(result.list ?? [])
      setTotal(result.total ?? 0)
      if (detail) {
        const latest = await deploymentApi.get(detail.id)
        setDetail(latest)
      }
    } catch { setRows([]) } finally { setLoading(false) }
  }, [page, q, status, detail])

  useEffect(() => { void reload() }, [reload])

  // 非终态任务每 3 秒刷新一次事件与日志，避免用户一直点刷新。
  const hasActive = rows.some((row) => !FINAL_STATUSES.has(row.status))
  useEffect(() => {
    if (!hasActive) return
    const timer = window.setInterval(() => void reload(), 3000)
    return () => window.clearInterval(timer)
  }, [hasActive, reload])

  const run = async (fn: () => Promise<unknown>, ok: string) => {
    try {
      await fn()
      messageApi.success(ok)
      void reload()
    } catch (e) {
      messageApi.error(e instanceof Error ? e.message : String(e))
    }
  }

  const openCreate = () => {
    form.resetFields()
    form.setFieldsValue({
      task_type: 'deploy_aio', execution_mode: 'simulated', topology_mode: 'aio',
      runtime: 'containerd', cni_plugin: 'calico', kube_proxy_mode: 'iptables',
      pod_cidr: '10.244.0.0/16', service_cidr: '10.96.0.0/12', api_server_port: 6443,
      machine_ids: [],
    })
    setOpen(true)
  }

  const columns: ColumnsType<Deployment> = [
    { title: '部署名称', dataIndex: 'name', width: 190, render: (v: string, row) => (
      <Button type="link" size="small" style={{ padding: 0, height: 'auto' }} onClick={() => void deploymentApi.get(row.id).then(setDetail)}>{v}</Button>
    ) },
    { title: '集群标识', dataIndex: 'slug', width: 180 },
    { title: '任务类型', dataIndex: 'task_type_display', width: 160 },
    {
      title: '状态', dataIndex: 'status', width: 130,
      render: (v: string, row) => <Tag color={statusColor(v)}>{row.status_display || v}</Tag>,
    },
    {
      title: '执行模式', dataIndex: 'execution_mode', width: 120,
      render: (v: string) => <Tag color={v === 'native' ? 'orange' : 'blue'}>{v === 'native' ? '真实执行' : '模拟执行'}</Tag>,
    },
    { title: '节点数', width: 90, render: (_, row) => row.nodes?.length ?? '—' },
    { title: '说明', dataIndex: 'message', ellipsis: true },
    { title: '创建时间', dataIndex: 'created_at', width: 170 },
    {
      title: '操作', width: 300, fixed: 'right',
      render: (_, row) => (
        <Space size={2} wrap>
          <Button size="small" type="link" onClick={() => void deploymentApi.get(row.id).then(setDetail)}>详情</Button>
          {row.status === 'draft' || row.status === 'failed' ? (
            <Popconfirm title="确认启动该任务？" onConfirm={() => void run(() => deploymentApi.start(row.id), '任务已入队')}>
              <Button size="small" type="link">{row.status === 'failed' ? '重新执行' : '执行'}</Button>
            </Popconfirm>
          ) : null}
          {!FINAL_STATUSES.has(row.status) ? (
            <Popconfirm title="确认取消任务？" onConfirm={() => void run(() => deploymentApi.cancel(row.id), '已取消')}>
              <Button size="small" type="link" danger>取消</Button>
            </Popconfirm>
          ) : (
            <Button size="small" type="link" onClick={() => void run(() => deploymentApi.retry(row.id), '已重新入队')}>重试</Button>
          )}
          <Button size="small" type="link" onClick={() => void run(async () => {
            const result = await deploymentApi.dryRun(row.id)
            setDryRun(result)
          }, '预演完成')}>预演</Button>
          <Popconfirm title="确认删除任务及其日志？" onConfirm={() => void run(() => deploymentApi.remove(row.id), '已删除')}>
            <Button size="small" type="link" danger>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const statusStep = (status: string): number => ({
    draft: 0, validating: 1, queued: 2, running: 3,
    succeeded: 4, failed: 3, cancelled: 3, rollback_required: 3,
  }[status] ?? 0)

  return (
    <Card className="k8s-ux" bodyStyle={{ padding: 16 }}>
      {contextHolder}
      <Space wrap style={{ marginBottom: 12 }}>
        <Input.Search allowClear placeholder="搜索部署名称 / 标识" style={{ width: 260 }}
          value={q} onChange={(e) => { setQ(e.target.value); setPage(1) }} onSearch={() => void reload()} />
        <Select allowClear placeholder="状态" style={{ width: 150 }} value={status}
          onChange={(v) => { setStatus(v); setPage(1) }}
          options={['draft', 'validating', 'queued', 'running', 'succeeded', 'failed', 'cancelled']
            .map((v) => ({ value: v, label: v }))} />
        <Button onClick={() => void reload()} loading={loading}>刷新</Button>
        <Button type="primary" onClick={openCreate}>新建部署</Button>
      </Space>
      <Alert type="info" showIcon style={{ marginBottom: 12 }}
        message="模拟执行仅验证预检、配置编译与状态流转，不会操作真实机器；选择真实执行前请确认 KUBEASZ_ROOT 已配置。" />
      <Table rowKey="id" size="small" dataSource={rows} columns={columns} loading={loading}
        scroll={{ x: 1400 }} pagination={{
          current: page, pageSize: 20, total, onChange: setPage, showTotal: (t) => `共 ${t} 条`,
        }} />

      <Modal title="新建部署任务" open={open} width={760} onCancel={() => setOpen(false)}
        onOk={() => void run(async () => {
          const values = await form.validateFields()
          await deploymentApi.create(values)
          setOpen(false)
        }, '任务已创建')}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="部署名称" rules={[{ required: true, message: '请填写部署名称' }]}>
            <Input placeholder="例：生产集群-01" />
          </Form.Item>
          <Form.Item name="task_type" label="任务类型" rules={[{ required: true }]}>
            <Select options={taskTypes} />
          </Form.Item>
          <Form.Item name="machine_ids" label="部署节点（来自机器台账）" rules={[{ required: true, message: '请选择节点' }]}>
            <Select mode="multiple" showSearch optionFilterProp="label"
              options={machines.map((m) => ({
                value: m.id,
                label: `${m.name} (${m.ip_address}) — ${m.role_display}`,
              }))} />
          </Form.Item>
          <Form.Item name="execution_mode" label="执行模式" rules={[{ required: true }]}>
            <Select options={[{ value: 'simulated', label: '模拟执行（推荐先验证）' }, { value: 'native', label: '真实执行' }]} />
          </Form.Item>
          <Form.Item name="cluster_id" label="目标集群（扩容 / 升级 / 清理时选择）">
            <Select allowClear options={clusters.map((c) => ({ value: c.id, label: c.name }))} />
          </Form.Item>
          <Form.Item name="kubernetes_version" label="Kubernetes 版本" rules={[{ required: true, message: '请选择版本' }]}>
            <Input placeholder="v1.36.0" />
          </Form.Item>
          <Form.Item name="kubeasz_version" label="kubeasz 版本"><Input placeholder="3.7.0" /></Form.Item>
          <Form.Item name="pod_cidr" label="Pod CIDR"><Input /></Form.Item>
          <Form.Item name="service_cidr" label="Service CIDR"><Input /></Form.Item>
          <Form.Item name="api_server_port" label="ApiServer 端口"><InputNumber min={1024} max={65535} /></Form.Item>
          <Form.Item name="cni_plugin" label="网络插件">
            <Select options={[{ value: 'calico', label: 'Calico' }, { value: 'flannel', label: 'Flannel' }]} />
          </Form.Item>
          <Form.Item name="kube_proxy_mode" label="kube-proxy 模式">
            <Select options={['iptables', 'ipvs', 'nftables'].map((v) => ({ value: v, label: v }))} />
          </Form.Item>
        </Form>
      </Modal>

      <Drawer title={detail ? `任务详情：${detail.name}` : '任务详情'} width={900}
        open={!!detail} onClose={() => setDetail(null)}>
        {detail ? (
          <Space direction="vertical" style={{ width: '100%' }} size="middle">
            <Steps size="small" current={statusStep(detail.status)}
              items={[{ title: '预检' }, { title: '入队' }, { title: '编译' }, { title: '执行' }, { title: '完成' }]} />
            <Alert type={detail.status === 'failed' ? 'error' : 'info'} showIcon message={detail.message} />
            <Tabs items={[
              {
                key: 'nodes', label: `节点（${detail.nodes?.length ?? 0}）`, children: (
                  <Table size="small" pagination={false} rowKey="id" dataSource={detail.nodes ?? []}
                    columns={[
                      { title: '名称', dataIndex: 'name' },
                      { title: '地址', dataIndex: 'ip_address' },
                      { title: '角色', dataIndex: 'roles', render: (v: string[]) => v.join(' / ') || '未分配' },
                      { title: '状态', dataIndex: 'status' },
                    ]} />
                ),
              },
              {
                key: 'events', label: '事件', children: (
                  <Table size="small" pagination={false} rowKey="id" dataSource={detail.events ?? []}
                    columns={[
                      { title: '时间', dataIndex: 'created_at', width: 180 },
                      { title: '级别', dataIndex: 'level', width: 90, render: (v: string) => <Tag color={v === 'error' ? 'red' : v === 'warn' ? 'orange' : 'blue'}>{v}</Tag> },
                      { title: '事件', dataIndex: 'event', width: 160 },
                      { title: '说明', dataIndex: 'message', ellipsis: true },
                    ]} />
                ),
              },
              {
                key: 'logs', label: '执行日志', children: (
                  <div style={{ background: '#1f1f1f', color: '#d9d9d9', padding: 12, maxHeight: 480, overflow: 'auto' }}>
                    {(detail.logs ?? []).slice().reverse().map((item: StreamItem) => (
                      <div key={item.id} style={{ fontFamily: 'monospace', fontSize: 12, color: item.level === 'error' ? '#ff7875' : item.level === 'warn' ? '#ffc069' : '#d9d9d9' }}>
                        [{item.created_at}] {item.message}
                      </div>
                    ))}
                  </div>
                ),
              },
            ]} />
          </Space>
        ) : null}
      </Drawer>

      <Modal title="部署预演结果" open={!!dryRun} onCancel={() => setDryRun(null)} footer={null} width={760}>
        <pre style={{ background: '#f6f6f6', padding: 12, maxHeight: 520, overflow: 'auto' }}>
          {JSON.stringify(dryRun, null, 2)}
        </pre>
      </Modal>
    </Card>
  )
}
