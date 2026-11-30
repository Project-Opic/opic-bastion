// 工单中心(gopherforge 智能客服:工单全生命周期)。
// 指派给指定用户时自动投递站内信(后端实现)。
import { Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { FileTextOutlined } from '@ant-design/icons'
import CrudPage from '../../components/CrudPage'
import { csApi, type TicketRow } from '../../../api/cs'

const STATUS: Record<string, { color: string; label: string }> = {
  open: { color: 'processing', label: '待处理' },
  processing: { color: 'warning', label: '处理中' },
  resolved: { color: 'success', label: '已解决' },
  closed: { color: 'default', label: '已关闭' },
}
const PRIORITY: Record<string, { color: string; label: string }> = {
  low: { color: 'default', label: '低' },
  normal: { color: 'blue', label: '普通' },
  high: { color: 'orange', label: '高' },
  urgent: { color: 'red', label: '紧急' },
}

const columns: ColumnsType<TicketRow> = [
  { title: '工单号', dataIndex: 'ticket_no', width: 200 },
  { title: '标题', dataIndex: 'title', width: 240 },
  { title: '分类', dataIndex: 'category', width: 120, render: (v: string) => v || '-' },
  { title: '优先级', dataIndex: 'priority', width: 100, render: (v: string) => <Tag color={PRIORITY[v]?.color}>{PRIORITY[v]?.label ?? v}</Tag> },
  { title: '状态', dataIndex: 'status', width: 110, render: (v: string) => <Tag color={STATUS[v]?.color}>{STATUS[v]?.label ?? v}</Tag> },
  { title: '提交人', dataIndex: 'requester', width: 110, render: (v: string) => v || '-' },
  { title: '处理人', dataIndex: 'assignee', width: 110, render: (v: string) => v || '-' },
  { title: '创建时间', dataIndex: 'created_at', width: 170 },
]

export default function Tickets() {
  return (
    <CrudPage<TicketRow>
      title="工单中心"
      description="客服工单流转;新建时填写处理人将自动发送站内信通知"
      icon={<FileTextOutlined />}
      api={{
        list: (page, size) => csApi.tickets(page, size),
        save: (id, values) => csApi.saveTicket(id, values as Partial<TicketRow>),
        remove: (id) => csApi.removeTicket(id),
      }}
      columns={columns}
      createLabel="新建工单"
      fields={[
        { name: 'title', label: '标题', required: true },
        { name: 'content', label: '问题描述', type: 'textarea', rows: 4 },
        { name: 'category', label: '分类', placeholder: '如:产品咨询/故障报修' },
        {
          name: 'priority',
          label: '优先级',
          type: 'select',
          initial: 'normal',
          options: Object.entries(PRIORITY).map(([value, v]) => ({ value, label: v.label })),
        },
        {
          name: 'status',
          label: '状态',
          type: 'select',
          initial: 'open',
          options: Object.entries(STATUS).map(([value, v]) => ({ value, label: v.label })),
        },
        { name: 'assignee', label: '处理人(用户名)', placeholder: '如:admin' },
      ]}
    />
  )
}
