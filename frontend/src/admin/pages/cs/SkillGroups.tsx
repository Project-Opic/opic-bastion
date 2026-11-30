// 技能组(gopherforge 智能客服:技能组 + 分配策略 + 成员)。
import { Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { TeamOutlined } from '@ant-design/icons'
import CrudPage from '../../components/CrudPage'
import { csApi, type SkillGroupRow } from '../../../api/cs'

const STRATEGY: Record<string, string> = {
  round_robin: '轮询分配',
  least_busy: '最少会话优先',
  manual: '手工认领',
}

const columns: ColumnsType<SkillGroupRow> = [
  { title: '编码', dataIndex: 'code', width: 140 },
  { title: '名称', dataIndex: 'name', width: 160 },
  { title: '分配策略', dataIndex: 'strategy', width: 140, render: (v: string) => <Tag color="blue">{STRATEGY[v] ?? v}</Tag> },
  { title: '成员', dataIndex: 'members', ellipsis: true, render: (v: string) => v || '-' },
  { title: '进行中会话', dataIndex: 'active_count', width: 120 },
  { title: '状态', dataIndex: 'status', width: 90, render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>) },
  { title: '创建时间', dataIndex: 'created_at', width: 180 },
]

export default function SkillGroups() {
  return (
    <CrudPage<SkillGroupRow>
      title="技能组"
      description="按业务线划分坐席组,决定会话分配策略;成员为用户名逗号分隔"
      icon={<TeamOutlined />}
      api={{
        list: async () => {
          const rows = await csApi.skillGroups()
          return { list: rows ?? [], total: rows?.length ?? 0 }
        },
        save: (id, values) => csApi.saveSkillGroup(id, values as Partial<SkillGroupRow>),
        remove: (id) => csApi.removeSkillGroup(id),
      }}
      columns={columns}
      createLabel="新建技能组"
      fields={[
        { name: 'code', label: '编码', required: true, placeholder: '如:tech', createOnly: true },
        { name: 'name', label: '名称', required: true, placeholder: '如:技术支持组' },
        {
          name: 'strategy',
          label: '分配策略',
          type: 'select',
          initial: 'round_robin',
          options: Object.entries(STRATEGY).map(([value, label]) => ({ value, label })),
        },
        { name: 'members', label: '成员(用户名,逗号分隔)', placeholder: 'admin,agent01' },
        { name: 'status', label: '状态', type: 'select', initial: 1, options: [{ label: '启用', value: 1 }, { label: '停用', value: 0 }] },
      ]}
    />
  )
}
