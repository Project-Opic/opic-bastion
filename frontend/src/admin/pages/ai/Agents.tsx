// 智能体(gopherforge AI 与智能体:智能体定义 + 运行 + 运行记录)。
// 运行走 LLM(带知识库上下文);未配置模型账号时返回知识库检索结果并显式标注(不伪造模型输出)。
import { useCallback, useEffect, useState } from 'react'
import {
  Alert, Button, Card, Drawer, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tag, Typography, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { ApartmentOutlined, DeleteOutlined, EditOutlined, HistoryOutlined, PlayCircleOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons'
import { agentApi, type AgentRow, type AgentRunResult, type AgentRunRow } from '../../../api/ai'
import TableToolbar from '../../components/TableToolbar'

export default function Agents() {
  const [rows, setRows] = useState<AgentRow[]>([])
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [editId, setEditId] = useState(0)
  const [form] = Form.useForm()

  const [runTarget, setRunTarget] = useState<AgentRow | null>(null)
  const [input, setInput] = useState('')
  const [running, setRunning] = useState(false)
  const [result, setResult] = useState<AgentRunResult | null>(null)

  const [historyTarget, setHistoryTarget] = useState<AgentRow | null>(null)
  const [runs, setRuns] = useState<AgentRunRow[]>([])
  const [runsTotal, setRunsTotal] = useState(0)
  const [runsPage, setRunsPage] = useState(1)
  const [runsLoading, setRunsLoading] = useState(false)

  const load = useCallback(() => {
    setLoading(true)
    agentApi
      .list()
      .then((r) => setRows(r ?? []))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const openForm = (row?: AgentRow) => {
    setEditId(row?.id ?? 0)
    form.setFieldsValue(row ?? { code: '', name: '', description: '', model: '', system_prompt: '', tools: '[]', temperature: 0.7, status: 1 })
    setOpen(true)
  }

  const submit = async () => {
    const v = await form.validateFields()
    await agentApi.save(editId, v)
    message.success('已保存')
    setOpen(false)
    load()
  }

  const doRun = async () => {
    if (!runTarget || !input.trim()) return
    setRunning(true)
    setResult(null)
    try {
      const r = await agentApi.run(runTarget.id, input.trim())
      setResult(r)
      load()
    } finally {
      setRunning(false)
    }
  }

  const loadRuns = (agentId: number, p: number) => {
    setRunsLoading(true)
    agentApi
      .runs(agentId, p, 10)
      .then((r) => {
        setRuns(r.list ?? [])
        setRunsTotal(r.total ?? 0)
      })
      .finally(() => setRunsLoading(false))
  }

  const columns: ColumnsType<AgentRow> = [
    { title: '编码', dataIndex: 'code', width: 150 },
    { title: '名称', dataIndex: 'name', width: 160 },
    { title: '描述', dataIndex: 'description', ellipsis: true, render: (v: string) => v || '-' },
    { title: '模型', dataIndex: 'model', width: 150, render: (v: string) => (v ? <code>{v}</code> : <span style={{ opacity: 0.5 }}>账号默认</span>) },
    { title: '温度', dataIndex: 'temperature', width: 80 },
    { title: '运行次数', dataIndex: 'run_count', width: 100 },
    { title: '最近运行', dataIndex: 'last_run_at', width: 170, render: (v: string) => v || '-' },
    { title: '状态', dataIndex: 'status', width: 90, render: (v: number) => (v === 1 ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>) },
    {
      title: '操作',
      width: 190,
      fixed: 'right',
      render: (_: unknown, row) => (
        <Space size={2}>
          <Button size="small" type="text" icon={<PlayCircleOutlined />} onClick={() => { setRunTarget(row); setResult(null); setInput('') }}>运行</Button>
          <Button size="small" type="text" icon={<HistoryOutlined />} title="运行记录" onClick={() => { setHistoryTarget(row); setRunsPage(1); loadRuns(row.id, 1) }} />
          <Button size="small" type="text" icon={<EditOutlined />} title="编辑" onClick={() => openForm(row)} />
          <Popconfirm title="删除智能体及运行记录？" onConfirm={async () => { await agentApi.remove(row.id); message.success('已删除'); load() }}>
            <Button size="small" type="text" danger icon={<DeleteOutlined />} title="删除" />
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="智能体"
        total={rows.length}
        icon={<ApartmentOutlined />}
        description="智能体 = 系统提示词 + 模型 + 工具白名单 + 知识库上下文;运行结果与用量均落库"
        extra={
          <Space>
            <Button icon={<ReloadOutlined />} loading={loading} onClick={load}>刷新</Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => openForm()}>新建智能体</Button>
          </Space>
        }
      />
      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<AgentRow>
          rowKey="id"
          size="middle"
          loading={loading}
          columns={columns}
          dataSource={rows}
          scroll={{ x: 'max-content' }}
          pagination={false}
        />
      </Card>

      <Modal title={editId ? '编辑智能体' : '新建智能体'} open={open} onCancel={() => setOpen(false)} onOk={submit} destroyOnHidden width={680}>
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Space style={{ width: '100%' }} size={12}>
            <Form.Item name="code" label="编码" rules={[{ required: true }, { pattern: /^[a-z0-9-]{2,64}$/, message: '小写字母/数字/中划线' }]} style={{ width: 240 }}>
              <Input disabled={editId !== 0} placeholder="如:ticket-triager" />
            </Form.Item>
            <Form.Item name="name" label="名称" rules={[{ required: true }]} style={{ width: 240 }}>
              <Input placeholder="如:工单分诊" />
            </Form.Item>
            <Form.Item name="temperature" label="温度" style={{ width: 120 }}>
              <InputNumber min={0} max={2} step={0.1} style={{ width: '100%' }} />
            </Form.Item>
          </Space>
          <Form.Item name="description" label="描述">
            <Input />
          </Form.Item>
          <Form.Item name="model" label="模型" extra="留空使用账号默认模型">
            <Input placeholder="如:gpt-4o-mini" />
          </Form.Item>
          <Form.Item name="system_prompt" label="系统提示词">
            <Input.TextArea rows={4} placeholder="定义智能体角色、边界与输出格式" />
          </Form.Item>
          <Form.Item name="tools" label="工具白名单(JSON 数组)" extra='如 ["ticket_read"];后端仅做记录,不执行任意工具'>
            <Input.TextArea rows={2} placeholder='["ticket_read"]' />
          </Form.Item>
          <Form.Item name="status" label="状态">
            <Select options={[{ label: '启用', value: 1 }, { label: '停用', value: 0 }]} />
          </Form.Item>
        </Form>
      </Modal>

      <Drawer
        title={`运行智能体 · ${runTarget?.name ?? ''}`}
        open={!!runTarget}
        onClose={() => setRunTarget(null)}
        width={640}
        extra={<Button type="primary" icon={<PlayCircleOutlined />} loading={running} onClick={doRun}>运行</Button>}
      >
        <Input.TextArea rows={5} value={input} onChange={(e) => setInput(e.target.value)} placeholder="输入任务/问题,如:客户申请被驳回后如何重新提交?" />
        {result && (
          <div style={{ marginTop: 16 }}>
            <Space wrap size={4} style={{ marginBottom: 8 }}>
              <Tag color={result.used_llm ? 'green' : 'orange'}>{result.used_llm ? 'LLM 应答' : '知识库检索降级'}</Tag>
              <Tag>模型 {result.model}</Tag>
              <Tag>约 {result.tokens} tokens</Tag>
              <Tag>{result.duration_ms} ms</Tag>
            </Space>
            {!result.used_llm && (
              <Alert
                style={{ marginBottom: 8 }}
                type="info"
                showIcon
                message="未配置可用 AI 模型账号,本次返回知识库检索结果"
                description="在「AI 模型配置」添加账号后,智能体将使用大模型基于知识库作答。"
              />
            )}
            <Card size="small" title="输出">
              <Typography.Paragraph style={{ whiteSpace: 'pre-wrap', marginBottom: 0 }}>{result.answer}</Typography.Paragraph>
            </Card>
            {result.references?.length > 0 && (
              <Card size="small" title="引用分块" style={{ marginTop: 12 }}>
                {result.references.map((r, i) => (
                  <div key={`${r.doc_id}-${r.seq}-${i}`} style={{ marginBottom: 8 }}>
                    <Tag color="blue">{r.title} · #{r.seq}</Tag>
                    <span style={{ opacity: 0.75 }}>{String(r.content).slice(0, 160)}…</span>
                  </div>
                ))}
              </Card>
            )}
          </div>
        )}
      </Drawer>

      <Drawer title={`运行记录 · ${historyTarget?.name ?? ''}`} open={!!historyTarget} onClose={() => setHistoryTarget(null)} width={760}>
        <Table<AgentRunRow>
          rowKey="id"
          size="small"
          loading={runsLoading}
          dataSource={runs}
          pagination={{
            current: runsPage,
            pageSize: 10,
            total: runsTotal,
            showSizeChanger: false,
            onChange: (p) => {
              setRunsPage(p)
              if (historyTarget) loadRuns(historyTarget.id, p)
            },
          }}
          columns={[
            { title: '时间', dataIndex: 'created_at', width: 160 },
            { title: '输入', dataIndex: 'input', ellipsis: true },
            { title: '输出', dataIndex: 'output', ellipsis: true },
            { title: 'tokens', dataIndex: 'tokens', width: 90 },
            { title: '耗时(ms)', dataIndex: 'duration_ms', width: 100 },
            { title: '操作人', dataIndex: 'created_by', width: 110 },
          ]}
        />
      </Drawer>
    </div>
  )
}
