import { useEffect, useState } from 'react'
import { Button, Descriptions, Divider, Drawer, Space, Table, Tabs, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { deploymentApi, type Deployment, type StreamItem } from '../../api/k8s/deployment'

export default function DeploymentDetail({ id, onClose }: { id: number | null; onClose: () => void }) {
  const [data, setData] = useState<Deployment | null>(null)
  const [messageApi, contextHolder] = message.useMessage()

  useEffect(() => {
    if (!id) { setData(null); return }
    void deploymentApi.get(id).then(setData).catch((e: Error) => messageApi.error(e.message))
  }, [id])

  const streamColumns: ColumnsType<StreamItem> = [
    { title: '时间', dataIndex: 'created_at', width: 180 },
    { title: '级别 / 事件', width: 160, render: (_, row) => (
      <Tag color={row.level === 'error' ? 'red' : row.level === 'warn' ? 'orange' : 'blue'}>
        {row.event || row.level}
      </Tag>) },
    { title: '内容', dataIndex: 'message', ellipsis: true },
  ]

  const run = async (action: 'start' | 'retry' | 'cancel' | 'dryRun') => {
    if (!data) return
    try {
      await deploymentApi[action](data.id)
      messageApi.success('操作已提交')
      setData(await deploymentApi.get(data.id))
    } catch (e) {
      messageApi.error(e instanceof Error ? e.message : String(e))
    }
  }

  return (
    <Drawer className="k8s-ux" title={data ? `任务详情：${data.name}` : '任务详情'} width={860}
      open={!!id} onClose={onClose}>
      {contextHolder}
      {data ? (
        <>
          <Space style={{ marginBottom: 12 }}>
            {['draft', 'failed', 'cancelled', 'rollback_required'].includes(data.status) ? (
              <Button type="primary" onClick={() => void run('start')}>启动</Button>) : null}
            {['queued', 'validating', 'running'].includes(data.status) ? (
              <Button onClick={() => void run('cancel')}>取消</Button>) : null}
            <Button onClick={() => void run('retry')}>重新执行</Button>
            <Button onClick={() => void run('dryRun')}>预演</Button>
          </Space>
          <Descriptions bordered size="small" column={2}>
            <Descriptions.Item label="状态">{data.status_display || data.status}</Descriptions.Item>
            <Descriptions.Item label="类型">{data.task_type_display}</Descriptions.Item>
            <Descriptions.Item label="执行模式">{data.execution_mode}</Descriptions.Item>
            <Descriptions.Item label="集群">{data.cluster_id || '—'}</Descriptions.Item>
            <Descriptions.Item label="创建时间">{data.created_at}</Descriptions.Item>
            <Descriptions.Item label="完成时间">{data.finished_at || '—'}</Descriptions.Item>
            <Descriptions.Item label="说明" span={2}>{data.message || '—'}</Descriptions.Item>
          </Descriptions>
          <Divider>节点</Divider>
          <Table rowKey="id" size="small" pagination={false} dataSource={data.nodes ?? []}
            columns={[
              { title: '节点', dataIndex: 'name' }, { title: 'IP', dataIndex: 'ip_address' },
              { title: '角色', render: (_, r) => r.roles?.join(', ') || '—' },
              { title: '状态', dataIndex: 'status' },
            ]} />
          <Divider>事件与日志</Divider>
          <Tabs items={[
            { key: 'events', label: `事件（${data.events?.length ?? 0}）`,
              children: <Table rowKey="id" size="small" pagination={false} dataSource={data.events ?? []} columns={streamColumns} /> },
            { key: 'logs', label: `日志（${data.logs?.length ?? 0}）`,
              children: <Table rowKey="id" size="small" pagination={false} dataSource={data.logs ?? []} columns={streamColumns} /> },
          ]} />
        </>
      ) : null}
    </Drawer>
  )
}
