// 定时任务(gopherforge 运维监控:任务定义 + 手工执行 + 执行记录)。
// 处理器为后端白名单(collect_metrics/evaluate_alerts/purge_traces),不执行任意命令。
import { useCallback, useEffect, useState } from 'react'
import {
  Button, Card, Drawer, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tag, Tooltip, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { DeleteOutlined, EditOutlined, HistoryOutlined, PlayCircleOutlined, PlusOutlined, ReloadOutlined, ScheduleOutlined } from '@ant-design/icons'
import { jobApi, type JobRow, type JobRunRow } from '../../../api/monitor'
import TableToolbar from '../../components/TableToolbar'

const STATUS_TAG: Record<string, { color: string; label: string }> = {
  succeeded: { color: 'green', label: '成功' },
  failed: { color: 'red', label: '失败' },
  running: { color: 'processing', label: '执行中' },
}

const HANDLERS = [
  { label: '指标采样(collect_metrics)', value: 'collect_metrics' },
  { label: '告警评估(evaluate_alerts)', value: 'evaluate_alerts' },
  { label: '链路清理(purge_traces)', value: 'purge_traces' },
]

export default function JobManage() {
  const [rows, setRows] = useState<JobRow[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [editId, setEditId] = useState(0)
  const [form] = Form.useForm()
  const [runJob, setRunJob] = useState<JobRow | null>(null)
  const [runs, setRuns] = useState<JobRunRow[]>([])
  const [runsTotal, setRunsTotal] = useState(0)
  const [runsPage, setRunsPage] = useState(1)
  const [runsLoading, setRunsLoading] = useState(false)

  const load = useCallback((p: number) => {
    setLoading(true)
    jobApi
      .list(p, 15)
      .then((r) => {
        setRows(r.list ?? [])
        setTotal(r.total ?? 0)
      })
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load(1)
  }, [load])

  const openForm = (row?: JobRow) => {
    setEditId(row?.id ?? 0)
    form.setFieldsValue(row ?? { name: '', cron: '*/5 * * * *', handler: 'collect_metrics', params: '{}', enabled: 1 })
    setOpen(true)
  }

  const submit = async () => {
    const v = await form.validateFields()
    await jobApi.save(editId, v)
    message.success('已保存')
    setOpen(false)
    load(page)
  }

  const doRun = async (row: JobRow) => {
    const res = await jobApi.run(row.id)
    setRunJob(row)
    setRunsPage(1)
    loadRuns(row.id, 1)
    if (res.status === 'succeeded') message.success(`执行成功:${res.output}`)
    else message.error('执行失败,详见执行记录')
    load(page)
  }

  const loadRuns = (jobId: number, p: number) => {
    setRunsLoading(true)
    jobApi
      .runs(jobId, p, 10)
      .then((r) => {
        setRuns(r.list ?? [])
        setRunsTotal(r.total ?? 0)
      })
      .finally(() => setRunsLoading(false))
  }

  const columns: ColumnsType<JobRow> = [
    { title: '任务名称', dataIndex: 'name', width: 160 },
    { title: 'cron', dataIndex: 'cron', width: 130, render: (v: string) => <code>{v}</code> },
    { title: '处理器', dataIndex: 'handler', width: 170, render: (v: string) => <Tag color="blue">{v}</Tag> },
    {
      title: '状态',
      dataIndex: 'enabled',
      width: 90,
      render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>),
    },
    { title: '最近执行', dataIndex: 'last_run_at', width: 170, render: (v: string) => v || '-' },
    {
      title: '最近结果',
      dataIndex: 'last_status',
      width: 110,
      render: (v: string) => (v ? <Tag color={STATUS_TAG[v]?.color ?? 'default'}>{STATUS_TAG[v]?.label ?? v}</Tag> : '-'),
    },
    {
      title: '执行/失败',
      width: 110,
      render: (_: unknown, row) => (
        <Tooltip title="历史执行次数 / 失败次数">
          <span>
            {row.run_count} / <span style={{ color: row.fail_count ? '#ef4444' : undefined }}>{row.fail_count}</span>
          </span>
        </Tooltip>
      ),
    },
    {
      title: '操作',
      width: 170,
      fixed: 'right',
      render: (_: unknown, row) => (
        <Space size={2}>
          <Button size="small" type="text" icon={<PlayCircleOutlined />} title="立即执行" onClick={() => doRun(row)} />
          <Button size="small" type="text" icon={<HistoryOutlined />} title="执行记录" onClick={() => { setRunJob(row); setRunsPage(1); loadRuns(row.id, 1) }} />
          <Button size="small" type="text" icon={<EditOutlined />} title="编辑" onClick={() => openForm(row)} />
          <Popconfirm title="删除任务及其执行记录？" onConfirm={async () => { await jobApi.remove(row.id); message.success('已删除'); load(page) }}>
            <Button size="small" type="text" danger icon={<DeleteOutlined />} title="删除" />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="定时任务"
        icon={<ScheduleOutlined />}
        description="进程内调度器(20 秒对齐,任务粒度 1 分钟);处理器为白名单,不支持任意命令"
        extra={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={() => load(page)}>刷新</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => openForm()}>新建任务</Button>
          </Space>
        }
      />
      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<JobRow>
          rowKey="id"
          size="middle"
          loading={loading}
          columns={columns}
          dataSource={rows}
          scroll={{ x: 'max-content' }}
          pagination={{
            current: page,
            pageSize: 15,
            total,
            showSizeChanger: false,
            onChange: (p) => {
              setPage(p)
              load(p)
            },
          }}
        />
      </Card>

      <Modal title={editId ? '编辑任务' : '新建任务'} open={open} onCancel={() => setOpen(false)} onOk={submit} destroyOnHidden>
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Form.Item name="name" label="任务名称" rules={[{ required: true }]}>
            <Input placeholder="如:指标采样" />
          </Form.Item>
          <Form.Item
            name="cron"
            label="cron 表达式"
            rules={[{ required: true }, { pattern: /^(\*|\*\/\d+|\d+)\s+(\*|\*\/\d+|\d+)\s+\*\s+\*\s+\*$/, message: '格式:分 时 日 月 周(支持 * 与 */n 与数值,日/月/周须为 *)' }]}
            extra="示例:*/1 * * * *(每分钟)、*/2 * * * *(每 2 分钟)、0 3 * * *(每天 03:00)"
          >
            <Input placeholder="*/5 * * * *" />
          </Form.Item>
          <Form.Item name="handler" label="处理器" rules={[{ required: true }]}>
            <Select options={HANDLERS} />
          </Form.Item>
          <Form.Item name="params" label="参数(JSON)">
            <Input.TextArea rows={2} placeholder='{"keep_hours":72}' />
          </Form.Item>
          <Form.Item name="enabled" label="状态">
            <Select options={[{ label: '启用', value: 1 }, { label: '停用', value: 0 }]} />
          </Form.Item>
        </Form>
      </Modal>

      <Drawer
        title={`执行记录 · ${runJob?.name ?? ''}`}
        open={!!runJob}
        onClose={() => setRunJob(null)}
        width={720}
        extra={<Button icon={<PlayCircleOutlined />} onClick={() => runJob && doRun(runJob)}>立即执行</Button>}
      >
        <Table<JobRunRow>
          rowKey="id"
          size="small"
          loading={runsLoading}
          dataSource={runs}
          pagination={{
            current: runsPage,
            pageSize: 10,
            total: runsTotal,
            showSizeChanger: false,
            onChange: (p) => {
              setRunsPage(p)
              if (runJob) loadRuns(runJob.id, p)
            },
          }}
          columns={[
            { title: '状态', dataIndex: 'status', width: 90, render: (v: string) => <Tag color={STATUS_TAG[v]?.color}>{STATUS_TAG[v]?.label ?? v}</Tag> },
            { title: '开始', dataIndex: 'started_at', width: 160 },
            { title: '耗时(ms)', dataIndex: 'duration_ms', width: 100 },
            { title: '输出', dataIndex: 'output', ellipsis: true, render: (v: string) => v || '-' },
            { title: '错误', dataIndex: 'error', ellipsis: true, render: (v: string) => (v ? <span style={{ color: '#ef4444' }}>{v}</span> : '-') },
          ]}
        />
      </Drawer>
    </div>
  )
}
