// 埋码站点(gopherforge 智能客服:站点标识 + 域名 + 渠道 + 欢迎语 + 接入代码)。
import { Tag, Typography, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { CopyOutlined, GlobalOutlined } from '@ant-design/icons'
import CrudPage from '../../components/CrudPage'
import { csApi, type SiteRow } from '../../../api/cs'

const CHANNEL: Record<string, string> = { web: 'Web', h5: 'H5', miniprogram: '小程序', app: 'App' }

const columns: ColumnsType<SiteRow> = [
  { title: '站点名称', dataIndex: 'name', width: 160 },
  {
    title: '站点标识',
    dataIndex: 'site_key',
    width: 220,
    render: (v: string) => (
      <Typography.Text
        code
        copyable={{ text: v, icon: [<CopyOutlined key="c" />, <CopyOutlined key="d" />], tooltips: ['复制', '已复制'] }}
      >
        {v}
      </Typography.Text>
    ),
  },
  { title: '域名', dataIndex: 'domain', width: 200, render: (v: string) => v || '-' },
  { title: '渠道', dataIndex: 'channel', width: 100, render: (v: string) => <Tag>{CHANNEL[v] ?? v}</Tag> },
  { title: '欢迎语', dataIndex: 'welcome', ellipsis: true, render: (v: string) => v || '-' },
  { title: '会话数', dataIndex: 'conversation_count', width: 90 },
  { title: '状态', dataIndex: 'status', width: 90, render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>) },
  {
    title: '接入',
    width: 100,
    render: (_: unknown, row) => (
      <a
        onClick={() => {
          const snippet = `<script src="/widget/im.js" data-site-key="${row.site_key}" async></script>`
          navigator.clipboard?.writeText(snippet).then(
            () => message.success('接入代码已复制'),
            () => message.info(snippet),
          )
        }}
      >
        复制代码
      </a>
    ),
  },
]

export default function CsSites() {
  return (
    <CrudPage<SiteRow>
      title="埋码站点"
      description="为每个接入站点分配唯一 site_key,用于会话归因与欢迎语下发"
      icon={<GlobalOutlined />}
      api={{
        list: async () => {
          const rows = await csApi.sites()
          return { list: rows ?? [], total: rows?.length ?? 0 }
        },
        save: (id, values) => csApi.saveSite(id, values as Partial<SiteRow>),
        remove: (id) => csApi.removeSite(id),
      }}
      columns={columns}
      createLabel="新建站点"
      fields={[
        { name: 'name', label: '站点名称', required: true },
        { name: 'site_key', label: '站点标识(留空自动生成)', placeholder: 'site-xxx' },
        { name: 'domain', label: '域名', placeholder: '如:opic-ai.ccoe.tech' },
        {
          name: 'channel',
          label: '渠道',
          type: 'select',
          initial: 'web',
          options: Object.entries(CHANNEL).map(([value, label]) => ({ value, label })),
        },
        { name: 'welcome', label: '欢迎语', type: 'textarea', rows: 2 },
        { name: 'status', label: '状态', type: 'select', initial: 1, options: [{ label: '启用', value: 1 }, { label: '停用', value: 0 }] },
      ]}
    />
  )
}
