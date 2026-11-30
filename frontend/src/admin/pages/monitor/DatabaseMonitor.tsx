// 数据库监控(gopherforge 运维监控:PostgreSQL 版本/容量/连接/命中率/表统计/慢查询)。
import { useCallback, useEffect, useState } from 'react'
import { Alert, Button, Card, Col, Descriptions, Progress, Row, Statistic, Table, Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { DatabaseOutlined, ReloadOutlined } from '@ant-design/icons'
import { monitorApi, type DbInfo, type DbTableRow } from '../../../api/monitor'
import TableToolbar from '../../components/TableToolbar'

const tableColumns: ColumnsType<DbTableRow> = [
  { title: '表名', dataIndex: 'table_name' },
  { title: '估算行数', dataIndex: 'row_est', width: 120, sorter: (a, b) => a.row_est - b.row_est },
  { title: '顺序扫描', dataIndex: 'seq_scan', width: 110 },
  { title: '索引扫描', dataIndex: 'idx_scan', width: 110 },
]

export default function DatabaseMonitor() {
  const [info, setInfo] = useState<DbInfo | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const load = useCallback(() => {
    setLoading(true)
    setError('')
    monitorApi
      .database()
      .then((r) => setInfo(r))
      .catch((e: Error) => setError(e.message))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const conn = info?.connections
  const act = info?.activity ?? {}

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="数据库监控"
        icon={<DatabaseOutlined />}
        description="PostgreSQL 运行指标:连接池、缓存命中率、表访问与慢查询(需 pg_stat_statements)"
        extra={<Button icon={<ReloadOutlined />} loading={loading} onClick={load}>刷新</Button>}
      />
      {error && <Alert style={{ marginTop: 12 }} type="error" showIcon message="数据库指标读取失败" description={error} />}

      <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
        <Col xs={12} md={6}><Card size="small"><Statistic title="数据库大小" value={info?.size ?? '-'} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="连接总数" value={conn?.total ?? 0} suffix={`/ 活跃 ${conn?.active ?? 0}`} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="缓存命中率" value={info?.cache_hit_pct ?? 0} suffix="%" precision={2} /></Card></Col>
        <Col xs={12} md={6}><Card size="small"><Statistic title="事务提交" value={act.commits ?? 0} suffix={`/ 回滚 ${act.rollbacks ?? 0}`} valueStyle={{ fontSize: 20 }} /></Card></Col>
      </Row>

      <Card size="small" title="连接池分布" style={{ marginTop: 16 }}>
        <Row gutter={16}>
          <Col xs={24} md={8}>
            <div style={{ marginBottom: 4 }}>活跃连接 {conn?.active ?? 0}</div>
            <Progress percent={conn?.total ? Math.round(((conn.active ?? 0) / conn.total) * 100) : 0} strokeColor="#6366f1" />
          </Col>
          <Col xs={24} md={8}>
            <div style={{ marginBottom: 4 }}>空闲连接 {conn?.idle ?? 0}</div>
            <Progress percent={conn?.total ? Math.round(((conn.idle ?? 0) / conn.total) * 100) : 0} strokeColor="#10b981" />
          </Col>
          <Col xs={24} md={8}>
            <div style={{ marginBottom: 4 }}>事务中空闲 {conn?.idle_tx ?? 0}</div>
            <Progress
              percent={conn?.total ? Math.round(((conn.idle_tx ?? 0) / conn.total) * 100) : 0}
              strokeColor={(conn?.idle_tx ?? 0) > 0 ? '#f59e0b' : '#94a3b8'}
            />
          </Col>
        </Row>
      </Card>

      <Card size="small" title="实例信息" style={{ marginTop: 16 }}>
        <Descriptions column={{ xs: 1, md: 2 }} size="small" items={[
          { key: 'v', label: '版本', children: info?.version ?? '-' },
          { key: 'db', label: '库 / Schema', children: `${info?.database ?? '-'} / ${info?.schema ?? '-'}` },
          { key: 'ins', label: '写入行数', children: act.inserts ?? 0 },
          { key: 'upd', label: '更新行数', children: act.updates ?? 0 },
          { key: 'del', label: '删除行数', children: act.deletes ?? 0 },
          { key: 'be', label: '后端进程', children: act.backends ?? 0 },
        ]} />
      </Card>

      <Card size="small" title="表统计(按行数 Top 20)" style={{ marginTop: 16 }} styles={{ body: { padding: 0 } }}>
        <Table<DbTableRow>
          rowKey="table_name"
          size="small"
          columns={tableColumns}
          dataSource={info?.tables ?? []}
          pagination={{ pageSize: 10, showSizeChanger: false }}
        />
      </Card>

      <Card
        size="small"
        title="慢查询 Top 10"
        style={{ marginTop: 16 }}
        extra={info?.slow_queries_hint ? <Tag color="orange">{info.slow_queries_hint}</Tag> : null}
      >
        {(info?.slow_queries ?? []).length === 0 ? (
          <div style={{ padding: 16, color: 'var(--og-text-secondary)' }}>暂无慢查询数据</div>
        ) : (
          <Table
            rowKey={(r) => String(r.query)}
            size="small"
            pagination={false}
            dataSource={info?.slow_queries ?? []}
            columns={[
              { title: 'SQL', dataIndex: 'query', ellipsis: true },
              { title: '调用次数', dataIndex: 'calls', width: 100 },
              { title: '总耗时(ms)', dataIndex: 'total_ms', width: 120 },
              { title: '平均(ms)', dataIndex: 'mean_ms', width: 110 },
            ]}
          />
        )}
      </Card>
    </div>
  )
}
