// 站内信(gopherforge 消息中心:收件箱 + 发送)。
// 当前登录用户只看到自己的站内信;发送面向指定用户(告警/工单指派亦写入本表)。
import { useCallback, useEffect, useState } from 'react'
import { Badge, Button, Card, Form, Input, Modal, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { CheckOutlined, MailOutlined, ReloadOutlined, SendOutlined } from '@ant-design/icons'
import { inboxApi, type InboxRow } from '../../../api/org'
import { userApi } from '../../../api/system'
import TableToolbar from '../../components/TableToolbar'

export default function InboxManage() {
  const [rows, setRows] = useState<InboxRow[]>([])
  const [total, setTotal] = useState(0)
  const [unread, setUnread] = useState(0)
  const [page, setPage] = useState(1)
  const [onlyUnread, setOnlyUnread] = useState(false)
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [users, setUsers] = useState<{ label: string; value: string }[]>([])
  const [form] = Form.useForm()

  const load = useCallback(
    (p: number, unreadOnly = onlyUnread) => {
      setLoading(true)
      inboxApi
        .list(p, 15, unreadOnly)
        .then((r) => {
          setRows(r.list ?? [])
          setTotal(r.total ?? 0)
          setUnread(r.unread ?? 0)
        })
        .finally(() => setLoading(false))
    },
    [onlyUnread],
  )

  useEffect(() => {
    load(1)
    userApi
      .list({ page: 1, size: 100 })
      .then((r) => setUsers((r.list ?? []).map((u) => ({ label: `${u.real_name || u.username}(${u.username})`, value: u.username }))))
      .catch(() => setUsers([]))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const send = async () => {
    const v = await form.validateFields()
    const res = await inboxApi.send(v.usernames, v.title, v.content ?? '')
    message.success(`已投递 ${res.delivered} 人`)
    setOpen(false)
    form.resetFields()
    load(1)
  }

  const columns: ColumnsType<InboxRow> = [
    {
      title: '标题',
      dataIndex: 'title',
      render: (v: string, row) => (
        <span>
          {!row.read_at && <Badge status="processing" style={{ marginRight: 8 }} />}
          {v}
        </span>
      ),
    },
    { title: '内容', dataIndex: 'content', ellipsis: true, render: (v: string) => v || '-' },
    { title: '发送人', dataIndex: 'sender', width: 120, render: (v: string) => v || '-' },
    {
      title: '状态',
      dataIndex: 'read_at',
      width: 100,
      render: (v: string) => (v ? <Tag>已读</Tag> : <Tag color="blue">未读</Tag>),
    },
    { title: '时间', dataIndex: 'created_at', width: 180 },
    {
      title: '操作',
      width: 100,
      render: (_: unknown, row) =>
        row.read_at ? (
          <span style={{ opacity: 0.4 }}>—</span>
        ) : (
          <Button
            size="small"
            icon={<CheckOutlined />}
            onClick={async () => {
              await inboxApi.read(row.id)
              load(page)
            }}
          >
            已读
          </Button>
        ),
    },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="站内信"
        total={total}
        icon={<MailOutlined />}
        description="系统内消息投递与阅读状态;告警触发与工单指派会自动写入"
        extra={
          <Space>
            <Badge count={unread} size="small">
              <Button onClick={() => { const next = !onlyUnread; setOnlyUnread(next); load(1, next) }}>
                {onlyUnread ? '查看全部' : '仅看未读'}
              </Button>
            </Badge>
            <Button icon={<ReloadOutlined />} onClick={() => load(page)}>刷新</Button>
            <Button
              icon={<CheckOutlined />}
              onClick={async () => {
                const r = await inboxApi.readAll()
                message.success(`已标记 ${r.affected} 条`)
                load(page)
              }}
            >
              全部已读
            </Button>
            <Button type="primary" icon={<SendOutlined />} onClick={() => setOpen(true)}>发送站内信</Button>
          </Space>
        }
      />
      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<InboxRow>
          rowKey="id"
          size="middle"
          loading={loading}
          columns={columns}
          dataSource={rows}
          pagination={{
            current: page,
            pageSize: 15,
            total,
            showSizeChanger: false,
            onChange: (p) => {
              setPage(p)
              load(p)
            },
          }}
        />
      </Card>

      <Modal title="发送站内信" open={open} onCancel={() => setOpen(false)} onOk={send} destroyOnHidden>
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Form.Item name="usernames" label="收件人" rules={[{ required: true, message: '请选择收件人' }]}>
            <Select mode="multiple" options={users} placeholder="选择用户(可多选)" showSearch optionFilterProp="label" />
          </Form.Item>
          <Form.Item name="title" label="标题" rules={[{ required: true, message: '请填写标题' }]}>
            <Input maxLength={200} />
          </Form.Item>
          <Form.Item name="content" label="内容">
            <Input.TextArea rows={4} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
