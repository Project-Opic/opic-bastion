// 通用 CRUD 页骨架:列表 + 新建/编辑弹窗 + 删除确认。
// 用于结构简单的实体(岗位/字典/通知模板/敏感词/工单/技能组/站点/智能体/配额/知识库文档),
// 复杂交互页面(坐席工作台/监控看板/统计报表)单独实现。
import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { Button, Card, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Switch, Table, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons'
import TableToolbar from './TableToolbar'

export interface CrudField {
  name: string
  label: string
  type?: 'text' | 'textarea' | 'number' | 'select' | 'switch'
  options?: { label: string; value: string | number }[]
  required?: boolean
  placeholder?: string
  rows?: number
  min?: number
  max?: number
  /** 仅新建时可编辑(编辑态禁用) */
  createOnly?: boolean
  initial?: unknown
  span?: number
}

export interface CrudApi<T> {
  list: (page: number, size: number) => Promise<{ list: T[]; total: number }>
  save: (id: number, values: Record<string, unknown>) => Promise<unknown>
  remove?: (id: number) => Promise<unknown>
}

interface CrudPageProps<T> {
  title: string
  description?: string
  rowKey?: string
  api: CrudApi<T>
  columns: ColumnsType<T>
  fields: CrudField[]
  createLabel?: string
  pageSize?: number
  extra?: ReactNode
  icon?: ReactNode
  /** 编辑前转换行数据到表单值 */
  toFormValues?: (row: T) => Record<string, unknown>
  /** 表格上方额外内容 */
  children?: ReactNode
}

export default function CrudPage<T extends Record<string, any>>({
  title,
  description,
  rowKey = 'id',
  api,
  columns,
  fields,
  createLabel = '新建',
  pageSize = 15,
  extra,
  icon,
  toFormValues,
  children,
}: CrudPageProps<T>) {
  const [rows, setRows] = useState<T[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [editId, setEditId] = useState(0)
  const [saving, setSaving] = useState(false)
  const [form] = Form.useForm()

  const load = useCallback(
    (p: number) => {
      setLoading(true)
      api
        .list(p, pageSize)
        .then((r) => {
          setRows((r?.list ?? []) as T[])
          setTotal(r?.total ?? 0)
        })
        .catch(() => setRows([]))
        .finally(() => setLoading(false))
    },
    [api, pageSize],
  )

  useEffect(() => {
    load(1)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const openForm = (row?: T) => {
    const id = row ? Number(row[rowKey] ?? 0) : 0
    setEditId(id)
    const base: Record<string, unknown> = {}
    for (const f of fields) {
      base[f.name] = f.initial ?? (f.type === 'number' ? 0 : f.type === 'switch' ? 1 : '')
    }
    const values = row ? { ...base, ...(toFormValues ? toFormValues(row) : pickFields(row, fields)) } : base
    form.setFieldsValue(values)
    setOpen(true)
  }

  const submit = async () => {
    const values = await form.validateFields()
    setSaving(true)
    try {
      await api.save(editId, values)
      message.success(editId ? '已保存' : '已创建')
      setOpen(false)
      load(editId ? page : 1)
      if (!editId) setPage(1)
    } finally {
      setSaving(false)
    }
  }

  const remove = async (row: T) => {
    if (!api.remove) return
    await api.remove(Number(row[rowKey]))
    message.success('已删除')
    load(page)
  }

  const actionColumn: ColumnsType<T>[number] | null = api.remove
    ? {
        title: '操作',
        width: 110,
        fixed: 'right' as const,
        render: (_: unknown, row: T) => (
          <Space size={4}>
            <Button size="small" type="text" icon={<EditOutlined />} aria-label="编辑" onClick={() => openForm(row)} />
            <Popconfirm title="确认删除？" okText="删除" cancelText="取消" onConfirm={() => remove(row)}>
              <Button size="small" type="text" danger icon={<DeleteOutlined />} aria-label="删除" />
            </Popconfirm>
          </Space>
        ),
      }
    : null

  const mergedColumns = useMemo(
    () => (actionColumn ? [...columns, actionColumn] : columns),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [columns],
  )

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title={title}
        total={total}
        icon={icon}
        description={description}
        extra={
          <Space>
            {extra}
            <Button type="primary" icon={<PlusOutlined />} onClick={() => openForm()}>
              {createLabel}
            </Button>
          </Space>
        }
      />
      {children}
      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<T>
          rowKey={rowKey}
          size="middle"
          loading={loading}
          columns={mergedColumns}
          dataSource={rows}
          scroll={{ x: 'max-content' }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: false,
            showTotal: (t) => `共 ${t} 条`,
            onChange: (p) => {
              setPage(p)
              load(p)
            },
          }}
        />
      </Card>

      <Modal
        title={editId ? `编辑${title}` : createLabel}
        open={open}
        onCancel={() => setOpen(false)}
        onOk={submit}
        confirmLoading={saving}
        destroyOnHidden
        width={640}
      >
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          {fields.map((f) => {
            const rules = f.required ? [{ required: true, message: `请填写${f.label}` }] : undefined
            if (f.type === 'select') {
              return (
                <Form.Item key={f.name} name={f.name} label={f.label} rules={rules}>
                  <Select options={f.options} placeholder={f.placeholder ?? `请选择${f.label}`} allowClear />
                </Form.Item>
              )
            }
            if (f.type === 'textarea') {
              return (
                <Form.Item key={f.name} name={f.name} label={f.label} rules={rules}>
                  <Input.TextArea rows={f.rows ?? 4} placeholder={f.placeholder} />
                </Form.Item>
              )
            }
            if (f.type === 'number') {
              return (
                <Form.Item key={f.name} name={f.name} label={f.label} rules={rules}>
                  <InputNumber min={f.min} max={f.max} style={{ width: '100%' }} placeholder={f.placeholder} />
                </Form.Item>
              )
            }
            if (f.type === 'switch') {
              return (
                <Form.Item key={f.name} name={f.name} label={f.label} valuePropName="checked" getValueFromEvent={(v) => (v ? 1 : 0)}>
                  <Switch />
                </Form.Item>
              )
            }
            return (
              <Form.Item key={f.name} name={f.name} label={f.label} rules={rules}>
                <Input placeholder={f.placeholder} disabled={f.createOnly && editId !== 0} />
              </Form.Item>
            )
          })}
        </Form>
      </Modal>
    </div>
  )
}

function pickFields<T extends Record<string, any>>(row: T, fields: CrudField[]) {
  const out: Record<string, unknown> = {}
  for (const f of fields) out[f.name] = row[f.name]
  return out
}
