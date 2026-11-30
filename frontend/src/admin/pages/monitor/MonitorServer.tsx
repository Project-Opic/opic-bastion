// 服务器监控(gopherforge 运维监控:主机/运行时/资源占用/指标趋势)。
// 数据来自后端真实采集(/proc、runtime、sql.DB.Stats);采集不到的字段不展示而非填 0。
import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Col, Descriptions, Empty, Progress, Row, Segmented, Select, Space, Statistic, Tag } from 'antd'
import { CloudServerOutlined, ReloadOutlined } from '@ant-design/icons'
import { monitorApi, type MetricDef, type ServerInfo, type TrendPoint } from '../../../api/monitor'
import TableToolbar from '../../components/TableToolbar'
import TrendChart from '../../components/TrendChart'

const fmtDuration = (sec: number) => {
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  return `${d ? `${d} 天 ` : ''}${h} 小时 ${m} 分`
}

export default function MonitorServer() {
  const [info, setInfo] = useState<ServerInfo | null>(null)
  const [metrics, setMetrics] = useState<MetricDef[]>([])
  const [metric, setMetric] = useState('heap_mb')
  const [range, setRange] = useState('24h')
  const [points, setPoints] = useState<TrendPoint[]>([])
  const [loading, setLoading] = useState(false)

  const load = useCallback(() => {
    setLoading(true)
    Promise.all([monitorApi.server(), monitorApi.metrics()])
      .then(([s, m]) => {
        setInfo(s)
        setMetrics(m ?? [])
      })
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  useEffect(() => {
    monitorApi
      .trend(metric, range)
      .then((r) => setPoints(r.points ?? []))
      .catch(() => setPoints([]))
  }, [metric, range])

  const pct = (v?: number) => (typeof v === 'number' ? Math.round(v * 10) / 10 : 0)

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="服务器监控"
        icon={<CloudServerOutlined />}
        description="主机资源、Go 运行时与进程指标(每 1 分钟由调度器采样入库)"
        extra={<Button icon={<ReloadOutlined />} loading={loading} onClick={load}>刷新</Button>}
      />

      <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
        <Col xs={24} lg={12}>
          <Card size="small" title="资源占用">
            <Space direction="vertical" size={16} style={{ width: '100%' }}>
              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                  <span>主机内存</span>
                  <span>
                    {info?.mem_used_pct !== undefined
                      ? `${pct(info.mem_used_pct)}% (${info.mem_total_mb} MB 总 / ${info.mem_avail_mb} MB 可用)`
                      : '不可采集(非 Linux 或无 /proc)'}
                  </span>
                </div>
                <Progress percent={pct(info?.mem_used_pct)} status={pct(info?.mem_used_pct) > 85 ? 'exception' : 'normal'} />
              </div>
              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                  <span>磁盘使用</span>
                  <span>
                    {info?.disk_used_pct !== undefined
                      ? `${pct(info.disk_used_pct)}% (${info.disk_free_gb} GB 可用 / ${info.disk_total_gb} GB)`
                      : '不可采集'}
                  </span>
                </div>
                <Progress percent={pct(info?.disk_used_pct)} status={pct(info?.disk_used_pct) > 85 ? 'exception' : 'normal'} />
              </div>
              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                  <span>Go 堆内存</span>
                  <span>{info ? `${info.heap_mb} MB(系统 ${info.sys_mb} MB)` : '-'}</span>
                </div>
                <Progress percent={Math.min(100, pct((info?.heap_mb ?? 0) / 5.12))} showInfo={false} strokeColor="#6366f1" />
              </div>
            </Space>
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card size="small" title="运行时">
            <Row gutter={[12, 12]}>
              <Col span={8}><Statistic title="Goroutine" value={info?.goroutines ?? 0} /></Col>
              <Col span={8}><Statistic title="CPU 核数" value={info?.num_cpu ?? 0} /></Col>
              <Col span={8}><Statistic title="GC 次数" value={info?.gc_count ?? 0} /></Col>
              <Col span={8}><Statistic title="堆内存(MB)" value={info?.heap_mb ?? 0} precision={1} /></Col>
              <Col span={8}><Statistic title="累计分配(MB)" value={info?.total_alloc ?? 0} precision={1} /></Col>
              <Col span={8}><Statistic title="运行时长" value={info ? fmtDuration(info.uptime_sec) : '-'} valueStyle={{ fontSize: 16 }} /></Col>
            </Row>
            {info?.load1 !== undefined && (
              <div style={{ marginTop: 12 }}>
                <Tag color="blue">Load 1m {info.load1}</Tag>
                <Tag color="blue">5m {info.load5}</Tag>
                <Tag color="blue">15m {info.load15}</Tag>
              </div>
            )}
          </Card>
        </Col>
      </Row>

      <Card
        size="small"
        style={{ marginTop: 16 }}
        title="指标趋势"
        extra={
          <Space>
            <Select
              size="small"
              style={{ width: 180 }}
              value={metric}
              onChange={setMetric}
              options={metrics.map((m) => ({ label: `${m.label}(${m.unit})`, value: m.metric }))}
            />
            <Segmented
              size="small"
              value={range}
              onChange={(v) => setRange(String(v))}
              options={[{ label: '1 小时', value: '1h' }, { label: '24 小时', value: '24h' }, { label: '7 天', value: '7d' }]}
            />
          </Space>
        }
      >
        {points.length === 0 ? (
          <Empty description="暂无采样数据(调度器每分钟采集一次,可稍后刷新)" image={Empty.PRESENTED_IMAGE_SIMPLE} />
        ) : (
          <TrendChart points={points} valueKey="value" height={200} formatLabel={(l) => l.replace('T', ' ')} />
        )}
      </Card>

      <Card size="small" style={{ marginTop: 16 }} title="主机信息">
        <Descriptions column={{ xs: 1, md: 3 }} size="small" items={[
          { key: 'host', label: '主机名', children: info?.hostname ?? '-' },
          { key: 'os', label: '操作系统', children: info?.os ?? '-' },
          { key: 'go', label: 'Go 版本', children: info?.go_version ?? '-' },
          { key: 'start', label: '启动时间', children: info?.started_at ?? '-' },
        ]} />
      </Card>
    </div>
  )
}
