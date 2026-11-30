// AI 用量报表(gopherforge AI 与智能体:调用量/token/成本/模型与场景分布)。
import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Col, Empty, Row, Segmented, Space, Statistic, Table, Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { BarChartOutlined, ReloadOutlined } from '@ant-design/icons'
import { usageApi, type UsageReport as UsageData } from '../../../api/ai'
import TableToolbar from '../../components/TableToolbar'
import TrendChart from '../../components/TrendChart'

const SCENE_LABEL: Record<string, string> = {
  assistant: 'AI 助手',
  agent: '智能体运行',
  cs: '客服',
}

export default function UsageReport() {
  const [days, setDays] = useState(30)
  const [data, setData] = useState<UsageData | null>(null)
  const [loading, setLoading] = useState(false)

  const load = useCallback((d = days) => {
    setLoading(true)
    usageApi
      .report(d)
      .then((r) => setData(r))
      .finally(() => setLoading(false))
  }, [days])

  useEffect(() => {
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const ov = data?.overview
  const modelColumns: ColumnsType<{ model: string; calls: number; tokens: number }> = [
    { title: '模型', dataIndex: 'model', render: (v: string) => <code>{v || '-'}</code> },
    { title: '调用次数', dataIndex: 'calls', width: 120, sorter: (a, b) => a.calls - b.calls },
    { title: 'Tokens', dataIndex: 'tokens', width: 140, sorter: (a, b) => a.tokens - b.tokens },
  ]
  const userColumns: ColumnsType<{ username: string; calls: number; tokens: number }> = [
    { title: '用户', dataIndex: 'username' },
    { title: '调用次数', dataIndex: 'calls', width: 120 },
    { title: 'Tokens', dataIndex: 'tokens', width: 140 },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="AI 用量报表"
        icon={<BarChartOutlined />}
        description="模型调用与 token 记账(智能体运行/助手问答);成本按 0.002 元/千 token 粗估"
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
        <Col xs={12} md={6}><Card size="small"><Statistic title="调用次数" value={ov?.calls ?? 0} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="总 Tokens" value={ov?.tokens ?? 0} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="输入 / 输出" value={`${ov?.prompt_tokens ?? 0} / ${ov?.completion_tokens ?? 0}`} valueStyle={{ fontSize: 18 }} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="估算成本" value={ov?.cost ?? 0} precision={4} prefix="¥" /></Card></Col>
      </Row>

      <Card size="small" title="调用趋势" style={{ marginTop: 16 }}>
        {(data?.trend ?? []).length === 0 ? (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="区间内暂无调用记录(运行智能体或使用 AI 助手后产生)" />
        ) : (
          <TrendChart points={data?.trend ?? []} valueKey="tokens" height={200} formatValue={(v) => `${v} tk`} />
        )}
      </Card>

      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col xs={24} lg={12}>
          <Card size="small" title="按模型" styles={{ body: { padding: 0 } }}>
            <Table rowKey="model" size="small" columns={modelColumns} dataSource={data?.by_model ?? []} pagination={false} />
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card size="small" title="按用户(Top 10)" styles={{ body: { padding: 0 } }}>
            <Table rowKey="username" size="small" columns={userColumns} dataSource={data?.by_user ?? []} pagination={false} />
          </Card>
        </Col>
      </Row>

      <Card size="small" title="按场景" style={{ marginTop: 16 }}>
        <Space wrap>
          {(data?.by_scene ?? []).map((s) => (
            <Tag key={s.scene} color="blue">
              {SCENE_LABEL[s.scene] ?? s.scene}:{s.calls} 次 / {s.tokens} tokens
            </Tag>
          ))}
          {(data?.by_scene ?? []).length === 0 && <span style={{ opacity: 0.5 }}>暂无数据</span>}
        </Space>
      </Card>
    </div>
  )
}
