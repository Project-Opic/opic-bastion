import { useCallback, useEffect, useState } from 'react'
import { Button, Form, Input, Modal, Space, Table, Tag, message } from 'antd'
import {
  DeleteOutlined, EditOutlined, EyeOutlined, FileTextOutlined, InfoOutlined, KeyOutlined,
  PlusOutlined, PoweroffOutlined, ReloadOutlined, SearchOutlined, ApiOutlined,
} from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import { useNavigate } from 'react-router-dom'
import { clusterApi, type CertificateSummary, type ClusterBody, type ClusterSummary, type K8sCluster } from '../../api/k8s/cluster'
import K8sActionMenu, { type K8sActionItem } from '../../components/k8s/K8sActionMenu'
import '../../styles/k8s-ux.css'

const statusColor: Record<string, string> = {
  available: 'green', configured: 'blue', deploying: 'processing',
  unconfigured: 'default', unavailable: 'red', disabled: 'default', destroyed: 'default',
}

export default function ClusterList() {
  const [rows, setRows] = useState<K8sCluster[]>([])
  const [summary, setSummary] = useState<ClusterSummary | null>(null)
  const [certs, setCerts] = useState<Record<number, CertificateSummary>>({})
  const [q, setQ] = useState('')
  const [loading, setLoading] = useState(false)
  const [editing, setEditing] = useState<K8sCluster | null>(null)
  const [open, setOpen] = useState(false)
  const [form] = Form.useForm<ClusterBody>()
  const [messageApi, contextHolder] = message.useMessage()
  const navigate = useNavigate()

  const reload = useCallback(async () => {
    setLoading(true)
    try {
      const [list, stats, certificateResult] = await Promise.all([
        clusterApi.list({ page: 1, size: 200, q }), clusterApi.summary({ q }), clusterApi.certificates(),
      ])
      setRows(list.list)
      setSummary(stats)
      setCerts(Object.fromEntries(certificateResult.items.map((item) => [item.cluster_id, item])))
    } finally {
      setLoading(false)
    }
  }, [q])

  useEffect(() => { void reload() }, [reload])

  const run = async (action: () => Promise<unknown>, ok = '操作成功') => {
    try {
      await action()
      messageApi.success(ok)
      void reload()
    } catch (error) {
      messageApi.error(error instanceof Error ? error.message : String(error))
    }
  }

  const openEdit = (row?: K8sCluster) => {
    form.resetFields()
    setEditing(row ?? null)
    if (row) form.setFieldsValue({ name: row.name, api_server: row.api_server, remark: row.remark })
    setOpen(true)
  }

  const submit = async () => {
    const values = await form.validateFields()
    await run(() => editing ? clusterApi.update(editing.id, values) : clusterApi.create(values), editing ? '已更新' : '已接入集群')
    setOpen(false)
  }

  const reveal = async (row: K8sCluster) => {
    try {
      const { kubeconfig } = await clusterApi.reveal(row.id)
      Modal.info({ title: `${row.name} 的 KubeConfig`, width: 720, content: <pre style={{ maxHeight: 420, overflow: 'auto' }}>{kubeconfig}</pre> })
    } catch (error) {
      messageApi.error(error instanceof Error ? error.message : String(error))
    }
  }

  const showDetail = (row: K8sCluster) => {
    Modal.info({ title: `${row.name} · 集群详情`, width: 720,
      content: <pre style={{ maxHeight: 460, overflow: 'auto' }}>{JSON.stringify(row, null, 2)}</pre> })
  }

  const showHistory = async (row: K8sCluster) => {
    try {
      const result = await clusterApi.healthChecks(row.id)
      Modal.info({ title: `${row.name} · 检测历史`, width: 820,
        content: <pre style={{ maxHeight: 460, overflow: 'auto' }}>{JSON.stringify(result.list ?? [], null, 2)}</pre> })
    } catch (error) {
      messageApi.error(error instanceof Error ? error.message : String(error))
    }
  }

  const moreItems = (row: K8sCluster): K8sActionItem[] => [
    { key: 'detail', label: '详情', icon: <InfoOutlined /> },
    { key: 'test', label: '连接测试', icon: <ApiOutlined /> },
    { key: 'sync', label: '同步', icon: <ReloadOutlined /> },
    { key: 'history', label: '检测历史', icon: <FileTextOutlined /> },
    { key: 'cert', label: '证书', icon: <EyeOutlined /> },
    { key: 'kubeconfig', label: '查看凭据', icon: <KeyOutlined /> },
    { key: 'edit', label: '编辑', icon: <EditOutlined /> },
    { key: 'status', label: row.status === 'disabled' ? '启用' : '禁用', icon: <PoweroffOutlined /> },
    { key: 'delete', label: '删除', icon: <DeleteOutlined />, danger: true },
  ]

  const onMore = async (key: string, row: K8sCluster) => {
    if (key === 'detail') return showDetail(row)
    if (key === 'test') return void run(() => clusterApi.test(row.id), '检测完成')
    if (key === 'sync') return void run(() => clusterApi.sync(row.id), '同步完成')
    if (key === 'history') return void showHistory(row)
    if (key === 'cert') {
      const cert = certs[row.id]
      return Modal.info({ title: `${row.name} · 证书`, width: 720,
        content: <pre style={{ maxHeight: 420, overflow: 'auto' }}>{JSON.stringify(cert ?? { message: '无证书信息' }, null, 2)}</pre> })
    }
    if (key === 'kubeconfig') return void reveal(row)
    if (key === 'edit') return openEdit(row)
    if (key === 'status') return void run(() => clusterApi.setStatus(row.id, row.status === 'disabled' ? 'configured' : 'disabled'), '状态已更新')
    if (key === 'delete') return void run(() => clusterApi.remove(row.id), '已删除')
  }

  const columns: ColumnsType<K8sCluster> = [
    { title: '集群名称', dataIndex: 'name', key: 'name', sorter: (a, b) => a.name.localeCompare(b.name) },
    { title: '来源', dataIndex: 'origin_display', key: 'origin' },
    { title: 'API Server', dataIndex: 'api_server', key: 'api_server', ellipsis: true },
    { title: '状态', dataIndex: 'status', key: 'status', render: (v: string, row) => <Tag color={statusColor[v]}>{row.status_display}</Tag> },
    { title: '版本 / 节点', key: 'version', render: (_: unknown, row) => `${row.kube_version || '-'} / ${row.node_count}` },
    {
      title: '证书', key: 'cert', render: (_: unknown, row) => {
        const cert = certs[row.id]
        return cert ? <Tag color={cert.status === 'unknown' ? 'default' : cert.status === 'expired' || cert.status === 'danger' ? 'red' : 'green'}>{cert.days_left === null ? cert.status : `${cert.status} ${cert.days_left}天`}</Tag> : '-'
      },
    },
    { title: '最近检测', dataIndex: 'last_test_message', key: 'last_test', ellipsis: true },
    {
      title: '操作', key: 'actions', width: 100, fixed: 'right',
      render: (_: unknown, row) => (
        <K8sActionMenu items={moreItems(row)} onAction={(key) => void onMore(key, row)} />
      ),
    },
  ]

  return (
    <div className="k8s-ux" style={{ padding: 24 }}>
      {contextHolder}
      <h2>集群接入</h2>
      <Space style={{ marginBottom: 16 }}>
        <Input.Search allowClear placeholder="搜索名称 / Context / API Server" value={q} onChange={(e) => setQ(e.target.value)} onSearch={() => void reload()} style={{ width: 320 }} />
        <Button type="primary" icon={<PlusOutlined />} onClick={() => openEdit()}>添加外部集群</Button>
        <Button onClick={() => navigate('/k8s/deployments')}>部署新集群</Button>
        <Button type="primary" icon={<SearchOutlined />} onClick={() => void reload()}>查询</Button>
      </Space>
      {summary && (
        <Space style={{ marginBottom: 16 }} wrap>
          <Tag>总计 {summary.total}</Tag><Tag color="green">可用 {summary.available}</Tag>
          <Tag color="blue">已配置 {summary.configured}</Tag><Tag color="processing">部署中 {summary.deploying}</Tag>
          <Tag color="red">不可用 {summary.unavailable}</Tag><Tag>凭据 {summary.credential_count}</Tag>
          <Tag>节点 {summary.node_count}</Tag>
        </Space>
      )}
      <Table rowKey="id" columns={columns} dataSource={rows} loading={loading} pagination={{ pageSize: 10 }} scroll={{ x: 1200 }} />
      <Modal title={editing ? `编辑 ${editing.name}` : '接入集群'} open={open} onCancel={() => setOpen(false)} onOk={() => void submit()} destroyOnClose>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="集群名称" rules={[{ required: true, message: '请输入集群名称' }]}><Input /></Form.Item>
          <Form.Item name="api_server" label="公网 API Server"><Input placeholder="https://127.0.0.1:6443，留空则从 KubeConfig 读取" /></Form.Item>
          <Form.Item name="internal_api_server" label="内网 API Server"><Input /></Form.Item>
          <Form.Item name="status" label="状态"><Input placeholder="已配置 / 已禁用（由连接测试与操作更新）" disabled /></Form.Item>
          <Form.Item name="kubeconfig" label="KubeConfig"><Input.TextArea rows={8} placeholder="粘贴完整 kubeconfig（明文只用于本次提交，落库前加密）" /></Form.Item>
          <Form.Item name="remark" label="备注"><Input.TextArea rows={2} /></Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
