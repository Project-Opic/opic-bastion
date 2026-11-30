// 链路追踪(gopherforge 运维监控:链路追踪)。
// 数据来自中间件采样(进程内最近 500 条 + 异步落库),可按耗时/路径过滤,展示 P50/P95/P99。
import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Col, Input, Row, Select, Space, Statistic, Table, Tag, Tooltip } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { AimOutlined, ReloadOutlined } from '@ant-design/icons'
import { traceApi, type TraceRow, type TraceSummary } from '../../../api/monitor'
import TableToolbar from '../../components/TableToolbar'

const statusColor = (code: number) => {
  if (code >= 500) return 'red'
  if (code >= 400) return 'orange'
  if (code >= 300) return 'blue'
  return 'green'
}

export default function TraceView() {
  const [rows, setRows] = useState<TraceRow[]>([])
  const [summary, setSummary] = useState<TraceSummary | null>(null)
  const [total, setTotal] = useState(0)
  const [buffered, setBuffered] = useState(0)
  const [loading, setLoading] = useState(false)
  const [minDuration, setMinDuration] = useState<number>(0)
  const [path, setPath] = useState('')

  const load = useCallback(() => {
    setLoading(true)
    Promise.allSettled([traceApi.list(minDuration, path, 100), traceApi.summary()]).then(([l, s]) => {
      if (l.status === 'fulfilled') {
        setRows(l.value.list ?? [])
        setTotal(l.value.total ?? 0)
        setBuffered(l.value.buffered ?? 0)
      }
      if (s.status === 'fulfilled') setSummary(s.value)
      setLoading(false)
    })
  }, [minDuration, path])

  useEffect(() => {
    load()
  }, [load])

  const columns: ColumnsType<TraceRow> = [
    { title: 'Trace ID', dataIndex: 'trace_id', width: 170, render: (v: string) => <code style={{ fontSize: 12 }}>{v}</code> },
    { title: '方法', dataIndex: 'method', width: 80, render: (v: string) => <Tag>{v}</Tag> },
    { title: '路径', dataIndex: 'path', ellipsis: true },
    {
      title: '状态',
      dataIndex: 'status_code',
      width: 90,
      render: (v: number) => <Tag color={statusColor(v)}>{v}</Tag>,
    },
    {
      title: '耗时',
      dataIndex: 'duration_ms',
      width: 110,
      sorter: (a, b) => a.duration_ms - b.duration_ms,
      render: (v: number) => (
        <span style={{ color: v >= 500 ? '#ef4444' : v >= 200 ? '#f59e0b' : undefined, fontWeight: v >= 500 ? 600 : 400 }}>
          {v} ms
        </span>
      ),
    },
    { title: '用户', dataIndex: 'username', width: 120, render: (v: string) => v || '-' },
    { title: '来源 IP', dataIndex: 'client_ip', width: 140 },
    { title: '时间', dataIndex: 'created_at', width: 170 },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="链路追踪"
        icon={<AimOutlined />}
        description="HTTP 请求级链路采样:耗时分位、慢请求比例、来源用户/IP;缓冲满时丢弃不影响业务"
        extra={<Button icon={<ReloadOutlined />} loading={loading} onClick={load}>刷新</Button>}
      />

      <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
        <Col xs={12} md={4}><Card size="small"><Statistic title="样本数" value={summary?.samples ?? 0} /></Card></Col>
        <Col xs={12} md={4}><Card size="small"><Statistic title="P50" value={summary?.p50 ?? 0} suffix="ms" /></Card></Col>
        <Col xs={12} md={4}><Card size="small"><Statistic title="P95" value={summary?.p95 ?? 0} suffix="ms" /></Card></Col>
        <Col xs={12} md={4}><Card size="small"><Statistic title="P99" value={summary?.p99 ?? 0} suffix="ms" /></Card></Col>
        <Col xs={12} md={4}><Card size="small"><Statistic title="慢请求比例" value={Math.round((summary?.slow_ratio ?? 0) * 1000) / 10} suffix="%" /></Card></Col>
        <Col xs={12} md={4}><Card size="small"><Statistic title="请求/分钟" value={summary?.req_per_min ?? 0} /></Card></Col>
      </Row>

      <Card size="small" style={{ marginTop: 16 }} styles={{ body: { padding: 0 } }}>
        <div style={{ padding: 12, display: 'flex', gap: 12, flexWrap: 'wrap', alignItems: 'center' }}>
          <Space>
            <span>最小耗时</span>
            <Select
              size="small"
              style={{ width: 140 }}
              value={minDuration}
              onChange={setMinDuration}
              options={[
                { label: '全部', value: 0 },
                { label: '≥ 100ms', value: 100 },
                { label: '≥ 500ms(慢)', value: 500 },
                { label: '≥ 1000ms', value: 1000 },
              ]}
            />
          </Space>
          <Input.Search
            size="small"
            style={{ width: 260 }}
            placeholder="按路径关键字过滤,如 /api/admin"
            allowClear
            onSearch={setPath}
          />
          <Tooltip title="进程内缓冲 / 启动以来采样总数">
            <Tag color="blue">缓冲 {buffered} / 累计 {total}</Tag>
          </Tooltip>
        </div>
        <Table<TraceRow>
          rowKey="trace_id"
          size="small"
          loading={loading}
          columns={columns}
          dataSource={rows}
          scroll={{ x: 'max-content' }}
          pagination={{ pageSize: 15, showSizeChanger: false }}
        />
      </Card>
    </div>
  )
}
