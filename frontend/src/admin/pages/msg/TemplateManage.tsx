// 通知模板(gopherforge 消息中心:模板编码/渠道/标题与正文模板)。
import { Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { NotificationOutlined } from '@ant-design/icons'
import CrudPage from '../../components/CrudPage'
import { notifyTemplateApi, type NotifyTemplateRow } from '../../../api/org'

const CHANNEL_LABEL: Record<string, string> = {
  station: '站内信',
  sms: '短信',
  email: '邮件',
  wecom: '企业微信',
  webhook: 'Webhook',
}

const columns: ColumnsType<NotifyTemplateRow> = [
  { title: '模板编码', dataIndex: 'code', width: 180 },
  { title: '模板名称', dataIndex: 'name', width: 180 },
  {
    title: '渠道',
    dataIndex: 'channel',
    width: 110,
    render: (v: string) => <Tag color="blue">{CHANNEL_LABEL[v] ?? v}</Tag>,
  },
  { title: '标题模板', dataIndex: 'title_tpl', ellipsis: true, render: (v: string) => v || '-' },
  { title: '正文模板', dataIndex: 'content_tpl', ellipsis: true, render: (v: string) => v || '-' },
  {
    title: '状态',
    dataIndex: 'status',
    width: 90,
    render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>),
  },
  { title: '更新时间', dataIndex: 'updated_at', width: 180, render: (v: string) => v || '-' },
]

export default function TemplateManage() {
  return (
    <CrudPage<NotifyTemplateRow>
      title="通知模板"
      description="统一管理各渠道消息模板;占位符使用 {name} 形式,由业务侧填充"
      icon={<NotificationOutlined />}
      api={{
        list: (page, size) => notifyTemplateApi.list(page, size),
        save: (id, values) => notifyTemplateApi.save(id, values as Partial<NotifyTemplateRow>),
        remove: (id) => notifyTemplateApi.remove(id),
      }}
      columns={columns}
      createLabel="新建模板"
      fields={[
        { name: 'code', label: '模板编码', required: true, placeholder: '如:TKT_ASSIGNED', createOnly: true },
        { name: 'name', label: '模板名称', required: true },
        {
          name: 'channel',
          label: '渠道',
          type: 'select',
          initial: 'station',
          options: Object.entries(CHANNEL_LABEL).map(([value, label]) => ({ value, label })),
        },
        { name: 'title_tpl', label: '标题模板', placeholder: '如:工单 {ticket_no} 已指派给你' },
        { name: 'content_tpl', label: '正文模板', type: 'textarea', rows: 4 },
        { name: 'status', label: '状态', type: 'select', initial: 1, options: [{ label: '启用', value: 1 }, { label: '停用', value: 0 }] },
      ]}
    />
  )
}
