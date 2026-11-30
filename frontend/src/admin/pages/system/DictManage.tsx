// 字典管理(gopherforge 系统管理:字典类型 + 条目两栏)。
// 左栏维护类型,右栏维护该类型下的条目(标签/值/颜色/排序)。
import { useCallback, useEffect, useState } from 'react'
import {
  Button, Card, Col, Form, Input, InputNumber, Modal, Popconfirm, Row, Select, Space, Table, Tag, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { DatabaseOutlined, DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons'
import { dictApi, type DictItemRow, type DictTypeRow } from '../../../api/org'
import TableToolbar from '../../components/TableToolbar'

export default function DictManage() {
  const [types, setTypes] = useState<DictTypeRow[]>([])
  const [active, setActive] = useState<string>('')
  const [items, setItems] = useState<DictItemRow[]>([])
  const [loading, setLoading] = useState(false)
  const [typeOpen, setTypeOpen] = useState(false)
  const [itemOpen, setItemOpen] = useState(false)
  const [editTypeId, setEditTypeId] = useState(0)
  const [editItemId, setEditItemId] = useState(0)
  const [typeForm] = Form.useForm()
  const [itemForm] = Form.useForm()

  const loadTypes = useCallback(async () => {
    const rows = await dictApi.types()
    setTypes(rows ?? [])
    if (!active && rows?.length) setActive(rows[0].code)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const loadItems = useCallback(async (code: string) => {
    if (!code) {
      setItems([])
      return
    }
    setLoading(true)
    try {
      setItems((await dictApi.items(code)) ?? [])
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadTypes()
  }, [loadTypes])

  useEffect(() => {
    loadItems(active)
  }, [active, loadItems])

  const saveType = async () => {
    const v = await typeForm.validateFields()
    await dictApi.saveType(editTypeId, v)
    message.success('已保存')
    setTypeOpen(false)
    await loadTypes()
    if (!active) setActive(v.code)
  }

  const saveItem = async () => {
    const v = await itemForm.validateFields()
    await dictApi.saveItem(editItemId, { ...v, type_code: active })
    message.success('已保存')
    setItemOpen(false)
    loadItems(active)
  }

  const typeColumns: ColumnsType<DictTypeRow> = [
    {
      title: '字典类型',
      dataIndex: 'name',
      render: (v: string, row) => (
        <a onClick={() => setActive(row.code)} style={{ fontWeight: row.code === active ? 600 : 400 }}>
          {v}
          <span style={{ opacity: 0.55, marginLeft: 6, fontSize: 12 }}>{row.code}</span>
        </a>
      ),
    },
    { title: '条目', dataIndex: 'item_count', width: 60 },
    {
      title: '',
      width: 80,
      render: (_: unknown, row) => (
        <Space size={0}>
          <Button
            size="small"
            type="text"
            icon={<EditOutlined />}
            onClick={() => {
              setEditTypeId(row.id)
              typeForm.setFieldsValue(row)
              setTypeOpen(true)
            }}
          />
          <Popconfirm
            title="删除类型及全部条目？"
            onConfirm={async () => {
              await dictApi.removeType(row.id)
              message.success('已删除')
              if (row.code === active) setActive('')
              loadTypes()
            }}
          >
            <Button size="small" type="text" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const itemColumns: ColumnsType<DictItemRow> = [
    { title: '标签', dataIndex: 'label', width: 180 },
    { title: '值', dataIndex: 'value', width: 180 },
    {
      title: '展示',
      dataIndex: 'tag_color',
      width: 120,
      render: (v: string, row) => <Tag color={v || undefined}>{row.label}</Tag>,
    },
    { title: '排序', dataIndex: 'sort_order', width: 80 },
    {
      title: '状态',
      dataIndex: 'status',
      width: 90,
      render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>),
    },
    {
      title: '操作',
      width: 110,
      render: (_: unknown, row) => (
        <Space size={0}>
          <Button
            size="small"
            type="text"
            icon={<EditOutlined />}
            onClick={() => {
              setEditItemId(row.id)
              itemForm.setFieldsValue(row)
              setItemOpen(true)
            }}
          />
          <Popconfirm
            title="删除该条目？"
            onConfirm={async () => {
              await dictApi.removeItem(row.id)
              message.success('已删除')
              loadItems(active)
            }}
          >
            <Button size="small" type="text" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="字典管理"
        total={types.length}
        icon={<DatabaseOutlined />}
        description="统一维护下拉选项与状态映射;客户状态/工单状态/告警级别已内置"
        extra={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setEditTypeId(0)
              typeForm.resetFields()
              typeForm.setFieldsValue({ status: 1 })
              setTypeOpen(true)
            }}
          >
            新建字典
          </Button>
        }
      />
      <Row gutter={16} style={{ marginTop: 12 }}>
        <Col xs={24} lg={8}>
          <Card title="字典类型" size="small" styles={{ body: { padding: 0 } }}>
            <Table<DictTypeRow>
              rowKey="id"
              size="small"
              columns={typeColumns}
              dataSource={types}
              pagination={false}
              onRow={(row) => ({ onClick: () => setActive(row.code), style: { cursor: 'pointer' } })}
            />
          </Card>
        </Col>
        <Col xs={24} lg={16}>
          <Card
            size="small"
            title={`字典条目${active ? ` · ${active}` : ''}`}
            extra={
              <Button
                size="small"
                type="primary"
                icon={<PlusOutlined />}
                disabled={!active}
                onClick={() => {
                  setEditItemId(0)
                  itemForm.resetFields()
                  itemForm.setFieldsValue({ sort_order: 0, status: 1 })
                  setItemOpen(true)
                }}
              >
                新建条目
              </Button>
            }
            styles={{ body: { padding: 0 } }}
          >
            <Table<DictItemRow>
              rowKey="id"
              size="small"
              loading={loading}
              columns={itemColumns}
              dataSource={items}
              pagination={false}
              locale={{ emptyText: active ? '该字典暂无条目' : '请先选择左侧字典类型' }}
            />
          </Card>
        </Col>
      </Row>

      <Modal title={editTypeId ? '编辑字典类型' : '新建字典类型'} open={typeOpen} onCancel={() => setTypeOpen(false)} onOk={saveType} destroyOnHidden>
        <Form form={typeForm} layout="vertical" style={{ marginTop: 12 }}>
          <Form.Item name="code" label="字典编码" rules={[{ required: true }, { pattern: /^[a-z0-9_]{2,64}$/, message: '小写字母/数字/下划线' }]}>
            <Input placeholder="如:ticket_status" disabled={editTypeId !== 0} />
          </Form.Item>
          <Form.Item name="name" label="字典名称" rules={[{ required: true }]}>
            <Input placeholder="如:工单状态" />
          </Form.Item>
          <Form.Item name="status" label="状态">
            <Select options={[{ label: '启用', value: 1 }, { label: '停用', value: 0 }]} />
          </Form.Item>
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal title={editItemId ? '编辑条目' : '新建条目'} open={itemOpen} onCancel={() => setItemOpen(false)} onOk={saveItem} destroyOnHidden>
        <Form form={itemForm} layout="vertical" style={{ marginTop: 12 }}>
          <Form.Item name="label" label="标签" rules={[{ required: true }]}>
            <Input placeholder="如:已解决" />
          </Form.Item>
          <Form.Item name="value" label="值" rules={[{ required: true }]}>
            <Input placeholder="如:resolved" />
          </Form.Item>
          <Form.Item name="tag_color" label="标签颜色">
            <Input placeholder="如:success / processing / red(antd Tag color)" />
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
