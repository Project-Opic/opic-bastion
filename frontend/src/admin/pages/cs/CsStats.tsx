// 客服统计(gopherforge 智能客服:总量/评分/渠道/技能组/坐席/趋势/工单)。
import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Col, Empty, Progress, Row, Segmented, Space, Statistic, Table, Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { BarChartOutlined, ReloadOutlined } from '@ant-design/icons'
import { csApi, type CsStats as CsStatsData } from '../../../api/cs'
import TableToolbar from '../../components/TableToolbar'
import TrendChart from '../../components/TrendChart'

export default function CsStats() {
  const [days, setDays] = useState(7)
  const [data, setData] = useState<CsStatsData | null>(null)
  const [loading, setLoading] = useState(false)

  const load = useCallback((d = days) => {
    setLoading(true)
    csApi
      .stats(d)
      .then((r) => setData(r))
      .finally(() => setLoading(false))
  }, [days])

  useEffect(() => {
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const ov = data?.overview
  const resolveRate = ov && ov.total > 0 ? Math.round((ov.closed / ov.total) * 100) : 0
  const ticketRate = data?.tickets && data.tickets.total > 0 ? Math.round((data.tickets.resolved / data.tickets.total) * 100) : 0

  const agentColumns: ColumnsType<{ name: string; n: number; avg_rating: number }> = [
    { title: '坐席', dataIndex: 'name' },
    { title: '接待会话', dataIndex: 'n', width: 120, sorter: (a, b) => a.n - b.n },
    {
      title: '平均评分',
      dataIndex: 'avg_rating',
      width: 140,
      render: (v: number) => (v > 0 ? <Tag color={v >= 4 ? 'green' : 'orange'}>{v} 分</Tag> : <span style={{ opacity: 0.5 }}>无评分</span>),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="客服统计"
        icon={<BarChartOutlined />}
        description="会话量/结束率/评分/渠道与坐席分布;工单解决率来自工单中心"
        extra={
          <Space>
            <Segmented
              size="small"
              value={days}
              onChange={(v) => {
                const d = Number(v)
                setDays(d)
                load(d)
              }}
              options={[{ label: '近 7 天', value: 7 }, { label: '近 30 天', value: 30 }, { label: '近 90 天', value: 90 }]}
            />
            <Button icon={<ReloadOutlined />} loading={loading} onClick={() => load()}>刷新</Button>
          </Space>
        }
      />

      <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
        <Col xs={12} md={6}><Card size="small"><Statistic title="会话总量" value={ov?.total ?? 0} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="进行中/等待" value={`${ov?.active ?? 0} / ${ov?.waiting ?? 0}`} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="平均评分" value={ov?.avg_rating ?? 0} precision={2} suffix={`/ 5(已评 ${ov?.rated ?? 0})`} valueStyle={{ fontSize: 20 }} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="工单解决率" value={ticketRate} suffix="%" /></Card></Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col xs={24} lg={14}>
          <Card size="small" title="会话趋势">
            {(data?.trend ?? []).length === 0 ? (
              <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="区间内暂无会话" />
            ) : (
              <TrendChart points={data?.trend ?? []} valueKey="n" height={200} color="#10b981" fill="rgba(16,185,129,0.16)" formatValue={(v) => `${v} 个`} />
            )}
          </Card>
        </Col>
        <Col xs={24} lg={10}>
          <Card size="small" title="结构占比">
            <div style={{ marginBottom: 10 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}><span>会话结束率</span><span>{resolveRate}%</span></div>
              <Progress percent={resolveRate} size="small" strokeColor="#6366f1" />
            </div>
            <div style={{ marginBottom: 10 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}><span>工单解决率</span><span>{ticketRate}%</span></div>
              <Progress percent={ticketRate} size="small" strokeColor="#10b981" />
            </div>
            <div style={{ marginTop: 12 }}>
              <div style={{ marginBottom: 6, opacity: 0.7 }}>渠道分布</div>
              <Space wrap size={4}>
                {(data?.by_channel ?? []).map((c) => (
                  <Tag key={c.channel} color="blue">{c.channel}: {c.n}</Tag>
                ))}
                {(data?.by_channel ?? []).length === 0 && <span style={{ opacity: 0.5 }}>暂无数据</span>}
              </Space>
            </div>
            <div style={{ marginTop: 12 }}>
              <div style={{ marginBottom: 6, opacity: 0.7 }}>技能组分布</div>
              <Space wrap size={4}>
                {(data?.by_skill_group ?? []).map((g) => (
                  <Tag key={g.name} color="purple">{g.name}: {g.n}</Tag>
                ))}
                {(data?.by_skill_group ?? []).length === 0 && <span style={{ opacity: 0.5 }}>暂无数据</span>}
              </Space>
            </div>
          </Card>
        </Col>
      </Row>

      <Card size="small" title="坐席工作量" style={{ marginTop: 16 }} styles={{ body: { padding: 0 } }}>
        <Table
          rowKey="name"
          size="small"
          columns={agentColumns}
          dataSource={data?.by_agent ?? []}
          pagination={false}
          locale={{ emptyText: '区间内暂无坐席数据' }}
        />
      </Card>
    </div>
  )
}
