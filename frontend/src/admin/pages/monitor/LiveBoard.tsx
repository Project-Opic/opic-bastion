// 实时看板(gopherforge 运维监控:实时看板)。
// 聚合服务器/数据库/Redis/链路/告警,15 秒自动刷新;可手动暂停。
import { useCallback, useEffect, useRef, useState } from 'react'
import { Alert, Button, Card, Col, Empty, Progress, Row, Space, Statistic, Switch, Tag, Tooltip } from 'antd'
import { DashboardOutlined, ReloadOutlined } from '@ant-design/icons'
import { alertApi, monitorApi } from '../../../api/monitor'
import TableToolbar from '../../components/TableToolbar'
import TrendChart from '../../components/TrendChart'

interface Overview {
  server: Record<string, number | string>
  database?: { size?: string; cache_hit_pct?: number; connections?: { total: number; active: number } }
  redis: { enabled: boolean; dbsize?: number; memory?: Record<string, string>; clients?: Record<string, string> }
  trace: { samples: number; p50: number; p95: number; p99: number; slow_ratio: number; req_per_min: number }
  scheduler: { running: boolean; last_tick_at: number }
}

export default function LiveBoard() {
  const [data, setData] = useState<Overview | null>(null)
  const [alertSummary, setAlertSummary] = useState<{ rules_by_state: { state: string; n: number }[]; firing_by_severity: { severity: string; n: number }[] } | null>(null)
  const [trend, setTrend] = useState<{ bucket: string; value: number }[]>([])
  const [auto, setAuto] = useState(true)
  const [updatedAt, setUpdatedAt] = useState('')
  const timer = useRef<number | null>(null)

  const load = useCallback(async () => {
    const [ov, al, tr] = await Promise.allSettled([
      monitorApi.overview() as unknown as Promise<Overview>,
      alertApi.summary(),
      monitorApi.trend('heap_mb', '1h'),
    ])
    if (ov.status === 'fulfilled') setData(ov.value)
    if (al.status === 'fulfilled') setAlertSummary(al.value)
    if (tr.status === 'fulfilled') setTrend(tr.value.points ?? [])
    setUpdatedAt(new Date().toLocaleTimeString())
  }, [])

  useEffect(() => {
    load()
  }, [load])

  useEffect(() => {
    if (timer.current) window.clearInterval(timer.current)
    if (auto) timer.current = window.setInterval(load, 15000)
    return () => {
      if (timer.current) window.clearInterval(timer.current)
    }
  }, [auto, load])

  const server = data?.server ?? {}
  const trace = data?.trace
  const firing = (alertSummary?.firing_by_severity ?? []).reduce((a, b) => a + Number(b.n || 0), 0)
  const num = (v: unknown) => (typeof v === 'number' ? v : 0)

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="实时看板"
        icon={<DashboardOutlined />}
        description={`运行态势总览 · 15 秒自动刷新${updatedAt ? ` · 最近刷新 ${updatedAt}` : ''}`}
        extra={
          <Space>
            <span>自动刷新</span>
            <Switch checked={auto} onChange={setAuto} size="small" />
            <Button icon={<ReloadOutlined />} onClick={load}>刷新</Button>
          </Space>
        }
      />

      {firing > 0 && (
        <Alert
          style={{ marginTop: 12 }}
          type="error"
          showIcon
          message={`当前有 ${firing} 条告警处于触发状态`}
          description="请前往「系统监控-告警规则」查看事件详情并处理"
        />
      )}

      <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
        <Col xs={12} md={6}><Card size="small"><Statistic title="请求 P95 (ms)" value={trace?.p95 ?? 0} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="每分钟请求" value={trace?.req_per_min ?? 0} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="慢请求比例" value={Math.round((trace?.slow_ratio ?? 0) * 1000) / 10} suffix="%" /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="Goroutine" value={num(server.goroutines)} /></Card></Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col xs={24} lg={14}>
          <Card size="small" title="堆内存趋势(近 1 小时)">
            {trend.length === 0 ? (
              <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无采样" />
            ) : (
              <TrendChart points={trend} valueKey="value" height={190} formatLabel={(l) => l.slice(11, 16)} formatValue={(v) => `${v} MB`} />
            )}
          </Card>
        </Col>
        <Col xs={24} lg={10}>
          <Card size="small" title="资源水位">
            <div style={{ marginBottom: 10 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span>主机内存</span>
                <span>{server.mem_used_pct !== undefined ? `${server.mem_used_pct}%` : '不可采集'}</span>
              </div>
              <Progress percent={num(server.mem_used_pct)} size="small" status={num(server.mem_used_pct) > 85 ? 'exception' : 'normal'} />
            </div>
            <div style={{ marginBottom: 10 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span>磁盘</span>
                <span>{server.disk_used_pct !== undefined ? `${server.disk_used_pct}%` : '不可采集'}</span>
              </div>
              <Progress percent={num(server.disk_used_pct)} size="small" status={num(server.disk_used_pct) > 85 ? 'exception' : 'normal'} />
            </div>
            <div style={{ marginBottom: 10 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                <span>数据库缓存命中</span>
                <span>{data?.database?.cache_hit_pct ?? 0}%</span>
              </div>
              <Progress percent={num(data?.database?.cache_hit_pct)} size="small" strokeColor="#10b981" />
            </div>
            <Space wrap size={4}>
              <Tag color="blue">DB 连接 {data?.database?.connections?.active ?? 0}/{data?.database?.connections?.total ?? 0}</Tag>
              <Tag color={data?.redis?.enabled ? 'green' : 'default'}>
                Redis {data?.redis?.enabled ? `${data.redis.dbsize ?? 0} keys` : '未启用'}
              </Tag>
              <Tooltip title={data?.scheduler?.last_tick_at ? new Date(data.scheduler.last_tick_at * 1000).toLocaleTimeString() : '-'}>
                <Tag color={data?.scheduler?.running ? 'processing' : 'default'}>调度器{data?.scheduler?.running ? '运行中' : '未启动'}</Tag>
              </Tooltip>
            </Space>
          </Card>
        </Col>
      </Row>
    </div>
  )
}
