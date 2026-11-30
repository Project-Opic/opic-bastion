// 低分会话(gopherforge 智能客服:评分 <= 3 的会话复盘)。
import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Rate, Space, Table, Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { ReloadOutlined, StarOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'
import { csApi, type ConversationRow } from '../../../api/cs'
import TableToolbar from '../../components/TableToolbar'

export default function LowRatings() {
  const navigate = useNavigate()
  const [rows, setRows] = useState<ConversationRow[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)

  const load = useCallback((p: number) => {
    setLoading(true)
    csApi
      .lowRatings(p, 15)
      .then((r) => {
        setRows(r.list ?? [])
        setTotal(r.total ?? 0)
      })
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load(1)
  }, [load])

  const columns: ColumnsType<ConversationRow> = [
    { title: '会话 ID', dataIndex: 'public_id', width: 150 },
    { title: '访客', dataIndex: 'visitor_name', width: 140, render: (v: string) => v || '-' },
    { title: '坐席', dataIndex: 'agent_name', width: 120, render: (v: string) => v || '未分配' },
    {
      title: '评分',
      dataIndex: 'rating_score',
      width: 160,
      render: (v: number) => <Rate disabled value={v} style={{ fontSize: 14 }} />,
    },
    { title: '评价内容', dataIndex: 'rating_comment', ellipsis: true, render: (v: string) => v || '-' },
    { title: '最后消息', dataIndex: 'last_message_preview', ellipsis: true, render: (v: string) => v || '-' },
    { title: '评价时间', dataIndex: 'rated_at', width: 170, render: (v: string) => v || '-' },
    {
      title: '复盘',
      width: 110,
      render: () => (
        <Tag color="orange" style={{ cursor: 'pointer' }} onClick={() => navigate('/admin/cs/desk')}>
          去工作台查看
        </Tag>
      ),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="低分会话"
        total={total}
        icon={<StarOutlined />}
        description="评分 ≤ 3 的会话集中复盘:结合坐席与最后消息定位服务质量问题"
        extra={<Button icon={<ReloadOutlined />} loading={loading} onClick={() => load(page)}>刷新</Button>}
      />
      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<ConversationRow>
          rowKey="id"
          size="middle"
          loading={loading}
          columns={columns}
          dataSource={rows}
          scroll={{ x: 'max-content' }}
          locale={{ emptyText: <Space style={{ padding: 24 }}>暂无低分会话(需访客评分后产生)</Space> }}
          pagination={{ current: page, pageSize: 15, total, showSizeChanger: false, onChange: (p) => { setPage(p); load(p) } }}
        />
      </Card>
    </div>
  )
}
