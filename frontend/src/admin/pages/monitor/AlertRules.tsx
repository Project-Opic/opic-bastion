// 告警规则(gopherforge 运维监控:规则 CRUD + 手工评估 + 事件流)。
// 规则按指标阈值评估;状态由 ok→firing 变化时落事件并给管理员发站内信。
import { useCallback, useEffect, useState } from 'react'
import {
  Button, Card, Col, Form, Input, InputNumber, Modal, Popconfirm, Row, Select, Space, Statistic, Table, Tag, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { BellOutlined, DeleteOutlined, EditOutlined, PlusOutlined, ReloadOutlined, ThunderboltOutlined } from '@ant-design/icons'
import { alertApi, monitorApi, type AlertEventRow, type AlertRuleRow, type MetricDef } from '../../../api/monitor'
import TableToolbar from '../../components/TableToolbar'

const SEVERITY: Record<string, { color: string; label: string }> = {
  info: { color: 'blue', label: '提示' },
  warning: { color: 'orange', label: '警告' },
  critical: { color: 'red', label: '严重' },
}

const STATE: Record<string, { color: string; label: string }> = {
  ok: { color: 'green', label: '正常' },
  firing: { color: 'red', label: '触发中' },
  pending: { color: 'orange', label: '待定' },
  error: { color: 'default', label: '异常' },
}

const OPERATORS = [
  { label: '大于 >', value: 'gt' },
  { label: '大于等于 ≥', value: 'gte' },
  { label: '小于 <', value: 'lt' },
  { label: '小于等于 ≤', value: 'lte' },
]

export default function AlertRules() {
  const [rules, setRules] = useState<AlertRuleRow[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [events, setEvents] = useState<AlertEventRow[]>([])
  const [eventTotal, setEventTotal] = useState(0)
  const [eventPage, setEventPage] = useState(1)
  const [eventStatus, setEventStatus] = useState('')
  const [metrics, setMetrics] = useState<MetricDef[]>([])
  const [open, setOpen] = useState(false)
  const [editId, setEditId] = useState(0)
  const [evaluating, setEvaluating] = useState(false)
  const [form] = Form.useForm()

  const loadRules = useCallback((p: number) => {
    setLoading(true)
    alertApi
      .rules(p, 15)
      .then((r) => {
        setRules(r.list ?? [])
        setTotal(r.total ?? 0)
      })
      .finally(() => setLoading(false))
  }, [])

  const loadEvents = useCallback((p: number, status = eventStatus) => {
    alertApi.events(p, 10, status).then((r) => {
      setEvents(r.list ?? [])
      setEventTotal(r.total ?? 0)
    })
  }, [eventStatus])

  useEffect(() => {
    loadRules(1)
    loadEvents(1)
    monitorApi.metrics().then((m) => setMetrics(m ?? [])).catch(() => setMetrics([]))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const openForm = (row?: AlertRuleRow) => {
    setEditId(row?.id ?? 0)
    form.setFieldsValue(
      row ?? { name: '', metric: 'heap_mb', operator: 'gt', threshold: 512, duration_sec: 60, severity: 'warning', channel: 'station', enabled: 1 },
    )
    setOpen(true)
  }

  const submit = async () => {
    const v = await form.validateFields()
    await alertApi.saveRule(editId, v)
    message.success('已保存')
    setOpen(false)
    loadRules(page)
  }

  const evaluate = async () => {
    setEvaluating(true)
    try {
      const r = await alertApi.evaluate()
      message.success(r.message)
      loadRules(page)
      loadEvents(1)
    } finally {
      setEvaluating(false)
    }
  }

  const ruleColumns: ColumnsType<AlertRuleRow> = [
    { title: '规则名称', dataIndex: 'name', width: 170 },
    { title: '指标', dataIndex: 'metric', width: 150, render: (v: string) => <code>{v}</code> },
    {
      title: '条件',
      width: 140,
      render: (_: unknown, row) => `${OPERATORS.find((o) => o.value === row.operator)?.label ?? row.operator} ${row.threshold}`,
    },
    {
      title: '级别',
      dataIndex: 'severity',
      width: 100,
      render: (v: string) => <Tag color={SEVERITY[v]?.color}>{SEVERITY[v]?.label ?? v}</Tag>,
    },
    {
      title: '状态',
      dataIndex: 'last_state',
      width: 110,
      render: (v: string) => <Tag color={STATE[v]?.color ?? 'default'}>{STATE[v]?.label ?? v ?? '未评估'}</Tag>,
    },
    { title: '当前值', dataIndex: 'last_value', width: 100, render: (v: number | null) => (v === null || v === undefined ? '-' : v) },
    { title: '最近评估', dataIndex: 'last_evaluated_at', width: 170, render: (v: string) => v || '-' },
    {
      title: '启用',
      dataIndex: 'enabled',
      width: 80,
      render: (v: number) => (v === 1 ? <Tag color="green">是</Tag> : <Tag>否</Tag>),
    },
    {
      title: '操作',
      width: 100,
      fixed: 'right',
      render: (_: unknown, row) => (
        <Space size={2}>
          <Button size="small" type="text" icon={<EditOutlined />} onClick={() => openForm(row)} />
          <Popconfirm title="删除该规则？" onConfirm={async () => { await alertApi.removeRule(row.id); message.success('已删除'); loadRules(page) }}>
            <Button size="small" type="text" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const eventColumns: ColumnsType<AlertEventRow> = [
    { title: '规则', dataIndex: 'rule_name', width: 170 },
    { title: '指标', dataIndex: 'metric', width: 130 },
    { title: '触发值', dataIndex: 'value', width: 100 },
    { title: '阈值', dataIndex: 'threshold', width: 100 },
    {
      title: '级别',
      dataIndex: 'severity',
      width: 90,
      render: (v: string) => <Tag color={SEVERITY[v]?.color}>{SEVERITY[v]?.label ?? v}</Tag>,
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 90,
      render: (v: string) => (v === 'firing' ? <Tag color="red">触发中</Tag> : <Tag color="green">已恢复</Tag>),
    },
    { title: '说明', dataIndex: 'message', ellipsis: true },
    { title: '触发时间', dataIndex: 'created_at', width: 170 },
    { title: '恢复时间', dataIndex: 'resolved_at', width: 170, render: (v: string) => v || '-' },
  ]

  const firing = rules.filter((r) => r.last_state === 'firing').length

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="告警规则"
        icon={<BellOutlined />}
        description="阈值告警:调度器每 2 分钟评估一次;状态变化写入事件并通知管理员"
        extra={
          <Space>
            <Button icon={<ThunderboltOutlined />} loading={evaluating} onClick={evaluate}>立即评估</Button>
            <Button icon={<ReloadOutlined />} onClick={() => { loadRules(page); loadEvents(eventPage) }}>刷新</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => openForm()}>新建规则</Button>
          </Space>
        }
      />

      <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
        <Col xs={12} md={6}><Card size="small"><Statistic title="规则总数" value={total} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="触发中" value={firing} valueStyle={{ color: firing ? '#ef4444' : undefined }} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="事件总数" value={eventTotal} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="监控指标" value={metrics.length} /></Card></Col>
      </Row>

      <Card size="small" title="规则列表" style={{ marginTop: 16 }} styles={{ body: { padding: 0 } }}>
        <Table<AlertRuleRow>
          rowKey="id"
          size="middle"
          loading={loading}
          columns={ruleColumns}
          dataSource={rules}
          scroll={{ x: 'max-content' }}
          pagination={{ current: page, pageSize: 15, total, showSizeChanger: false, onChange: (p) => { setPage(p); loadRules(p) } }}
        />
      </Card>

      <Card
        size="small"
        title="告警事件"
        style={{ marginTop: 16 }}
        extra={
          <Select
            size="small"
            style={{ width: 120 }}
            value={eventStatus || 'all'}
            onChange={(v) => {
              const s = v === 'all' ? '' : v
              setEventStatus(s)
              setEventPage(1)
              loadEvents(1, s)
            }}
            options={[{ label: '全部', value: 'all' }, { label: '触发中', value: 'firing' }, { label: '已恢复', value: 'resolved' }]}
          />
        }
        styles={{ body: { padding: 0 } }}
      >
        <Table<AlertEventRow>
          rowKey="id"
          size="small"
          columns={eventColumns}
          dataSource={events}
          scroll={{ x: 'max-content' }}
          pagination={{ current: eventPage, pageSize: 10, total: eventTotal, showSizeChanger: false, onChange: (p) => { setEventPage(p); loadEvents(p) } }}
        />
      </Card>

      <Modal title={editId ? '编辑规则' : '新建规则'} open={open} onCancel={() => setOpen(false)} onOk={submit} destroyOnHidden width={600}>
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Form.Item name="name" label="规则名称" rules={[{ required: true }]}>
            <Input placeholder="如:堆内存过高" />
          </Form.Item>
          <Form.Item name="metric" label="监控指标" rules={[{ required: true }]}>
            <Select options={metrics.map((m) => ({ label: `${m.label}(${m.metric})`, value: m.metric }))} />
          </Form.Item>
          <Space style={{ width: '100%' }} size={12}>
            <Form.Item name="operator" label="比较" rules={[{ required: true }]} style={{ width: 180 }}>
              <Select options={OPERATORS} />
            </Form.Item>
            <Form.Item name="threshold" label="阈值" rules={[{ required: true }]} style={{ width: 180 }}>
              <InputNumber style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="duration_sec" label="持续(秒)" style={{ width: 140 }}>
              <InputNumber min={0} max={86400} style={{ width: '100%' }} />
            </Form.Item>
          </Space>
          <Space style={{ width: '100%' }} size={12}>
            <Form.Item name="severity" label="级别" style={{ width: 180 }}>
              <Select options={Object.entries(SEVERITY).map(([value, v]) => ({ value, label: v.label }))} />
            </Form.Item>
            <Form.Item name="channel" label="通知渠道" style={{ width: 180 }}>
              <Select options={[
                { label: '站内信', value: 'station' },
                { label: '邮件', value: 'email' },
                { label: '企业微信', value: 'wecom' },
                { label: 'Webhook', value: 'webhook' },
              ]} />
            </Form.Item>
            <Form.Item name="enabled" label="启用" style={{ width: 140 }}>
              <Select options={[{ label: '启用', value: 1 }, { label: '停用', value: 0 }]} />
            </Form.Item>
          </Space>
        </Form>
      </Modal>
    </div>
  )
}
