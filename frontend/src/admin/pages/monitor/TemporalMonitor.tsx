// Temporal 工作流监控：服务端健康 + 工作流计数 + 任务队列积压 + 本地运行台账。
// Temporal 不可达时仍展示本地台账（temporalflow_run / temporalflow_task），不伪造运行时数据。
import { useCallback, useEffect, useState } from 'react'
import { Alert, Button, Card, Col, Descriptions, Empty, Row, Statistic, Table, Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { PartitionOutlined, ReloadOutlined } from '@ant-design/icons'
import { monitorApi, type TemporalMonitorInfo, type TemporalRunRow } from '../../../api/monitor'
import TableToolbar from '../../components/TableToolbar'
import { InstanceStatusPill } from '../../components/StatusPill'

const RUN_STATUS_LABEL: Record<string, string> = { RUNNING: '运行中', DONE: '已完成', FAILED: '已失败' }
const TASK_STATUS_LABEL: Record<string, string> = { TODO: '待办理', DONE: '已完成', SLA: '已超时', CANCEL: '已取消' }

export default function TemporalMonitor() {
  const [info, setInfo] = useState<TemporalMonitorInfo | null>(null)
  const [loading, setLoading] = useState(false)

  const load = useCallback(() => {
    setLoading(true)
    monitorApi
      .temporal()
      .then(setInfo)
      .catch(() => setInfo(null))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const wf = info?.workflows ?? {}
  const columns: ColumnsType<TemporalRunRow> = [
    { title: '流程名称', dataIndex: 'def_name', key: 'def_name', render: (v, r) => v || r.code },
    { title: '运行编号', dataIndex: 'run_id', key: 'run_id', render: (v) => <span className="cell-mono">{v}</span> },
    { title: '状态', dataIndex: 'status', key: 'status', width: 110, render: (v: string) => <InstanceStatusPill status={v} /> },
    { title: '结果', dataIndex: 'outcome', key: 'outcome', width: 90, render: (v: string) => v || '-' },
    { title: '开始时间', dataIndex: 'created_at', key: 'created_at', width: 180 },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="Temporal 工作流"
        icon={<PartitionOutlined />}
        description="Temporal 服务端健康、工作流计数、任务队列积压与本地运行台账"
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
          message="当前未启用 Temporal 驱动"
          description={info.error ?? '请设置 WORKFLOW_DRIVER=temporal 并确认 WORKFLOW_ADDRESS 可达'}
        />
      )}

      {info?.enabled && !info.connected && (
        <Alert
          style={{ marginTop: 12 }}
          type="error"
          showIcon
          message="Temporal 服务不可达"
          description={`${info.error ?? '连接失败'}（地址 ${info.address}，命名空间 ${info.namespace}）。下方仅展示本地运行台账。`}
        />
      )}

      {info?.enabled && info.connected && (
        <>
          <Row gutter={[16, 16]} style={{ marginTop: 12 }}>
            <Col xs={12} md={4}>
              <Card size="small">
                <Statistic title="运行中工作流" value={wf.running ?? 0} valueStyle={{ color: '#1677ff' }} />
              </Card>
            </Col>
            <Col xs={12} md={4}>
              <Card size="small">
                <Statistic title="已完成" value={wf.completed ?? 0} valueStyle={{ color: '#34d399' }} />
              </Card>
            </Col>
            <Col xs={12} md={4}>
              <Card size="small">
                <Statistic title="已失败" value={wf.failed ?? 0} valueStyle={{ color: '#f87171' }} />
              </Card>
            </Col>
            <Col xs={12} md={4}>
              <Card size="small">
                <Statistic title="队列积压" value={info.backlog ?? 0} />
              </Card>
            </Col>
            <Col xs={12} md={4}>
              <Card size="small">
                <Statistic title="Worker 轮询者" value={info.pollers ?? 0} />
              </Card>
            </Col>
            <Col xs={12} md={4}>
              <Card size="small">
                <Statistic title="探测延迟" value={info.latency_ms ?? 0} suffix="ms" precision={1} />
              </Card>
            </Col>
          </Row>

          <Card size="small" title="服务端" style={{ marginTop: 16 }}>
            <Descriptions
              column={{ xs: 1, md: 2, lg: 3 }}
              size="small"
              items={[
                { key: 'addr', label: '服务地址', children: <span className="cell-mono">{info.address}</span> },
                { key: 'ns', label: '命名空间', children: info.namespace },
                { key: 'tq', label: '任务队列', children: <span className="cell-mono">{info.task_queue}</span> },
                { key: 'ver', label: '服务端版本', children: info.server_version || '-' },
                { key: 'drv', label: '驱动', children: <Tag color="blue">{info.driver}</Tag> },
                { key: 'st', label: '连接状态', children: <Tag color="green">已连接</Tag> },
                { key: 'age', label: '积压时长', children: `${info.backlog_age_sec ?? 0} s` },
                {
                  key: 'rate',
                  label: '入队 / 出队速率',
                  children: `${info.add_rate ?? 0} / ${info.dispatch_rate ?? 0} 任务/秒`,
                },
              ]}
            />
          </Card>
        </>
      )}

      {info && (
        <Card size="small" title="本地运行台账" style={{ marginTop: 16 }}>
          <Row gutter={[16, 16]}>
            <Col xs={24} md={12}>
              <div style={{ marginBottom: 8, opacity: 0.75 }}>流程实例（temporalflow_run）</div>
              {Object.keys(info.runs ?? {}).length === 0 ? (
                <span style={{ opacity: 0.6 }}>暂无运行记录</span>
              ) : (
                Object.entries(info.runs).map(([k, v]) => (
                  <Tag key={k} color={k === 'RUNNING' ? 'blue' : k === 'DONE' ? 'green' : k === 'FAILED' ? 'red' : 'default'}>
                    {RUN_STATUS_LABEL[k] ?? k} {v}
                  </Tag>
                ))
              )}
            </Col>
            <Col xs={24} md={12}>
              <div style={{ marginBottom: 8, opacity: 0.75 }}>人工任务（temporalflow_task）</div>
              {Object.keys(info.tasks ?? {}).length === 0 ? (
                <span style={{ opacity: 0.6 }}>暂无任务记录</span>
              ) : (
                Object.entries(info.tasks).map(([k, v]) => (
                  <Tag key={k} color={k === 'TODO' ? 'blue' : k === 'DONE' ? 'green' : k === 'SLA' ? 'orange' : 'default'}>
                    {TASK_STATUS_LABEL[k] ?? k} {v}
                  </Tag>
                ))
              )}
            </Col>
          </Row>
        </Card>
      )}

      {info?.recent && info.recent.length > 0 ? (
        <Card size="small" title="最近运行" style={{ marginTop: 16 }}>
          <Table
            rowKey="run_id"
            size="small"
            columns={columns}
            dataSource={info.recent}
            pagination={false}
            scroll={{ x: 'max-content' }}
          />
        </Card>
      ) : (
        <Empty style={{ marginTop: 40 }} description="暂无运行记录" image={Empty.PRESENTED_IMAGE_SIMPLE} />
      )}
    </div>
  )
}
