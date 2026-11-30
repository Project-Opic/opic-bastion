import { useEffect, useState } from 'react'
import { Table, Tag, Typography } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { adminConsoleApi, type OnlineUserRow } from '../../api/adminconsole'

/** 截断 UA 显示(完整值悬浮提示) */
function renderUA(v?: string | null) {
  if (!v) return '-'
  const s = v.length > 40 ? v.slice(0, 40) + '…' : v
  return <Typography.Text title={v} ellipsis>{s}</Typography.Text>
}

export default function OnlineUsers() {
  const [rows, setRows] = useState<OnlineUserRow[]>([])
  const [loading, setLoading] = useState(false)
  const load = () => {
    setLoading(true)
    adminConsoleApi
      .onlineUsers()
      .then((r) => setRows(Array.isArray(r) ? r : []))
      .finally(() => setLoading(false))
  }
  useEffect(() => {
    load()
    const t = setInterval(load, 30_000) // 30 秒轮询,保持会话心跳
    return () => clearInterval(t)
  }, [])
  const columns: ColumnsType<OnlineUserRow> = [
    { title: '用户', dataIndex: 'username', width: 140 },
    { title: 'IP', dataIndex: 'ip', width: 140, render: (v: string | null) => v || '-' },
    { title: '地域', dataIndex: 'region', width: 200, render: (v: string | null) => (v ? <Tag color="geekblue">{v}</Tag> : '-') },
    { title: '登录时间', dataIndex: 'login_at', width: 180 },
    { title: '最后活跃', dataIndex: 'last_active_at', width: 180 },
    { title: '浏览器', dataIndex: 'user_agent', ellipsis: true, render: renderUA },
  ]
  return (
    <div style={{ padding: 20 }}>
      <h3 style={{ marginTop: 0 }}>在线用户（近 15 分钟活跃，30 秒自动刷新）</h3>
      <Table
        rowKey="session_id"
        size="small"
        loading={loading}
        columns={columns}
        dataSource={rows}
        pagination={false}
        locale={{ emptyText: '当前无在线用户' }}
      />
    </div>
  )
}
