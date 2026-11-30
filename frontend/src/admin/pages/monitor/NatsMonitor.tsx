// NATS 事件总线监控：连接状态 + JetStream 账户用量 + 各流的消息与字节统计。
// 未启用 NATS 驱动时仅提示，不影响业务（inproc 为进程内直调）。
import { useCallback, useEffect, useState } from 'react'
import { Alert, Button, Card, Col, Descriptions, Empty, Row, Statistic, Table, Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { ThunderboltOutlined, ReloadOutlined } from '@ant-design/icons'
import { monitorApi, type NatsMonitorInfo, type NatsStreamRow } from '../../../api/monitor'
import TableToolbar from '../../components/TableToolbar'

/** 字节数 → 人类可读 */
function humanBytes(n?: number): string {
  if (!n || n <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let v = n
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(i === 0 ? 0 : 1)} ${units[i]}`
}

export default function NatsMonitor() {
  const [info, setInfo] = useState<NatsMonitorInfo | null>(null)
  const [loading, setLoading] = useState(false)

  const load = useCallback(() => {
    setLoading(true)
    monitorApi
      .nats()
      .then(setInfo)
      .catch(() => setInfo(null))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const columns: ColumnsType<NatsStreamRow> = [
    { title: '流名称', dataIndex: 'name', key: 'name', width: 180, render: (v) => <span className="cell-mono">{v}</span> },
    {
      title: '主题',
      dataIndex: 'subjects',
      key: 'subjects',
      render: (v: string[]) => (v && v.length ? v.map((s) => <Tag key={s}>{s}</Tag>) : '-'),
    },
    { title: '消息数', dataIndex: 'messages', key: 'messages', width: 110, align: 'right' },
    { title: '占用', dataIndex: 'bytes', key: 'bytes', width: 110, align: 'right', render: (v: number) => humanBytes(v) },
    { title: '消费者', dataIndex: 'consumers', key: 'consumers', width: 90, align: 'right' },
    { title: '最早消息', dataIndex: 'first_time', key: 'first_time', width: 170, render: (v) => v || '-' },
    { title: '最新消息', dataIndex: 'last_time', key: 'last_time', width: 170, render: (v) => v || '-' },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="NATS 事件总线"
        icon={<ThunderboltOutlined />}
        description="NATS 连接状态、JetStream 账户用量与各流的消息/字节统计"
        extra={
          <Button icon={<ReloadOutlined />} loading={loading} onClick={load}>
            刷新
          </Button>
        }
      />

      {info && !info.enabled && (
        <Alert
          style={{ marginTop: 12 }}
          type="warning"
          showIcon
          message="当前未启用 NATS 驱动"
          description={info.error ?? '请设置 EVENTBUS_DRIVER=nats 并确认 EVENTBUS_URL 可达；inproc 为进程内直调，无需监控'}
        />
      )}

      {info?.enabled && !info.connected && (
        <Alert
          style={{ marginTop: 12 }}
          type="error"
          showIcon
          message="NATS 服务不可达"
          description={`${info.error ?? '连接失败'}（地址 ${info.url}）`}
        />
      )}

      {info?.enabled && info.connected && (
        <>
          <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
            <Col xs={12} md={6}>
              <Card size="small">
                <Statistic title="连接状态" value="已连接" valueStyle={{ color: '#34d399', fontSize: 20 }} />
              </Card>
            </Col>
            <Col xs={12} md={6}>
              <Card size="small">
                <Statistic title="RTT" value={info.rtt_ms ?? 0} suffix="ms" precision={2} />
              </Card>
            </Col>
            <Col xs={12} md={6}>
              <Card size="small">
                <Statistic title="流 / 消费者" value={`${info.stream_count ?? 0} / ${info.consumer_count ?? 0}`} />
              </Card>
            </Col>
            <Col xs={12} md={6}>
              <Card size="small">
                <Statistic
                  title="内存 / 磁盘占用"
                  value={`${humanBytes(info.memory_bytes)} / ${humanBytes(info.storage_bytes)}`}
                  valueStyle={{ fontSize: 18 }}
                />
              </Card>
            </Col>
          </Row>

          <Card size="small" title="连接" style={{ marginTop: 16 }}>
            <Descriptions
              column={{ xs: 1, md: 2, lg: 3 }}
              size="small"
              items={[
                { key: 'url', label: '服务地址', children: <span className="cell-mono">{info.url}</span> },
                { key: 'ver', label: '服务端版本', children: info.server_version || '-' },
                { key: 'drv', label: '驱动', children: <Tag color="purple">{info.driver}</Tag> },
              ]}
            />
          </Card>
        </>
      )}

      {info?.enabled && info.connected && (
        <Card size="small" title="JetStream 流" style={{ marginTop: 16 }}>
          {info.streams && info.streams.length > 0 ? (
            <Table
              rowKey="name"
              size="small"
              columns={columns}
              dataSource={info.streams}
              pagination={false}
              scroll={{ x: 'max-content' }}
            />
          ) : (
            <Empty description="暂无流" image={Empty.PRESENTED_IMAGE_SIMPLE} />
          )}
        </Card>
      )}

      {info && !info.enabled && (
        <Empty style={{ marginTop: 40 }} description="NATS 指标不可用" image={Empty.PRESENTED_IMAGE_SIMPLE} />
      )}
    </div>
  )
}
