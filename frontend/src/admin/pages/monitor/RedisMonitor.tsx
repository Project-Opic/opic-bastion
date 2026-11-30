// Redis 监控(gopherforge 运维监控:INFO 指标解析)。
// Redis 未启用/不可达时明确提示,不展示伪造数据(底座对 Redis 为可选增强依赖)。
import { useCallback, useEffect, useState } from 'react'
import { Alert, Button, Card, Col, Descriptions, Empty, Row, Statistic, Tag } from 'antd'
import { BarsOutlined, ReloadOutlined } from '@ant-design/icons'
import { monitorApi, type RedisInfo } from '../../../api/monitor'
import TableToolbar from '../../components/TableToolbar'

const HUMAN: Record<string, string> = {
  used_memory: '已用内存(字节)',
  used_memory_human: '已用内存',
  maxmemory: '最大内存(字节)',
  maxmemory_human: '最大内存',
  mem_fragmentation_ratio: '碎片率',
  connected_clients: '已连接客户端',
  blocked_clients: '阻塞客户端',
  maxclients: '最大客户端',
  total_connections_received: '累计连接数',
  total_commands_processed: '累计命令数',
  instantaneous_ops_per_sec: '每秒命令数',
  keyspace_hits: '命中次数',
  keyspace_misses: '未命中次数',
  expired_keys: '过期键',
  evicted_keys: '驱逐键',
  rdb_last_save_time: '最近 RDB 保存(时间戳)',
  rdb_changes_since_last_save: '未持久化变更',
  aof_enabled: 'AOF 开启',
  redis_version: '版本',
  uptime_in_seconds: '运行时长(秒)',
  tcp_port: '端口',
  os: '操作系统',
  process_id: '进程号',
}

export default function RedisMonitor() {
  const [info, setInfo] = useState<RedisInfo | null>(null)
  const [loading, setLoading] = useState(false)

  const load = useCallback(() => {
    setLoading(true)
    monitorApi
      .redis()
      .then((r) => setInfo(r))
      .catch(() => setInfo({ enabled: false, hint: '读取失败' }))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const groups: { title: string; data?: Record<string, string> }[] = [
    { title: '服务', data: info?.server },
    { title: '客户端', data: info?.clients },
    { title: '内存', data: info?.memory },
    { title: '统计', data: info?.stats },
    { title: '持久化', data: info?.persistence },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="Redis 监控"
        icon={<BarsOutlined />}
        description="Redis INFO 指标:客户端/内存/命中率/持久化;未启用时仅提示不影响业务"
        extra={<Button icon={<ReloadOutlined />} loading={loading} onClick={load}>刷新</Button>}
      />

      {!info?.enabled ? (
        <Alert
          style={{ marginTop: 12 }}
          type="warning"
          showIcon
          message="Redis 未启用或不可达"
          description={info?.hint ?? info?.error ?? '请在配置中开启 redis.enabled 并确认地址/口令;底座在未启用时自动降级(令牌吊销走内存态)'}
        />
      ) : (
        <>
          {info.error && <Alert style={{ marginTop: 12 }} type="error" showIcon message="INFO 读取失败" description={info.error} />}
          <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
            <Col xs={12} md={6}><Card size="small"><Statistic title="键总数" value={info.dbsize ?? 0} /></Card></Col>
            <Col xs={12} md={6}><Card size="small"><Statistic title="已用内存" value={info.memory?.used_memory_human ?? '-'} /></Card></Col>
            <Col xs={12} md={6}><Card size="small"><Statistic title="客户端" value={info.clients?.connected_clients ?? 0} suffix={`/ 阻塞 ${info.clients?.blocked_clients ?? 0}`} /></Card></Col>
            <Col xs={12} md={6}><Card size="small"><Statistic title="QPS" value={info.stats?.instantaneous_ops_per_sec ?? 0} /></Card></Col>
          </Row>

          {groups.map((g) =>
            g.data && Object.keys(g.data).length > 0 ? (
              <Card key={g.title} size="small" title={g.title} style={{ marginTop: 16 }}>
                <Descriptions
                  column={{ xs: 1, md: 2, lg: 3 }}
                  size="small"
                  items={Object.entries(g.data).map(([k, v]) => ({
                    key: k,
                    label: HUMAN[k] ?? k,
                    children: k === 'aof_enabled' ? <Tag color={v === '1' ? 'green' : 'default'}>{v === '1' ? '已开启' : '未开启'}</Tag> : v,
                  }))}
                />
              </Card>
            ) : null,
          )}
        </>
      )}

      {!info?.enabled && <Empty style={{ marginTop: 40 }} description="Redis 指标不可用" image={Empty.PRESENTED_IMAGE_SIMPLE} />}
    </div>
  )
}
