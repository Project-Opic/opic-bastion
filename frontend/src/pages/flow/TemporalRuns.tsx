/** 流程实例（Temporal 运行台账）：temporalflow_run，按运行实例展示状态/结果/工作流 ID。 */
import { useEffect, useState } from 'react'
import { Button, Card, Select, Space, Table, Tooltip, Typography } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { ReloadOutlined } from '@ant-design/icons'
import dayjs from 'dayjs'
import { http } from '../../api/request'
import TableToolbar from '../../admin/components/TableToolbar'
import { InstanceStatusPill } from '../../admin/components/StatusPill'

interface TemporalRun {
  id: number
  def_id: number
  def_name?: string | null
  code: string
  run_id: string
  temporal_workflow_id?: string | null
  status: string
  outcome?: string | null
  error?: string | null
  created_at?: string | null
  ended_at?: string | null
}

const STATUS_OPTIONS = [
  { value: 'RUNNING', label: '运行中' },
  { value: 'DONE', label: '已完成' },
  { value: 'FAILED', label: '已失败' },
]

const OUTCOME_LABEL: Record<string, string> = {
  APPROVED: '通过',
  REJECTED: '驳回',
}

const fmt = (v?: string | null) => {
  if (!v) return '-'
  const d = dayjs(v)
  return d.isValid() ? d.format('YYYY-MM-DD HH:mm:ss') : v
}

export default function TemporalRuns() {
  const [data, setData] = useState<TemporalRun[]>([])
  const [status, setStatus] = useState<string | undefined>()
  const [loading, setLoading] = useState(false)

  const load = async (s = status) => {
    setLoading(true)
    try {
      const rows = await http.get<TemporalRun[]>('/api/admin/temporalflow/runs', { status: s })
      setData(Array.isArray(rows) ? rows : [])
    } catch {
      // 拦截器已提示
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const columns: ColumnsType<TemporalRun> = [
    {
      title: '流程名称',
      dataIndex: 'def_name',
      key: 'def_name',
      render: (v: string | null, r) => v || <Typography.Text type="secondary">{`#${r.def_id}`}</Typography.Text>,
    },
    { title: '运行编号', dataIndex: 'run_id', key: 'run_id', width: 200, render: (v: string) => <span className="cell-mono">{v}</span> },
    { title: '流程编码', dataIndex: 'code', key: 'code', width: 140, render: (v: string) => <span className="cell-mono">{v}</span> },
    { title: '状态', dataIndex: 'status', key: 'status', width: 100, render: (v: string) => <InstanceStatusPill status={v} /> },
    {
      title: '结果',
      dataIndex: 'outcome',
      key: 'outcome',
      width: 90,
      render: (v: string | null) => (v ? OUTCOME_LABEL[v] || v : '-'),
    },
    {
      title: 'Temporal Workflow ID',
      dataIndex: 'temporal_workflow_id',
      key: 'temporal_workflow_id',
      width: 260,
      render: (v: string | null) =>
        v ? (
          <Tooltip title={v}>
            <Typography.Text className="cell-mono" style={{ fontSize: 12 }} ellipsis>
              {v}
            </Typography.Text>
          </Tooltip>
        ) : (
          '-'
        ),
    },
    { title: '开始时间', dataIndex: 'created_at', key: 'created_at', width: 170, render: fmt },
    { title: '结束时间', dataIndex: 'ended_at', key: 'ended_at', width: 170, render: fmt },
    {
      title: '异常',
      dataIndex: 'error',
      key: 'error',
      render: (v: string | null) =>
        v ? (
          <Tooltip title={v}>
            <Typography.Text type="danger" style={{ fontSize: 12 }} ellipsis>
              {v}
            </Typography.Text>
          </Tooltip>
        ) : (
          '-'
        ),
    },
  ]

  return (
    <Card>
      <TableToolbar
        title="流程实例"
        total={data.length}
        extra={
          <Space>
            <Select
              placeholder="状态"
              allowClear
              style={{ width: 140 }}
              value={status}
              onChange={(v) => {
                setStatus(v)
                void load(v)
              }}
              options={STATUS_OPTIONS}
            />
            <Button icon={<ReloadOutlined />} onClick={() => void load()}>
              刷新
            </Button>
          </Space>
        }
      />
      <Table
        rowKey="id"
        columns={columns}
        dataSource={data}
        loading={loading}
        scroll={{ x: 'max-content' }}
        pagination={{ pageSize: 10, showSizeChanger: true, showTotal: (t) => `共 ${t} 条` }}
      />
    </Card>
  )
}
