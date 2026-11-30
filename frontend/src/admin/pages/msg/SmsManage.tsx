// 短信管理(gopherforge 消息中心:下发记录 + 手工发送)。
// 底座未内置运营商网关:未配置 sms.gateway 时下发记录如实标记 failed 并说明原因,不伪造成功。
import { useCallback, useEffect, useState } from 'react'
import { Alert, Button, Card, Form, Input, Modal, Select, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { MailOutlined, ReloadOutlined, SendOutlined } from '@ant-design/icons'
import { notifyTemplateApi, smsApi, type NotifyTemplateRow, type SmsRow } from '../../../api/org'
import TableToolbar from '../../components/TableToolbar'

const STATUS_TAG: Record<string, { color: string; label: string }> = {
  queued: { color: 'blue', label: '已入队' },
  sent: { color: 'green', label: '已发送' },
  failed: { color: 'red', label: '失败' },
  pending: { color: 'default', label: '待发送' },
}

export default function SmsManage() {
  const [rows, setRows] = useState<SmsRow[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [open, setOpen] = useState(false)
  const [templates, setTemplates] = useState<NotifyTemplateRow[]>([])
  const [form] = Form.useForm()

  const load = useCallback((p: number) => {
    setLoading(true)
    smsApi
      .list(p, 15)
      .then((r) => {
        setRows(r.list ?? [])
        setTotal(r.total ?? 0)
      })
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load(1)
    notifyTemplateApi
      .list(1, 100)
      .then((r) => setTemplates((r.list ?? []).filter((t) => t.channel === 'sms')))
      .catch(() => setTemplates([]))
  }, [load])

  const send = async () => {
    const v = await form.validateFields()
    await smsApi.send(v.phone, v.template_code ?? '', v.content ?? '')
    message.success('已提交,结果见下发记录')
    setOpen(false)
    form.resetFields()
    load(1)
  }

  const columns: ColumnsType<SmsRow> = [
    { title: '手机号', dataIndex: 'phone', width: 150 },
    { title: '模板', dataIndex: 'template_code', width: 160, render: (v: string) => v || '-' },
    { title: '内容', dataIndex: 'content', ellipsis: true, render: (v: string) => v || '-' },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (v: string) => <Tag color={STATUS_TAG[v]?.color ?? 'default'}>{STATUS_TAG[v]?.label ?? v}</Tag>,
    },
    { title: '网关回执', dataIndex: 'provider_msg', ellipsis: true, render: (v: string) => v || '-' },
    { title: '操作人', dataIndex: 'created_by', width: 110 },
    { title: '时间', dataIndex: 'created_at', width: 180 },
  ]

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="短信管理"
        total={total}
        icon={<MailOutlined />}
        description="短信下发记录与手工发送;网关未配置时记录失败原因,便于运维定位"
        extra={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={() => load(page)}>刷新</Button>
            <Button type="primary" icon={<SendOutlined />} onClick={() => setOpen(true)}>发送短信</Button>
          </Space>
        }
      />
      <Alert
        style={{ marginTop: 12 }}
        type="info"
        showIcon
        message="底座默认未接入运营商网关：下发记录状态为「失败」并附原因；接入后在系统设置中配置 sms.gateway 即转为入队。"
      />
      <Card styles={{ body: { padding: 0 } }} style={{ marginTop: 12 }}>
        <Table<SmsRow>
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

      <Modal title="发送短信" open={open} onCancel={() => setOpen(false)} onOk={send} destroyOnHidden>
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Form.Item
            name="phone"
            label="手机号"
            rules={[{ required: true, message: '请填写手机号' }, { pattern: /^\+?\d{6,20}$/, message: '手机号格式不正确' }]}
          >
            <Input placeholder="如:13800138000" />
          </Form.Item>
          <Form.Item name="template_code" label="模板(可选)">
            <Select
              allowClear
              options={templates.map((t) => ({ label: `${t.name}(${t.code})`, value: t.code }))}
              placeholder="选择短信模板"
            />
          </Form.Item>
          <Form.Item name="content" label="内容">
            <Input.TextArea rows={3} placeholder="短信正文(不含签名)" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
