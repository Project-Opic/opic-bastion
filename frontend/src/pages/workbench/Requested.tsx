/** 我发起的（Temporal 运行台账）：按发起人展示自己启动的流程实例。 */
import { useEffect, useState } from 'react'
import { Button, Card, Table, Tag } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { ReloadOutlined } from '@ant-design/icons'
import { workbenchApi, type RunItem } from '../../api/flow'
import TableToolbar from '../../admin/components/TableToolbar'
import { InstanceStatusPill } from '../../admin/components/StatusPill'

const OUTCOME_LABEL: Record<string, { label: string; color: string }> = {
  APPROVED: { label: '通过', color: 'green' },
  REJECTED: { label: '驳回', color: 'red' },
}

export default function Requested() {
  const [data, setData] = useState<RunItem[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [size, setSize] = useState(10)
  const [loading, setLoading] = useState(false)

  const load = async (p = page, s = size) => {
    setLoading(true)
    try {
      const res = await workbenchApi.requested({ page: p, size: s })
      setData(res.list || [])
      setTotal(res.total || 0)
    } catch {
      // 拦截器已提示
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [page, size])

  const columns: ColumnsType<RunItem> = [
    { title: '流程名称', dataIndex: 'def_name', key: 'def_name', render: (v) => v || '-' },
    { title: '运行编号', dataIndex: 'run_id', key: 'run_id', width: 200, render: (v) => <span className="cell-mono">{v}</span> },
    { title: '流程编码', dataIndex: 'code', key: 'code', width: 140, render: (v) => <span className="cell-mono">{v}</span> },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 110,
      render: (v: string) => <InstanceStatusPill status={v} />,
    },
    {
      title: '结果',
      dataIndex: 'outcome',
      key: 'outcome',
      width: 100,
      render: (v?: string) => {
        if (!v) return '-'
        const meta = OUTCOME_LABEL[v]
        return meta ? <Tag color={meta.color}>{meta.label}</Tag> : v
      },
    },
    { title: '发起人', dataIndex: 'creator_name', key: 'creator_name', width: 120, render: (v) => v || '-' },
    { title: '发起时间', dataIndex: 'created_at', key: 'created_at', width: 180, render: (v) => v || '-' },
    { title: '结束时间', dataIndex: 'ended_at', key: 'ended_at', width: 180, render: (v) => v || '-' },
  ]

  return (
    <Card>
      <TableToolbar
        title="我发起的"
        total={total}
        extra={
          <Button icon={<ReloadOutlined />} onClick={() => load()}>
            刷新
          </Button>
        }
      />
      <Table
        rowKey="id"
        columns={columns}
        dataSource={data}
        loading={loading}
        pagination={{
          current: page,
          pageSize: size,
          total,
          showSizeChanger: true,
          pageSizeOptions: [10, 20, 50],
          showTotal: (t) => `共 ${t} 条`,
          onChange: (p, s) => {
            setPage(p)
            setSize(s)
          },
        }}
      />
    </Card>
  )
}
