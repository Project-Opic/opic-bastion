// AI 配额管理(gopherforge AI 与智能体:全局/角色/用户维度 token 配额)。
// 超限时智能体运行被拒绝(后端 checkQuota);已用量由运行记账自动累加,可手工重置。
import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Form, Input, InputNumber, Modal, Popconfirm, Progress, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { DeleteOutlined, EditOutlined, FundOutlined, PlusOutlined, ReloadOutlined, SyncOutlined } from '@ant-design/icons'
import { quotaApi, type QuotaRow } from '../../../api/ai'
import TableToolbar from '../../components/TableToolbar'

const SCOPE: Record<string, string> = { global: '全局', role: '角色', user: '用户' }
const PERIOD: Record<string, string> = { daily: '按日', monthly: '按月', total: '累计' }

export default function Quotas() {
  const [rows, setRows] = useState<QuotaRow[]>([])
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [editId, setEditId] = useState(0)
  const [form] = Form.useForm()

  const load = useCallback(() => {
    setLoading(true)
    quotaApi
      .list()
      .then((r) => setRows(r ?? []))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const openForm = (row?: QuotaRow) => {
    setEditId(row?.id ?? 0)
    form.setFieldsValue(row ?? { scope: 'user', scope_value: '', period: 'monthly', limit_tokens: 1000000, enabled: 1 })
    setOpen(true)
  }

  const submit = async () => {
    const v = await form.validateFields()
    await quotaApi.save(editId, v)
    message.success('已保存')
    setOpen(false)
    load()
  }

  const columns: ColumnsType<QuotaRow> = [
    { title: '范围', dataIndex: 'scope', width: 100, render: (v: string) => <Tag color="blue">{SCOPE[v] ?? v}</Tag> },
    { title: '对象', dataIndex: 'scope_value', width: 160 },
    { title: '周期', dataIndex: 'period', width: 90, render: (v: string) => PERIOD[v] ?? v },
    {
      title: '额度 / 已用',
      width: 260,
      render: (_: unknown, row) => {
        const pct = Number(row.used_pct ?? 0)
        return (
          <div>
            <div style={{ fontSize: 12, marginBottom: 2 }}>
              {row.used_tokens.toLocaleString()} / {row.limit_tokens.toLocaleString()} tokens({pct}%)
            </div>
            <Progress percent={Math.min(100, pct)} size="small" status={pct >= 100 ? 'exception' : pct >= 80 ? 'active' : 'normal'} />
          </div>
        )
      },
    },
    { title: '状态', dataIndex: 'enabled', width: 90, render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>) },
    { title: '更新时间', dataIndex: 'updated_at', width: 170, render: (v: string) => v || '-' },
    {
      title: '操作',
      width: 150,
      fixed: 'right',
      render: (_: unknown, row) => (
        <Space size={2}>
          <Button size="small" type="text" icon={<EditOutlined />} onClick={() => openForm(row)} />
          <Popconfirm title="重置已用量为 0?" onConfirm={async () => { await quotaApi.reset(row.id); message.success('已重置'); load() }}>
            <Button size="small" type="text" icon={<SyncOutlined />} title="重置用量" />
          </Popconfirm>
          <Popconfirm title="删除该配额？" onConfirm={async () => { await quotaApi.remove(row.id); message.success('已删除'); load() }}>
            <Button size="small" type="text" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="AI 配额管理"
        total={rows.length}
        icon={<FundOutlined />}
        description="token 配额:全局/角色/用户;用量由智能体运行与助手问答自动记账,超限拒绝运行"
        extra={
          <Space>
            <Button icon={<ReloadOutlined />} loading={loading} onClick={load}>刷新</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => openForm()}>新建配额</Button>
          </Space>
        }
      />
      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<QuotaRow>
          rowKey="id"
          size="middle"
          loading={loading}
          columns={columns}
          dataSource={rows}
          scroll={{ x: 'max-content' }}
          pagination={false}
        />
      </Card>

      <Modal title={editId ? '编辑配额' : '新建配额'} open={open} onCancel={() => setOpen(false)} onOk={submit} destroyOnHidden>
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Form.Item name="scope" label="范围" rules={[{ required: true }]}>
            <Select options={Object.entries(SCOPE).map(([value, label]) => ({ value, label }))} />
          </Form.Item>
          <Form.Item name="scope_value" label="对象取值" extra="全局填 all;角色填角色编码;用户填用户名">
            <Input placeholder="如:admin" />
          </Form.Item>
          <Form.Item name="period" label="周期">
            <Select options={Object.entries(PERIOD).map(([value, label]) => ({ value, label }))} />
          </Form.Item>
          <Form.Item name="limit_tokens" label="额度(tokens)" rules={[{ required: true }]}>
            <InputNumber min={0} step={100000} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="enabled" label="状态">
            <Select options={[{ label: '启用', value: 1 }, { label: '停用', value: 0 }]} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
