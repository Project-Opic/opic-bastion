/** 任务管理（Temporal 人工任务）：temporalflow_task，Signal 回传审批/驳回。 */
import { useEffect, useState } from 'react'
import { Button, Card, Input, Modal, Select, Space, Table, Tooltip, Typography, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { CheckOutlined, CloseOutlined, ReloadOutlined } from '@ant-design/icons'
import dayjs from 'dayjs'
import { http } from '../../api/request'
import TableToolbar from '../../admin/components/TableToolbar'
import { TaskStatusPill } from '../../admin/components/StatusPill'

interface TemporalTask {
  id: number
  temporal_workflow_id?: string | null
  def_id: number
  def_name?: string | null
  run_id?: string | null
  node_id?: string | null
  name?: string | null
  role_ref?: string | null
  assignee_id?: number | null
  assignee_name?: string | null
  status: string
  action?: string | null
  comment?: string | null
  created_at?: string | null
}

const STATUS_OPTIONS = [
  { value: 'TODO', label: '待办理' },
  { value: 'DONE', label: '已完成' },
  { value: 'SLA', label: '已超时' },
  { value: 'CANCEL', label: '已取消' },
]

const ACTION_LABEL: Record<string, string> = { APPROVE: '通过', REJECT: '驳回' }

const fmt = (v?: string | null) => {
  if (!v) return '-'
  const d = dayjs(v)
  return d.isValid() ? d.format('YYYY-MM-DD HH:mm:ss') : v
}

export default function TemporalTasks() {
  const [data, setData] = useState<TemporalTask[]>([])
  const [status, setStatus] = useState<string>('TODO')
  const [loading, setLoading] = useState(false)
  const [acting, setActing] = useState<TemporalTask | null>(null)
  const [action, setAction] = useState<'approve' | 'reject'>('approve')
  const [comment, setComment] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const load = async (s = status) => {
    setLoading(true)
    try {
      const rows = await http.get<TemporalTask[]>('/api/admin/temporalflow/tasks', { status: s })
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

  const openAct = (t: TemporalTask, a: 'approve' | 'reject') => {
    setActing(t)
    setAction(a)
    setComment('')
  }

  const submit = async () => {
    if (!acting) return
    setSubmitting(true)
    try {
      await http.post(`/api/admin/temporalflow/tasks/${acting.id}/${action}`, { comment })
      message.success(action === 'approve' ? '已通过' : '已驳回')
      setActing(null)
      void load()
    } catch {
      // 拦截器已提示
    } finally {
      setSubmitting(false)
    }
  }

  const columns: ColumnsType<TemporalTask> = [
    {
      title: '流程名称',
      dataIndex: 'def_name',
      key: 'def_name',
      render: (v: string | null, r) => v || <Typography.Text type="secondary">{`#${r.def_id}`}</Typography.Text>,
    },
    { title: '任务节点', dataIndex: 'name', key: 'name', render: (v: string | null) => v || '-' },
    { title: '办理角色', dataIndex: 'role_ref', key: 'role_ref', width: 130, render: (v: string | null) => v || '-' },
    { title: '办理人', dataIndex: 'assignee_name', key: 'assignee_name', width: 110, render: (v: string | null) => v || '-' },
    { title: '状态', dataIndex: 'status', key: 'status', width: 100, render: (v: string) => <TaskStatusPill status={v} /> },
    {
      title: '动作',
      dataIndex: 'action',
      key: 'action',
      width: 90,
      render: (v: string | null) => (v ? ACTION_LABEL[v] || v : '-'),
    },
    {
      title: '意见',
      dataIndex: 'comment',
      key: 'comment',
      render: (v: string | null) =>
        v ? (
          <Tooltip title={v}>
            <Typography.Text style={{ fontSize: 12 }} ellipsis>
              {v}
            </Typography.Text>
          </Tooltip>
        ) : (
          '-'
        ),
    },
    { title: '创建时间', dataIndex: 'created_at', key: 'created_at', width: 170, render: fmt },
    {
      title: '操作',
      key: 'op',
      width: 150,
      fixed: 'right',
      render: (_, r) =>
        r.status === 'TODO' ? (
          <Space>
            <Button type="link" size="small" icon={<CheckOutlined />} onClick={() => openAct(r, 'approve')}>
              通过
            </Button>
            <Button type="link" size="small" danger icon={<CloseOutlined />} onClick={() => openAct(r, 'reject')}>
              驳回
            </Button>
          </Space>
        ) : null,
    },
  ]

  return (
    <Card>
      <TableToolbar
        title="任务管理"
        total={data.length}
        extra={
          <Space>
            <Select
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

      <Modal
        title={`${action === 'approve' ? '通过' : '驳回'}：${acting?.name || ''}`}
        open={!!acting}
        onOk={submit}
        onCancel={() => setActing(null)}
        confirmLoading={submitting}
        okText={action === 'approve' ? '确认通过' : '确认驳回'}
        okButtonProps={{ danger: action === 'reject' }}
        destroyOnHidden
      >
        <Typography.Paragraph type="secondary" style={{ fontSize: 12.5 }}>
          该操作会向 Temporal 工作流（
          <span className="cell-mono">{acting?.temporal_workflow_id || '-'}</span>）发送审批信号，工作流继续执行。
        </Typography.Paragraph>
        <Input.TextArea
          rows={3}
          placeholder="审批意见（可选）"
          value={comment}
          onChange={(e) => setComment(e.target.value)}
        />
      </Modal>
    </Card>
  )
}
