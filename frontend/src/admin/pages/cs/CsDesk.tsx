// 坐席工作台(gopherforge 智能客服:会话列表 + 对话窗口 + 回复/认领/结束/评分)。
// 回复经后端敏感词过滤后落库;命中时前端明确提示命中词(便于坐席改写)。
import { useCallback, useEffect, useRef, useState } from 'react'
import {
  Alert, Avatar, Badge, Button, Card, Col, Empty, Input, Row, Segmented, Space, Spin, Tag, Tooltip, message,
} from 'antd'
import { CheckOutlined, CloseCircleOutlined, MessageOutlined, ReloadOutlined, SendOutlined, StarOutlined, UserSwitchOutlined } from '@ant-design/icons'
import { csApi, type ConversationRow, type MessageRow } from '../../../api/cs'
import TableToolbar from '../../components/TableToolbar'

const STATUS: Record<string, { color: string; label: string }> = {
  waiting: { color: 'orange', label: '等待接入' },
  active: { color: 'processing', label: '会话中' },
  closed: { color: 'default', label: '已结束' },
}

export default function CsDesk() {
  const [status, setStatus] = useState('')
  const [rows, setRows] = useState<ConversationRow[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [current, setCurrent] = useState<number | null>(null)
  const [detail, setDetail] = useState<{ conversation: ConversationRow; messages: MessageRow[] } | null>(null)
  const [detailLoading, setDetailLoading] = useState(false)
  const [draft, setDraft] = useState('')
  const [sending, setSending] = useState(false)
  const [hits, setHits] = useState<string[]>([])
  const listRef = useRef<HTMLDivElement>(null)

  const load = useCallback(
    (s = status) => {
      setLoading(true)
      csApi
        .conversations(1, 50, s)
        .then((r) => {
          setRows(r.list ?? [])
          setTotal(r.total ?? 0)
          if (!current && r.list?.length) setCurrent(r.list[0].id)
        })
        .finally(() => setLoading(false))
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [status],
  )

  useEffect(() => {
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const loadDetail = useCallback((id: number) => {
    setDetailLoading(true)
    csApi
      .conversation(id)
      .then((r) => setDetail(r))
      .catch(() => setDetail(null))
      .finally(() => setDetailLoading(false))
  }, [])

  useEffect(() => {
    if (current) loadDetail(current)
  }, [current, loadDetail])

  useEffect(() => {
    if (listRef.current) listRef.current.scrollTop = listRef.current.scrollHeight
  }, [detail])

  const reply = async () => {
    if (!current || !draft.trim()) return
    setSending(true)
    try {
      const r = await csApi.reply(current, draft.trim())
      setHits(r.hits ?? [])
      setDraft('')
      if (r.masked) message.warning(`内容命中敏感词(${r.hits.join('、')}),已脱敏后发送`)
      loadDetail(current)
      load()
    } finally {
      setSending(false)
    }
  }

  const act = async (fn: () => Promise<unknown>, tip: string) => {
    if (!current) return
    await fn()
    message.success(tip)
    loadDetail(current)
    load()
  }

  const conv = detail?.conversation

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="坐席工作台"
        total={total}
        icon={<MessageOutlined />}
        description="在线会话接待:认领/回复/结束会话;回复内容自动过敏感词"
        extra={
          <Space>
            <Segmented
              size="small"
              value={status || 'all'}
              onChange={(v) => {
                const s = String(v) === 'all' ? '' : String(v)
                setStatus(s)
                setCurrent(null)
                setDetail(null)
                load(s)
              }}
              options={[
                { label: '全部', value: 'all' },
                { label: '等待接入', value: 'waiting' },
                { label: '会话中', value: 'active' },
                { label: '已结束', value: 'closed' },
              ]}
            />
            <Button icon={<ReloadOutlined />} loading={loading} onClick={() => { load(); if (current) loadDetail(current) }}>刷新</Button>
          </Space>
        }
      />

      <Row gutter={12} style={{ marginTop: 12 }}>
        <Col xs={24} lg={9}>
          <Card size="small" styles={{ body: { padding: 0, maxHeight: 620, overflow: 'auto' } }}>
            {loading && rows.length === 0 ? (
              <div style={{ padding: 40, textAlign: 'center' }}><Spin /></div>
            ) : rows.length === 0 ? (
              <Empty style={{ padding: 40 }} description="暂无会话" image={Empty.PRESENTED_IMAGE_SIMPLE} />
            ) : (
              rows.map((r) => (
                <div
                  key={r.id}
                  onClick={() => setCurrent(r.id)}
                  style={{
                    padding: '10px 12px',
                    cursor: 'pointer',
                    borderBottom: '1px solid rgba(148,163,184,0.16)',
                    background: current === r.id ? 'rgba(99,102,241,0.10)' : undefined,
                  }}
                >
                  <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8 }}>
                    <span style={{ fontWeight: 600 }}>
                      {r.visitor_name || `访客 ${r.public_id.slice(0, 6)}`}
                      {r.unread_count > 0 && <Badge count={r.unread_count} size="small" style={{ marginLeft: 8 }} />}
                    </span>
                    <Tag color={STATUS[r.status]?.color}>{STATUS[r.status]?.label ?? r.status}</Tag>
                  </div>
                  <div style={{ fontSize: 12, opacity: 0.7, marginTop: 2, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {r.last_message_preview || '（暂无消息）'}
                  </div>
                  <div style={{ fontSize: 12, opacity: 0.55, marginTop: 2 }}>
                    {r.skill_group_name || '未分组'} · {r.agent_name || '未分配'} · {r.last_message_at || r.created_at}
                  </div>
                </div>
              ))
            )}
          </Card>
        </Col>

        <Col xs={24} lg={15}>
          <Card
            size="small"
            title={conv ? `${conv.visitor_name || `访客 ${conv.public_id.slice(0, 6)}`} · ${STATUS[conv.status]?.label ?? conv.status}` : '对话'}
            extra={
              conv && (
                <Space size={4}>
                  {conv.status !== 'closed' && (
                    <>
                      <Tooltip title="认领会话">
                        <Button size="small" icon={<UserSwitchOutlined />} onClick={() => act(() => csApi.assign(conv.id), '已认领')}>认领</Button>
                      </Tooltip>
                      <Tooltip title="结束会话">
                        <Button size="small" danger icon={<CloseCircleOutlined />} onClick={() => act(() => csApi.close(conv.id, '坐席结束'), '会话已结束')}>结束</Button>
                      </Tooltip>
                    </>
                  )}
                  <Tooltip title="访客评分(1-5)">
                    <Button
                      size="small"
                      icon={<StarOutlined />}
                      onClick={() => act(() => csApi.rate(conv.id, 5, '控制台补录评分'), '已评分')}
                    >
                      评分
                    </Button>
                  </Tooltip>
                </Space>
              )
            }
            styles={{ body: { padding: 12 } }}
          >
            {!conv ? (
              <Empty description="选择左侧会话开始接待" image={Empty.PRESENTED_IMAGE_SIMPLE} style={{ padding: 60 }} />
            ) : (
              <>
                <div ref={listRef} style={{ height: 420, overflow: 'auto', padding: 8, background: 'rgba(148,163,184,0.06)', borderRadius: 8 }}>
                  {detailLoading ? (
                    <div style={{ textAlign: 'center', paddingTop: 120 }}><Spin /></div>
                  ) : (
                    (detail?.messages ?? []).map((m) => {
                      const isAgent = m.sender_type === 'agent'
                      const isSystem = m.sender_type === 'system'
                      return (
                        <div key={m.id} style={{ display: 'flex', justifyContent: isAgent ? 'flex-end' : 'flex-start', marginBottom: 10 }}>
                          <div style={{ maxWidth: '72%' }}>
                            <div style={{ fontSize: 12, opacity: 0.6, marginBottom: 2, textAlign: isAgent ? 'right' : 'left' }}>
                              {m.sender_name || (isAgent ? '坐席' : isSystem ? '系统' : '访客')} · {m.created_at}
                            </div>
                            <div
                              style={{
                                padding: '8px 12px',
                                borderRadius: 10,
                                whiteSpace: 'pre-wrap',
                                wordBreak: 'break-word',
                                background: isAgent ? 'linear-gradient(135deg,#6366f1,#4f46e5)' : isSystem ? 'rgba(148,163,184,0.18)' : '#fff',
                                color: isAgent ? '#fff' : undefined,
                                boxShadow: '0 1px 2px rgba(15,23,42,0.08)',
                              }}
                            >
                              {m.content}
                            </div>
                          </div>
                        </div>
                      )
                    })
                  )}
                  {(detail?.messages ?? []).length === 0 && !detailLoading && (
                    <Empty description="暂无消息" image={Empty.PRESENTED_IMAGE_SIMPLE} style={{ paddingTop: 100 }} />
                  )}
                </div>

                {hits.length > 0 && (
                  <Alert
                    style={{ marginTop: 8 }}
                    type="warning"
                    showIcon
                    closable
                    onClose={() => setHits([])}
                    message={`上次回复命中敏感词:${hits.join('、')}(已脱敏) `}
                  />
                )}

                <div style={{ marginTop: 10, display: 'flex', gap: 8 }}>
                  <Input.TextArea
                    value={draft}
                    onChange={(e) => setDraft(e.target.value)}
                    placeholder={conv.status === 'closed' ? '会话已结束,无法回复' : '输入回复内容,Ctrl+Enter 发送'}
                    autoSize={{ minRows: 2, maxRows: 4 }}
                    disabled={conv.status === 'closed'}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
                        e.preventDefault()
                        reply()
                      }
                    }}
                  />
                  <Button type="primary" icon={<SendOutlined />} loading={sending} disabled={conv.status === 'closed'} onClick={reply} style={{ height: 'auto' }}>
                    发送
                  </Button>
                </div>

                <div style={{ marginTop: 8, fontSize: 12, opacity: 0.6 }}>
                  <Space size={12} wrap>
                    <span>渠道:{conv.channel}</span>
                    <span>技能组:{conv.skill_group_name || '-'}</span>
                    <span>坐席:{conv.agent_name || '未分配'}</span>
                    <span>
                      评分:
                      {conv.rating_score ? (
                        <Tag color={conv.rating_score >= 4 ? 'green' : 'orange'} icon={<CheckOutlined />}>
                          {conv.rating_score} 分
                        </Tag>
                      ) : (
                        '未评价'
                      )}
                    </span>
                  </Space>
                </div>
              </>
            )}
          </Card>
          <div style={{ marginTop: 8, fontSize: 12, opacity: 0.6 }}>
            <Avatar size={14} icon={<MessageOutlined />} style={{ marginRight: 6 }} />
            提示:敏感词规则在「敏感词」页维护;命中后回复内容中的词会被替换为 *。
          </div>
        </Col>
      </Row>
    </div>
  )
}
