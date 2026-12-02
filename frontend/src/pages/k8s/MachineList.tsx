import { useCallback, useEffect, useState } from 'react'
import {
  Button, Card, Col, Form, Input, InputNumber, Modal, Progress, Row, Select, Space,
  Statistic, Table, Tag, Tooltip, message,
} from 'antd'
import {
  DeleteOutlined, EditOutlined, PlusOutlined, SearchOutlined, CodeOutlined, ApiOutlined,
} from '@ant-design/icons'
import type { ColumnsType } from 'antd/es/table'
import K8sActionMenu, { type K8sActionItem } from '../../components/k8s/K8sActionMenu'
import '../../styles/k8s-ux.css'
import {
  MACHINE_ROLE_OPTIONS, machineApi,
  type K8sMachine, type MachineBody, type MachineSummary, type MachineUsageItem,
} from '../../api/k8s/machine'
import MachineTerminal from './MachineTerminal'

const statusColor: Record<string, string> = {
  available: 'green', unavailable: 'red', unknown: 'default', disabled: 'default',
}

function levelColor(value: number | null): string {
  if (value === null) return '#bfbfbf'
  if (value >= 90) return '#cf1322'
  if (value >= 80) return '#d46b08'
  return '#1677ff'
}

/** 水位单元格：采不到时显示「—」并给出原因，绝不把「没采到」画成 0%（与后端口径一致）。 */
function UsageCell({ item }: { item?: MachineUsageItem }) {
  if (!item) return <span style={{ color: '#bfbfbf' }}>—</span>
  if (item.status !== 'ok') {
    return <Tooltip title={item.error || '采集失败'}><span style={{ color: '#bfbfbf' }}>—</span></Tooltip>
  }
  const value = item.cpu_percent
  return (
    <Tooltip title={item.hostname ? `实际主机名：${item.hostname}` : undefined}>
      <span style={{ color: value === null ? '#bfbfbf' : undefined }}>
        {value === null ? '—' : `${value.toFixed(1)}%`}
      </span>
    </Tooltip>
  )
}

export default function MachineList() {
  const [rows, setRows] = useState<K8sMachine[]>([])
  const [summary, setSummary] = useState<MachineSummary | null>(null)
  const [usage, setUsage] = useState<Record<number, MachineUsageItem>>({})
  const [usageAt, setUsageAt] = useState('')
  const [q, setQ] = useState('')
  const [status, setStatus] = useState<string | undefined>()
  const [role, setRole] = useState<string | undefined>()
  const [loading, setLoading] = useState(false)
  const [usageLoading, setUsageLoading] = useState(false)
  const [editing, setEditing] = useState<K8sMachine | null>(null)
  const [open, setOpen] = useState(false)
  const [form] = Form.useForm<MachineBody>()
  const [messageApi, contextHolder] = message.useMessage()
  const [terminalId, setTerminalId] = useState<number | null>(null)
  const [terminalName, setTerminalName] = useState('')

  const loadUsage = useCallback(async (ids: number[]) => {
    if (ids.length === 0) {
      setUsage({})
      setUsageAt('')
      return
    }
    setUsageLoading(true)
    try {
      const result = await machineApi.usage(ids)
      setUsage(Object.fromEntries(result.items.map((item) => [item.machine_id, item])))
      setUsageAt(result.sampled_at)
    } catch {
      setUsage({})
    } finally {
      setUsageLoading(false)
    }
  }, [])

  const reload = useCallback(async () => {
    setLoading(true)
    try {
      const [list, stats] = await Promise.all([
        machineApi.list({ page: 1, size: 200, q, status, role }),
        machineApi.summary({ q, status, role }),
      ])
      setRows(list.list)
      setSummary(stats)
      void loadUsage(list.list.map((item) => item.id))
    } finally {
      setLoading(false)
    }
  }, [q, status, role, loadUsage])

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

  const openEdit = (row?: K8sMachine) => {
    form.resetFields()
    setEditing(row ?? null)
    if (row) {
      form.setFieldsValue({
        name: row.name, ip_address: row.ip_address, ssh_port: row.ssh_port,
        ssh_user: row.ssh_user, roles: row.roles, remark: row.remark,
      })
    } else {
      form.setFieldsValue({ ssh_port: 22, ssh_user: 'root', roles: [] })
    }
    setOpen(true)
  }

  const submit = async () => {
    const values = await form.validateFields()
    await run(
      () => (editing ? machineApi.update(editing.id, values) : machineApi.create(values)),
      editing ? '已更新机器' : '已添加机器',
    )
    setOpen(false)
  }

  const columns: ColumnsType<K8sMachine> = [
    {
      title: '主机名', dataIndex: 'name', width: 160, fixed: 'left',
      render: (value: string, row) => (
        <Space direction="vertical" size={0}>
          <span style={{ fontWeight: 600 }}>{value}</span>
          <span style={{ color: '#8c8c8c', fontSize: 12 }}>{row.ip_address}</span>
        </Space>
      ),
    },
    {
      title: 'SSH', width: 150,
      render: (_, row) => (
        <Space direction="vertical" size={0}>
          <span>{row.ssh_user}@{row.ssh_port}</span>
          <span style={{ fontSize: 12, color: row.has_password ? '#389e0d' : '#d46b08' }}>
            {row.has_password ? '已托管密码' : '未托管密码（仅探端口）'}
          </span>
        </Space>
      ),
    },
    {
      title: '角色', dataIndex: 'roles', width: 190,
      render: (roles: string[]) => roles.length === 0
        ? <Tag>未分配</Tag>
        : <Space size={4} wrap>{roles.map((code) => (
          <Tag key={code} color={code === 'master' ? 'gold' : code === 'etcd' ? 'purple' : 'blue'}>
            {MACHINE_ROLE_OPTIONS.find((item) => item.value === code)?.label ?? code}
          </Tag>
        ))}</Space>,
    },
    {
      title: '所属集群', width: 160,
      render: (_, row) => row.cluster_display_name || row.cluster_name
        ? <span>{row.cluster_display_name || row.cluster_name}</span>
        : <span style={{ color: '#bfbfbf' }}>无</span>,
    },
    {
      title: '状态', dataIndex: 'status', width: 140,
      render: (value: string, row) => (
        <Space direction="vertical" size={0}>
          <Tag color={statusColor[value]}>{row.status_display || value}</Tag>
          {row.last_tested_at ? (
            <span style={{ fontSize: 12, color: '#8c8c8c' }}>{row.last_tested_at}</span>
          ) : null}
        </Space>
      ),
    },
    {
      title: 'CPU', width: 110, align: 'right',
      render: (_, row) => <UsageCell item={usage[row.id]} />,
    },
    {
      title: '内存', width: 110, align: 'right',
      render: (_, row) => {
        const item = usage[row.id]
        if (!item || item.status !== 'ok') return <UsageCell item={item} />
        const value = item.memory_percent
        return value === null
          ? <span style={{ color: '#bfbfbf' }}>—</span>
          : <Progress percent={value} size="small" strokeColor={levelColor(value)} format={(p) => `${Number(p).toFixed(1)}%`} />
      },
    },
    {
      title: '磁盘（根）', width: 120, align: 'right',
      render: (_, row) => {
        const item = usage[row.id]
        if (!item || item.status !== 'ok') return <UsageCell item={item} />
        const value = item.disk_percent
        return value === null
          ? <span style={{ color: '#bfbfbf' }}>—</span>
          : <Progress percent={value} size="small" strokeColor={levelColor(value)} format={(p) => `${Number(p).toFixed(1)}%`} />
      },
    },
    {
      title: '最近检测结果', dataIndex: 'last_test_message', ellipsis: true,
      render: (value: string) => value
        ? <Tooltip title={value}><span>{value}</span></Tooltip>
        : <span style={{ color: '#bfbfbf' }}>—</span>,
    },
    {
      title: '操作', width: 100, fixed: 'right',
      render: (_, row) => {
        const items: K8sActionItem[] = [
          { key: 'ssh', label: 'SSH 登录', icon: <CodeOutlined /> },
          { key: 'test', label: '连接测试', icon: <ApiOutlined /> },
          { key: 'edit', label: '编辑', icon: <EditOutlined /> },
          { key: 'delete', label: '删除', icon: <DeleteOutlined />, danger: true },
        ]
        return <K8sActionMenu items={items} onAction={(key) => {
          if (key === 'ssh') { setTerminalId(row.id); setTerminalName(row.name) }
          else if (key === 'test') void run(() => machineApi.test(row.id), '已重新检测')
          else if (key === 'edit') openEdit(row)
          else if (key === 'delete') Modal.confirm({
            title: '删除机器', content: `确认删除机器 ${row.name}(${row.ip_address})？`,
            okText: '确认删除', okButtonProps: { danger: true }, cancelText: '取消',
            onOk: () => run(() => machineApi.remove(row.id), '已删除'),
          })
        }} />
      },
    },
  ]

  return (
    <div className="k8s-ux" style={{ padding: 16 }}>
      {contextHolder}
      <Row gutter={12} style={{ marginBottom: 12 }}>
        {[
          { title: '机器总数', value: summary?.total ?? 0 },
          { title: 'master', value: summary?.master ?? 0 },
          { title: 'node', value: summary?.node ?? 0 },
          { title: 'etcd', value: summary?.etcd ?? 0 },
          { title: '负载均衡', value: summary?.loadbalancer ?? 0 },
          { title: '未分配', value: summary?.unassigned ?? 0 },
          { title: '可用', value: summary?.available ?? 0 },
          { title: '不可用', value: summary?.unavailable ?? 0 },
        ].map((item) => (
          <Col key={item.title} span={3}>
            <Card size="small"><Statistic title={item.title} value={item.value} /></Card>
          </Col>
        ))}
      </Row>

      <Card
        size="small"
        title="机器台账"
        extra={(
          <Space>
            <Input.Search placeholder="主机名 / IP / 集群 / 备注" allowClear style={{ width: 240 }}
              onSearch={(value) => setQ(value.trim())} />
            <Select allowClear placeholder="状态" style={{ width: 120 }} value={status} onChange={setStatus}
              options={[
                { value: 'available', label: '可用' }, { value: 'unavailable', label: '不可用' },
                { value: 'unknown', label: '未知' }, { value: 'disabled', label: '已禁用' },
              ]} />
            <Select allowClear placeholder="角色" style={{ width: 130 }} value={role} onChange={setRole}
              options={MACHINE_ROLE_OPTIONS} />
            <Tooltip title={usageAt ? `水位采集时刻 ${usageAt}` : '点击刷新水位'}>
              <Button loading={usageLoading} onClick={() => void loadUsage(rows.map((item) => item.id))}>刷新水位</Button>
            </Tooltip>
            <Button type="primary" icon={<SearchOutlined />}
              onClick={() => void reload()}>查询</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => openEdit()}>添加机器</Button>
          </Space>
        )}
      >
        <Table
          rowKey="id"
          size="small"
          loading={loading}
          columns={columns}
          dataSource={rows}
          scroll={{ x: 1500 }}
          pagination={{ pageSize: 10, showSizeChanger: false }}
        />
      </Card>

      <Modal
        title={editing ? `编辑机器：${editing.name}` : '添加机器'}
        open={open}
        onCancel={() => setOpen(false)}
        onOk={() => void submit()}
        okText="保存"
        cancelText="取消"
        destroyOnClose
      >
        <Form form={form} layout="vertical" preserve={false}>
          <Form.Item name="name" label="主机名" rules={[{ required: true, message: '请填写主机名。' }]}>
            <Input placeholder="例如 node-01" />
          </Form.Item>
          <Form.Item name="ip_address" label="机器 IP" rules={[{ required: true, message: '请填写机器 IP。' }]}>
            <Input placeholder="例如 55.32.170.141" />
          </Form.Item>
          <Space size={12} style={{ display: 'flex' }}>
            <Form.Item name="ssh_port" label="SSH 端口" rules={[{ required: true, message: '请填写 SSH 端口。' }]} style={{ flex: 1 }}>
              <InputNumber min={1} max={65535} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="ssh_user" label="登录用户名" rules={[{ required: true, message: '请填写登录用户名。' }]} style={{ flex: 1 }}>
              <Input placeholder="root" />
            </Form.Item>
          </Space>
          <Form.Item name="roles" label="机器角色" extra="一台机器可承担多个角色（例如 master 与 etcd 同机）。">
            <Select mode="multiple" allowClear options={MACHINE_ROLE_OPTIONS} placeholder="未分配" />
          </Form.Item>
          <Form.Item
            name="password"
            label="SSH 密码"
            extra={editing?.has_password ? '已托管密码；留空表示保持不变。' : '填写后可做 SSH 登录校验并采集主机水位。'}
          >
            <Input.Password placeholder={editing?.has_password ? '留空保持不变' : 'SSH 登录密码'} autoComplete="new-password" />
          </Form.Item>
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} placeholder="用途、机房或负责人" />
          </Form.Item>
        </Form>
      </Modal>

      <MachineTerminal
        machineId={terminalId}
        machineName={terminalName}
        onClose={() => setTerminalId(null)}
      />
    </div>
  )
}
