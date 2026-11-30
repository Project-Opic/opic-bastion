// 待补充知识(gopherforge 智能客服:未命中问题池 → 补充答案 → 沉淀知识库)。
// 标记"已补充"时后端会把问答写入 AI 知识库(ai_kb_doc/chunk),形成闭环。
import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Form, Input, Modal, Popconfirm, Segmented, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { BookOutlined, DeleteOutlined, EditOutlined, ReloadOutlined } from '@ant-design/icons'
import { csApi, type KbMissRow } from '../../../api/cs'
import TableToolbar from '../../components/TableToolbar'

const STATUS: Record<string, { color: string; label: string }> = {
  pending: { color: 'orange', label: '待补充' },
  done: { color: 'green', label: '已补充' },
  ignored: { color: 'default', label: '已忽略' },
}

export default function KbMisses() {
  const [status, setStatus] = useState('pending')
  const [rows, setRows] = useState<KbMissRow[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [current, setCurrent] = useState<KbMissRow | null>(null)
  const [form] = Form.useForm()

  const load = useCallback((p: number, s = status) => {
    setLoading(true)
    csApi
      .kbMisses(p, 15, s)
      .then((r) => {
        setRows(r.list ?? [])
        setTotal(r.total ?? 0)
      })
      .finally(() => setLoading(false))
  }, [status])

  useEffect(() => {
    load(1)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const submit = async () => {
    if (!current) return
    const v = await form.validateFields()
    await csApi.saveKbMiss(current.id, v.answer, 'done')
    message.success('已补充并沉淀到知识库')
    setCurrent(null)
    load(page)
  }

  const columns: ColumnsType<KbMissRow> = [
    { title: '未命中问题', dataIndex: 'question', ellipsis: true },
    { title: '提问次数', dataIndex: 'hit_count', width: 100, sorter: (a, b) => a.hit_count - b.hit_count },
    { title: '最近提问', dataIndex: 'last_asked_at', width: 170 },
    { title: '状态', dataIndex: 'status', width: 100, render: (v: string) => <Tag color={STATUS[v]?.color}>{STATUS[v]?.label ?? v}</Tag> },
    { title: '补充答案', dataIndex: 'answer', ellipsis: true, render: (v: string) => v || '-' },
    {
      title: '操作',
      width: 150,
      render: (_: unknown, row) => (
        <Space size={2}>
          <Button
            size="small"
            type="text"
            icon={<EditOutlined />}
            onClick={() => {
              setCurrent(row)
              form.setFieldsValue({ answer: row.answer ?? '' })
            }}
          >
            补充
          </Button>
          <Popconfirm title="忽略该问题？" onConfirm={async () => { await csApi.saveKbMiss(row.id, row.answer ?? '', 'ignored'); message.success('已忽略'); load(page) }}>
            <Button size="small" type="text">忽略</Button>
          </Popconfirm>
          <Popconfirm title="删除该记录？" onConfirm={async () => { await csApi.removeKbMiss(row.id); message.success('已删除'); load(page) }}>
            <Button size="small" type="text" danger icon={<DeleteOutlined />} />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="待补充知识"
        total={total}
        icon={<BookOutlined />}
        description="客服会话中未命中的问题池;补充答案后自动写入 AI 知识库,下次可被检索命中"
        extra={
          <Space>
            <Segmented
              size="small"
              value={status || 'all'}
              onChange={(v) => {
                const s = String(v) === 'all' ? '' : String(v)
                setStatus(s)
                setPage(1)
                load(1, s)
              }}
              options={[
                { label: '全部', value: 'all' },
                { label: '待补充', value: 'pending' },
                { label: '已补充', value: 'done' },
                { label: '已忽略', value: 'ignored' },
              ]}
            />
            <Button icon={<ReloadOutlined />} onClick={() => load(page)}>刷新</Button>
          </Space>
        }
      />
      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<KbMissRow>
          rowKey="id"
          size="middle"
          loading={loading}
          columns={columns}
          dataSource={rows}
          scroll={{ x: 'max-content' }}
          pagination={{ current: page, pageSize: 15, total, showSizeChanger: false, onChange: (p) => { setPage(p); load(p) } }}
        />
      </Card>

      <Modal
        title="补充知识答案"
        open={!!current}
        onCancel={() => setCurrent(null)}
        onOk={submit}
        destroyOnHidden
        width={640}
      >
        <div style={{ marginBottom: 8, opacity: 0.75 }}>问题:{current?.question}</div>
        <Form form={form} layout="vertical">
          <Form.Item name="answer" label="标准答案" rules={[{ required: true, message: '请填写标准答案' }]}>
            <Input.TextArea rows={6} placeholder="填写标准答复;提交后会写入知识库文档" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
