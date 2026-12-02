import { useCallback, useEffect, useState } from 'react'
import { Button, Card, Input, Select, Space, Table, Tabs, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { deploymentApi, type Deployment } from '../../api/k8s/deployment'
import DeploymentDetail from './DeploymentDetail'

const statusColor = (status: string): string => ({ succeeded: 'green', running: 'processing',
  queued: 'blue', validating: 'blue', failed: 'red', cancelled: 'default',
  draft: 'default', rollback_required: 'orange' }[status] ?? 'default')

const duration = (row: Deployment): string => {
  if (!row.started_at) return '—'
  const end = row.finished_at ? new Date(row.finished_at.replace(' ', 'T')).getTime() : Date.now()
  const start = new Date(row.started_at.replace(' ', 'T')).getTime()
  if (!Number.isFinite(start) || !Number.isFinite(end)) return '—'
  const seconds = Math.max(0, Math.round((end - start) / 1000))
  return `${Math.floor(seconds / 60)}分${seconds % 60}秒`
}

export default function TaskCenter() {
  const [rows, setRows] = useState<Deployment[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [q, setQ] = useState('')
  const [status, setStatus] = useState<string | undefined>()
  const [taskType, setTaskType] = useState<string | undefined>()
  const [taskTypes, setTaskTypes] = useState<Array<{ value: string; label: string }>>([])
  const [statuses, setStatuses] = useState<Record<string, string>>({})
  const [selected, setSelected] = useState<number[]>([])
  const [detailId, setDetailId] = useState<number | null>(null)
  const [loading, setLoading] = useState(false)
  const [messageApi, contextHolder] = message.useMessage()

  useEffect(() => {
    void deploymentApi.options().then((r) => {
      setTaskTypes(r.task_types ?? [])
      setStatuses(r.statuses ?? {})
    }).catch(() => undefined)
  }, [])

  const reload = useCallback(async () => {
    setLoading(true)
    try {
      const result = await deploymentApi.list({ page, size: 20, q, status, task_type: taskType })
      setRows(result.list ?? [])
      setTotal(result.total ?? 0)
    } catch { setRows([]); setTotal(0) } finally { setLoading(false) }
  }, [page, q, status, taskType])
  useEffect(() => { void reload() }, [reload])

  const columns: ColumnsType<Deployment> = [
    { title: '部署名称', dataIndex: 'name', width: 200,
      render: (v: string, row) => <Button type="link" size="small" style={{ padding: 0, height: 'auto' }}
        onClick={() => setDetailId(row.id)}>{v}</Button> },
    { title: '类型', dataIndex: 'task_type_display', width: 160 },
    { title: '状态', dataIndex: 'status', width: 130,
      render: (v: string, row) => <Tag color={statusColor(v)}>{row.status_display || statuses[v] || v}</Tag> },
    { title: '当前阶段', width: 150, render: (_, row) => row.events?.at(-1)?.event || row.message || '—' },
    { title: '节点数', width: 90, render: (_, row) => row.nodes?.length ?? 0 },
    { title: 'K8s 版本', width: 130, render: (_, row) => {
      try { return String((JSON.parse(row.spec || '{}') as Record<string, unknown>).kubernetes_version ?? '—') }
      catch { return '—' }
    } },
    { title: '耗时', width: 110, render: (_, row) => duration(row) },
    { title: '提交时间', dataIndex: 'created_at', width: 180 },
    { title: '操作', width: 190, fixed: 'right', render: (_, row) => (
      <Space size={2}>
        <Button size="small" type="link" onClick={() => setDetailId(row.id)}>详情</Button>
        {row.status === 'failed' || row.status === 'rollback_required' ? (
          <Button size="small" type="link" onClick={() => void run(() => deploymentApi.retry(row.id), '已重新执行')}>重试</Button>
        ) : null}
        {['draft', 'failed', 'cancelled', 'rollback_required'].includes(row.status) ? (
          <Button size="small" type="link" onClick={() => void run(() => deploymentApi.start(row.id), '已启动')}>启动</Button>
        ) : null}
        {['queued', 'validating', 'running'].includes(row.status) ? (
          <Button size="small" type="link" onClick={() => void run(() => deploymentApi.cancel(row.id), '已取消')}>取消</Button>
        ) : null}
        <Button size="small" type="link" onClick={() => void run(async () => {
          const preview = await deploymentApi.dryRun(row.id)
          messageApi.info(`预演完成：${Object.keys(preview).length} 个字段`)
        }, '')}>预演</Button>
      </Space>
    ) },
  ]

  const run = async (fn: () => Promise<unknown>, ok: string) => {
    try {
      await fn()
      if (ok) messageApi.success(ok)
      void reload()
    } catch (e) { messageApi.error(e instanceof Error ? e.message : String(e)) }
  }

  return (
    <Card className="k8s-ux" bodyStyle={{ padding: 16 }}>
      {contextHolder}
      <Space wrap style={{ marginBottom: 12 }}>
        <Select allowClear placeholder="全部类型" style={{ width: 190 }} value={taskType}
          onChange={(v) => { setTaskType(v); setPage(1) }} options={taskTypes} />
        <Select allowClear placeholder="全部状态" style={{ width: 170 }} value={status}
          onChange={(v) => { setStatus(v); setPage(1) }}
          options={Object.entries(statuses).map(([value, label]) => ({ value, label }))} />
        <Input.Search allowClear placeholder="搜索任务名称" style={{ width: 240 }}
          value={q} onChange={(e) => { setQ(e.target.value); setPage(1) }} onSearch={() => void reload()} />
        <Button type="primary" onClick={() => void reload()} loading={loading}>查询</Button>
        <Button danger disabled={!selected.length} onClick={() => void run(async () => {
          await deploymentApi.batchRemove(selected)
          setSelected([])
        }, '已删除选中任务')}>删除选中</Button>
      </Space>
      <Table rowKey="id" size="small" loading={loading} dataSource={rows} columns={columns}
        scroll={{ x: 1500 }} rowSelection={{ selectedRowKeys: selected, onChange: (keys) => setSelected(keys.map(Number)) }}
        pagination={{ current: page, pageSize: 20, total, onChange: setPage, showTotal: (t) => `共 ${t} 条` }} />
      <Tabs items={[{ key: 'tasks', label: '任务列表' }]} style={{ display: 'none' }} />
      <DeploymentDetail id={detailId} onClose={() => setDetailId(null)} />
    </Card>
  )
}
