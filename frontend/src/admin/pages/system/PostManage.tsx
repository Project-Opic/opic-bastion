// 岗位管理(gopherforge 系统管理:岗位编码/名称/排序/状态)。
import { Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { IdcardOutlined } from '@ant-design/icons'
import CrudPage from '../../components/CrudPage'
import { postApi, type PostRow } from '../../../api/org'

const columns: ColumnsType<PostRow> = [
  { title: '岗位编码', dataIndex: 'code', width: 160 },
  { title: '岗位名称', dataIndex: 'name', width: 180 },
  { title: '排序', dataIndex: 'sort_order', width: 80 },
  {
    title: '状态',
    dataIndex: 'status',
    width: 100,
    render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>),
  },
  { title: '备注', dataIndex: 'remark', ellipsis: true, render: (v: string) => v || '-' },
  { title: '创建时间', dataIndex: 'created_at', width: 180 },
]

export default function PostManage() {
  return (
    <CrudPage<PostRow>
      title="岗位管理"
      description="岗位用于标识用户职务(部门经理/业务专员/客服坐席等),供审批节点与技能组引用"
      icon={<IdcardOutlined />}
      api={{
        list: (page, size) => postApi.list(page, size),
        save: (id, values) => postApi.save(id, values as Partial<PostRow>),
        remove: (id) => postApi.remove(id),
      }}
      columns={columns}
      createLabel="新建岗位"
      fields={[
        { name: 'code', label: '岗位编码', required: true, placeholder: '如:p-manager', createOnly: true },
        { name: 'name', label: '岗位名称', required: true, placeholder: '如:部门经理' },
        { name: 'sort_order', label: '排序', type: 'number', min: 0, max: 9999, initial: 0 },
        { name: 'status', label: '状态', type: 'select', initial: 1, options: [{ label: '启用', value: 1 }, { label: '停用', value: 0 }] },
        { name: 'remark', label: '备注', type: 'textarea', rows: 3 },
      ]}
    />
  )
}
