// AI 知识库(gopherforge AI 与智能体:文档入库/分块/检索测试)。
// 文档按 400 字切块入库;检索为词面打分(无向量库时的零依赖方案),供智能体运行引用。
import { useCallback, useEffect, useState } from 'react'
import {
  Alert, Button, Card, Drawer, Form, Input, Modal, Popconfirm, Space, Table, Tag, Typography, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { BookOutlined, DeleteOutlined, EditOutlined, EyeOutlined, PlusOutlined, ReloadOutlined, SearchOutlined } from '@ant-design/icons'
import { kbApi, type KbChunkRow, type KbDocRow, type KbHit } from '../../../api/ai'
import TableToolbar from '../../components/TableToolbar'

export default function Knowledge() {
  const [rows, setRows] = useState<KbDocRow[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [editId, setEditId] = useState(0)
  const [saving, setSaving] = useState(false)
  const [detail, setDetail] = useState<{ doc: KbDocRow; chunks: KbChunkRow[] } | null>(null)
  const [q, setQ] = useState('')
  const [hits, setHits] = useState<KbHit[] | null>(null)
  const [form] = Form.useForm()

  const load = useCallback((p: number) => {
    setLoading(true)
    kbApi
      .list(p, 15)
      .then((r) => {
        setRows(r.list ?? [])
        setTotal(r.total ?? 0)
      })
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load(1)
  }, [load])

  const openForm = async (row?: KbDocRow) => {
    setEditId(row?.id ?? 0)
    if (row) {
      const d = await kbApi.get(row.id)
      form.setFieldsValue({ title: d.doc.title, source: d.doc.source ?? '', content: d.doc.content ?? '' })
    } else {
      form.resetFields()
      form.setFieldsValue({ title: '', source: '', content: '' })
    }
    setOpen(true)
  }

  const submit = async () => {
    const v = await form.validateFields()
    setSaving(true)
    try {
      await kbApi.save(editId, v)
      message.success(editId ? '已保存并重新切块' : '已入库并切块')
      setOpen(false)
      load(page)
    } finally {
      setSaving(false)
    }
  }

  const search = async () => {
    if (!q.trim()) return
    setHits(await kbApi.search(q.trim(), 5))
  }

  const columns: ColumnsType<KbDocRow> = [
    { title: '标题', dataIndex: 'title', width: 260 },
    { title: '来源', dataIndex: 'source', width: 180, render: (v: string) => v || '-' },
    { title: '摘要', dataIndex: 'excerpt', ellipsis: true },
    { title: '分块数', dataIndex: 'chunk_count', width: 90 },
    { title: '状态', dataIndex: 'status', width: 90, render: (v: string) => <Tag color="green">{v}</Tag> },
    { title: '更新时间', dataIndex: 'updated_at', width: 170, render: (v: string) => v || '-' },
    {
      title: '操作',
      width: 140,
      fixed: 'right',
      render: (_: unknown, row) => (
        <Space size={2}>
          <Button size="small" type="text" icon={<EyeOutlined />} title="查看分块" onClick={async () => setDetail(await kbApi.get(row.id))} />
          <Button size="small" type="text" icon={<EditOutlined />} title="编辑" onClick={() => openForm(row)} />
          <Popconfirm title="删除文档及全部分块？" onConfirm={async () => { await kbApi.remove(row.id); message.success('已删除'); load(page) }}>
            <Button size="small" type="text" danger icon={<DeleteOutlined />} title="删除" />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="AI 知识库"
        total={total}
        icon={<BookOutlined />}
        description="文档入库后自动切块,供智能体运行与客服待补充知识沉淀使用"
        extra={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={() => load(page)}>刷新</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => openForm()}>新建文档</Button>
          </Space>
        }
      />

      <Card size="small" title="检索测试" style={{ marginTop: 12 }}>
        <Space.Compact style={{ width: '100%' }}>
          <Input value={q} onChange={(e) => setQ(e.target.value)} placeholder="输入问题,测试知识库命中情况" onPressEnter={search} />
          <Button type="primary" icon={<SearchOutlined />} onClick={search}>检索</Button>
        </Space.Compact>
        {hits && (
          <div style={{ marginTop: 10 }}>
            {hits.length === 0 ? (
              <Alert type="info" showIcon message="未命中任何分块" description="可补充相关文档,或在「待补充知识」中沉淀问答" />
            ) : (
              hits.map((h, i) => (
                <Card key={`${h.doc_id}-${h.seq}-${i}`} size="small" style={{ marginBottom: 8 }} title={`${i + 1}. 《${h.title}》 · 分块 ${h.seq} · 得分 ${h.score}`}>
                  <Typography.Paragraph style={{ marginBottom: 0, whiteSpace: 'pre-wrap' }}>{h.content}</Typography.Paragraph>
                </Card>
              ))
            )}
          </div>
        )}
      </Card>

      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<KbDocRow>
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
        title={editId ? '编辑文档' : '新建文档'}
        open={open}
        onCancel={() => setOpen(false)}
        onOk={submit}
        confirmLoading={saving}
        destroyOnHidden
        width={760}
      >
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Form.Item name="title" label="标题" rules={[{ required: true, message: '请填写标题' }]}>
            <Input maxLength={200} />
          </Form.Item>
          <Form.Item name="source" label="来源" extra="如 docs/ONBOARDING.md、客服待补充知识">
            <Input maxLength={120} />
          </Form.Item>
          <Form.Item name="content" label="正文" rules={[{ required: true, message: '请填写正文' }]}>
            <Input.TextArea rows={12} placeholder="粘贴文档正文,保存时按 400 字切块入库" />
          </Form.Item>
        </Form>
      </Modal>

      <Drawer title={detail?.doc.title} open={!!detail} onClose={() => setDetail(null)} width={720}>
        <div style={{ marginBottom: 12, opacity: 0.7 }}>
          共 {detail?.doc.chunk_count ?? 0} 个分块 · 来源 {detail?.doc.source || '-'}
        </div>
        {(detail?.chunks ?? []).map((c) => (
          <Card key={c.id} size="small" style={{ marginBottom: 8 }} title={`分块 ${c.seq} · ${c.tokens} tokens`}>
            <Typography.Paragraph style={{ marginBottom: 0, whiteSpace: 'pre-wrap' }}>{c.content}</Typography.Paragraph>
          </Card>
        ))}
      </Drawer>
    </div>
  )
}
