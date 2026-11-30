// AI 助手(gopherforge AI 与智能体:AI 助手全页版)。
// 复用既有 /api/assistant/chat(LLM 优先、规则降级);展示模型来源与建议追问。
import { useEffect, useRef, useState } from 'react'
import { Alert, Avatar, Button, Card, Empty, Input, Select, Space, Spin, Tag } from 'antd'
import { RobotOutlined, SendOutlined, UserOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'
import { assistantApi } from '../../../api/assistant'
import TableToolbar from '../../components/TableToolbar'

interface Msg {
  id: number
  role: 'user' | 'assistant'
  text: string
  action?: string
  hints?: string[]
}

export default function AIAssistantPage() {
  const navigate = useNavigate()
  const [messages, setMessages] = useState<Msg[]>([])
  const [draft, setDraft] = useState('')
  const [loading, setLoading] = useState(false)
  const [models, setModels] = useState<{ accountId: number; label: string; models: string[]; defaultModel: string }[]>([])
  const [selected, setSelected] = useState<{ accountId: number; model: string }>({ accountId: 0, model: '' })
  const listRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    assistantApi
      .models()
      .then((r) => {
        const opts = (r.models ?? []).map((m) => ({
          accountId: m.account_id,
          label: `${m.account_name}(${m.provider})`,
          models: m.models ?? [],
          defaultModel: m.default_model ?? '',
        }))
        setModels(opts)
        if (opts.length) setSelected({ accountId: opts[0].accountId, model: opts[0].defaultModel })
      })
      .catch(() => setModels([]))
  }, [])

  useEffect(() => {
    if (listRef.current) listRef.current.scrollTop = listRef.current.scrollHeight
  }, [messages])

  const send = async (text?: string) => {
    const q = (text ?? draft).trim()
    if (!q || loading) return
    setDraft('')
    setMessages((m) => [...m, { id: Date.now(), role: 'user', text: q }])
    setLoading(true)
    try {
      const reply = await assistantApi.chat(q, selected.accountId, selected.model, 0)
      setMessages((m) => [...m, { id: Date.now() + 1, role: 'assistant', text: reply.answer, action: reply.action, hints: reply.hints }])
    } catch {
      setMessages((m) => [...m, { id: Date.now() + 1, role: 'assistant', text: '助理服务暂时不可用,请稍后重试。' }])
    } finally {
      setLoading(false)
    }
  }

  const activeModel = models.find((m) => m.accountId === selected.accountId)

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="AI 助手"
        icon={<RobotOutlined />}
        description="基于已配置模型账号的问答与操作指引;未配置模型时自动降级为规则应答"
        extra={
          <Space>
            <Select
              size="small"
              style={{ minWidth: 220 }}
              value={selected.accountId || undefined}
              placeholder="模型账号"
              onChange={(v) => {
                const m = models.find((x) => x.accountId === v)
                setSelected({ accountId: v, model: m?.defaultModel ?? '' })
              }}
              options={models.map((m) => ({ label: m.label, value: m.accountId }))}
            />
            <Select
              size="small"
              style={{ minWidth: 180 }}
              value={selected.model || undefined}
              placeholder="模型"
              onChange={(v) => setSelected((s) => ({ ...s, model: v }))}
              options={(activeModel?.models ?? []).map((m) => ({ label: m, value: m }))}
            />
          </Space>
        }
      />

      {models.length === 0 && (
        <Alert
          style={{ marginTop: 12 }}
          type="info"
          showIcon
          message="尚未配置 AI 模型账号"
          description="当前使用规则式应答;可在「AI 模型配置」中添加 OpenAI 兼容账号后启用大模型问答。"
          action={<Button size="small" onClick={() => navigate('/admin/ai-model-config')}>去配置</Button>}
        />
      )}

      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <div ref={listRef} style={{ height: 460, overflow: 'auto', padding: 16 }}>
          {messages.length === 0 ? (
            <Empty style={{ paddingTop: 80 }} image={Empty.PRESENTED_IMAGE_SIMPLE} description="试试:我有哪些待办?/ 审批怎么操作? / 客户申请进展?">
              <Space wrap>
                {['我有哪些待办？', '审批怎么操作？', '客户申请进展？'].map((q) => (
                  <Tag key={q} color="blue" style={{ cursor: 'pointer' }} onClick={() => send(q)}>{q}</Tag>
                ))}
              </Space>
            </Empty>
          ) : (
            messages.map((m) => (
              <div key={m.id} style={{ display: 'flex', gap: 10, marginBottom: 16, flexDirection: m.role === 'user' ? 'row-reverse' : 'row' }}>
                <Avatar icon={m.role === 'user' ? <UserOutlined /> : <RobotOutlined />} style={{ background: m.role === 'user' ? '#6366f1' : '#10b981', flexShrink: 0 }} />
                <div style={{ maxWidth: '76%' }}>
                  <div
                    style={{
                      padding: '10px 14px',
                      borderRadius: 12,
                      whiteSpace: 'pre-wrap',
                      background: m.role === 'user' ? 'linear-gradient(135deg,#6366f1,#4f46e5)' : 'rgba(148,163,184,0.12)',
                      color: m.role === 'user' ? '#fff' : undefined,
                    }}
                  >
                    {m.text}
                  </div>
                  {m.action && (
                    <Button size="small" type="link" onClick={() => navigate(m.action!)} style={{ paddingLeft: 0 }}>
                      前往 {m.action}
                    </Button>
                  )}
                  {m.hints && m.hints.length > 0 && (
                    <Space wrap size={4} style={{ marginTop: 4 }}>
                      {m.hints.map((h) => (
                        <Tag key={h} style={{ cursor: 'pointer' }} onClick={() => send(h)}>{h}</Tag>
                      ))}
                    </Space>
                  )}
                </div>
              </div>
            ))
          )}
          {loading && (
            <div style={{ textAlign: 'center', padding: 8 }}>
              <Spin size="small" /> <span style={{ opacity: 0.6, marginLeft: 8 }}>思考中…</span>
            </div>
          )}
        </div>
        <div style={{ padding: 12, borderTop: '1px solid rgba(148,163,184,0.16)', display: 'flex', gap: 8 }}>
          <Input.TextArea
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            autoSize={{ minRows: 2, maxRows: 4 }}
            placeholder="输入问题,Ctrl+Enter 发送"
            onKeyDown={(e) => {
              if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
                e.preventDefault()
                send()
              }
            }}
          />
          <Button type="primary" icon={<SendOutlined />} loading={loading} onClick={() => send()} style={{ height: 'auto' }}>
            发送
          </Button>
        </div>
      </Card>
    </div>
  )
}
