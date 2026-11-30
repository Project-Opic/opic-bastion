// 租户套餐(gopherforge 系统管理:权限范围 + 用户上限 + 存储配额 + 价格)。
import { Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { AppstoreOutlined } from '@ant-design/icons'
import CrudPage from '../../components/CrudPage'
import { tenantPackageApi, type TenantPackageRow } from '../../../api/tenant'

const PLAN: Record<string, { color: string; label: string }> = {
  free: { color: 'default', label: '基础版' },
  pro: { color: 'blue', label: '专业版' },
  enterprise: { color: 'gold', label: '旗舰版' },
}

const columns: ColumnsType<TenantPackageRow> = [
  { title: '编码', dataIndex: 'code', width: 140 },
  { title: '套餐名称', dataIndex: 'name', width: 150 },
  { title: '计费方案', dataIndex: 'plan', width: 110, render: (v: string) => <Tag color={PLAN[v]?.color}>{PLAN[v]?.label ?? v}</Tag> },
  { title: '用户上限', dataIndex: 'user_limit', width: 100, render: (v: number) => (v > 0 ? `${v} 人` : '不限') },
  {
    title: '存储配额',
    dataIndex: 'storage_quota_mb',
    width: 120,
    render: (v: number) => (v > 0 ? (v >= 1024 ? `${(v / 1024).toFixed(v % 1024 ? 1 : 0)} GB` : `${v} MB`) : '不限'),
  },
  {
    title: '月费',
    dataIndex: 'price_monthly',
    width: 110,
    render: (v: number) => (v > 0 ? `¥${Number(v).toLocaleString()}` : '免费'),
  },
  {
    title: '权限范围',
    dataIndex: 'permission_codes',
    ellipsis: true,
    render: (v: string) =>
      v ? <span style={{ fontSize: 12, opacity: 0.8 }}>{v.split(',').length} 项权限</span> : <Tag color="green">不限</Tag>,
  },
  { title: '在用租户', dataIndex: 'tenant_count', width: 100 },
  { title: '状态', dataIndex: 'status', width: 90, render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>) },
  { title: '备注', dataIndex: 'remark', ellipsis: true, render: (v: string) => v || '-' },
]

export default function TenantPackages() {
  return (
    <CrudPage<TenantPackageRow>
      title="租户套餐"
      description="套餐约束租户可分配的权限范围与资源上限;被租户引用时不可删除"
      icon={<AppstoreOutlined />}
      api={{
        list: async () => {
          const rows = await tenantPackageApi.list()
          return { list: rows ?? [], total: rows?.length ?? 0 }
        },
        save: (id, values) => tenantPackageApi.save(id, values as Partial<TenantPackageRow>),
        remove: (id) => tenantPackageApi.remove(id),
      }}
      columns={columns}
      createLabel="新建套餐"
      fields={[
        { name: 'code', label: '套餐编码', required: true, placeholder: '如:pkg-pro', createOnly: true },
        { name: 'name', label: '套餐名称', required: true, placeholder: '如:专业版' },
        {
          name: 'plan',
          label: '计费方案',
          type: 'select',
          initial: 'pro',
          options: Object.entries(PLAN).map(([value, v]) => ({ value, label: v.label })),
        },
        { name: 'user_limit', label: '用户上限(0=不限)', type: 'number', min: 0, max: 100000, initial: 0 },
        { name: 'storage_quota_mb', label: '存储配额 MB(0=不限)', type: 'number', min: 0, max: 1048576, initial: 0 },
        { name: 'price_monthly', label: '月费(元)', type: 'number', min: 0, initial: 0 },
        { name: 'permission_codes', label: '权限码(逗号分隔,空=不限)', type: 'textarea', rows: 3, placeholder: 'customer:save,customer:query' },
        { name: 'remark', label: '备注', type: 'textarea', rows: 2 },
        { name: 'status', label: '状态', type: 'select', initial: 1, options: [{ label: '启用', value: 1 }, { label: '停用', value: 0 }] },
      ]}
    />
  )
}
