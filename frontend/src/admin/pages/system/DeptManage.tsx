// 部门管理(gopherforge 系统管理:部门树 + 负责人 + 人数)。
// 组织树由后端平铺数据在前端组装;删除受"有子部门/有用户"约束(后端校验)。
import { useCallback, useEffect, useMemo, useState } from 'react'
import { Button, Card, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { ApartmentOutlined, DeleteOutlined, EditOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons'
import { deptApi, type DeptRow } from '../../../api/org'
import TableToolbar from '../../components/TableToolbar'

interface DeptNode extends DeptRow {
  children?: DeptNode[]
}

function buildTree(rows: DeptRow[]): DeptNode[] {
  const map = new Map<number, DeptNode>()
  rows.forEach((r) => map.set(r.id, { ...r }))
  const roots: DeptNode[] = []
  map.forEach((node) => {
    const parent = map.get(node.parent_id)
    if (node.parent_id && parent) {
      parent.children = parent.children ?? []
      parent.children.push(node)
    } else {
      roots.push(node)
    }
  })
  return roots
}

export default function DeptManage() {
  const [rows, setRows] = useState<DeptRow[]>([])
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [editId, setEditId] = useState(0)
  const [form] = Form.useForm()

  const load = useCallback(() => {
    setLoading(true)
    deptApi
      .list()
      .then((r) => setRows(r ?? []))
      .catch(() => setRows([]))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const tree = useMemo(() => buildTree(rows), [rows])
  const parentOptions = useMemo(
    () => [{ label: '（顶级部门）', value: 0 }, ...rows.filter((r) => r.id !== editId).map((r) => ({ label: r.name, value: r.id }))],
    [rows, editId],
  )

  const openForm = (row?: DeptRow, parentId?: number) => {
    setEditId(row?.id ?? 0)
    form.setFieldsValue(
      row ?? { parent_id: parentId ?? 0, name: '', code: '', leader: '', phone: '', sort_order: 0, status: 1 },
    )
    setOpen(true)
  }

  const submit = async () => {
    const v = await form.validateFields()
    await deptApi.save(editId, v)
    message.success(editId ? '已保存' : '已创建')
    setOpen(false)
    load()
  }

  const columns: ColumnsType<DeptNode> = [
    { title: '部门名称', dataIndex: 'name', width: 260 },
    { title: '编码', dataIndex: 'code', width: 160 },
    { title: '负责人', dataIndex: 'leader', width: 120, render: (v: string) => v || '-' },
    { title: '联系电话', dataIndex: 'phone', width: 150, render: (v: string) => v || '-' },
    { title: '人数', dataIndex: 'user_count', width: 90 },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>),
    },
    { title: '排序', dataIndex: 'sort_order', width: 80 },
    {
      title: '操作',
      width: 150,
      fixed: 'right',
      render: (_: unknown, row: DeptNode) => (
        <Space size={2}>
          <Button size="small" type="text" icon={<PlusOutlined />} title="添加子部门" onClick={() => openForm(undefined, row.id)} />
          <Button size="small" type="text" icon={<EditOutlined />} title="编辑" onClick={() => openForm(row)} />
          <Popconfirm title="确认删除该部门？" onConfirm={async () => { await deptApi.remove(row.id); message.success('已删除'); load() }}>
            <Button size="small" type="text" danger icon={<DeleteOutlined />} title="删除" />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="部门管理"
        total={rows.length}
        icon={<ApartmentOutlined />}
        description="组织架构维护:支持多级部门、负责人与人数统计;部门下存在用户或子部门时不可删除"
        extra={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={load}>刷新</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => openForm()}>新建部门</Button>
          </Space>
        }
      />
      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<DeptNode>
          rowKey="id"
          size="middle"
          loading={loading}
          columns={columns}
          dataSource={tree}
          pagination={false}
          defaultExpandAllRows
          scroll={{ x: 'max-content' }}
        />
      </Card>

      <Modal
        title={editId ? '编辑部门' : '新建部门'}
        open={open}
        onCancel={() => setOpen(false)}
        onOk={submit}
        destroyOnHidden
        width={560}
      >
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Form.Item name="parent_id" label="上级部门">
            <Select options={parentOptions} />
          </Form.Item>
          <Form.Item name="name" label="部门名称" rules={[{ required: true, message: '请填写部门名称' }]}>
            <Input placeholder="如:技术研发部" />
          </Form.Item>
          <Form.Item
            name="code"
            label="部门编码"
            rules={[
              { required: true, message: '请填写部门编码' },
              { pattern: /^[a-z0-9_-]{2,64}$/i, message: '仅字母/数字/下划线/中划线,2-64 位' },
            ]}
          >
            <Input placeholder="如:rd" disabled={editId !== 0} />
          </Form.Item>
          <Form.Item name="leader" label="负责人">
            <Input placeholder="如:张经理" />
          </Form.Item>
          <Form.Item name="phone" label="联系电话">
            <Input placeholder="选填" />
          </Form.Item>
          <Form.Item name="sort_order" label="排序">
            <InputNumber min={0} max={9999} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="status" label="状态">
            <Select options={[{ label: '启用', value: 1 }, { label: '停用', value: 0 }]} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
