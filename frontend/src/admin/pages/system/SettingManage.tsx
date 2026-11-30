// 系统设置(gopherforge 系统管理:分组键值配置)。
// 只允许修改后端已注册的键(后端白名单更新),新增键需随迁移下发。
import { useCallback, useEffect, useMemo, useState } from 'react'
import { Button, Card, Col, Form, Input, Row, Space, Spin, Typography, message } from 'antd'
import { ReloadOutlined, SaveOutlined, SettingOutlined } from '@ant-design/icons'
import { settingApi, type SettingRow } from '../../../api/org'
import TableToolbar from '../../components/TableToolbar'

const GROUP_LABEL: Record<string, string> = {
  general: '基础信息',
  security: '安全策略',
  monitor: '监控参数',
  ai: 'AI 参数',
}

export default function SettingManage() {
  const [rows, setRows] = useState<SettingRow[]>([])
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)
  const [form] = Form.useForm()

  const load = useCallback(() => {
    setLoading(true)
    settingApi
      .list()
      .then((r) => {
        setRows(r ?? [])
        const values: Record<string, string> = {}
        for (const item of r ?? []) values[item.key] = item.value ?? ''
        form.setFieldsValue(values)
      })
      .finally(() => setLoading(false))
  }, [form])

  useEffect(() => {
    load()
  }, [load])

  const groups = useMemo(() => {
    const map = new Map<string, SettingRow[]>()
    for (const r of rows) {
      const g = r.group_name || 'general'
      map.set(g, [...(map.get(g) ?? []), r])
    }
    return Array.from(map.entries())
  }, [rows])

  const submit = async () => {
    const values = form.getFieldsValue()
    const items: Record<string, string> = {}
    for (const r of rows) {
      const v = values[r.key]
      if (v !== undefined && String(v) !== (r.value ?? '')) items[r.key] = String(v)
    }
    if (Object.keys(items).length === 0) {
      message.info('没有变更')
      return
    }
    setSaving(true)
    try {
      const res = await settingApi.save(items)
      message.success(`已保存 ${res.affected} 项`)
      load()
    } finally {
      setSaving(false)
    }
  }

  return (
    <div style={{ padding: 20 }}>
      <TableToolbar
        title="系统设置"
        total={rows.length}
        icon={<SettingOutlined />}
        description="系统级参数(名称/安全策略/监控与 AI 参数);修改即时生效并留操作审计"
        extra={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={load}>刷新</Button>
            <Button type="primary" icon={<SaveOutlined />} loading={saving} onClick={submit}>保存变更</Button>
          </Space>
        }
      />
      <Spin spinning={loading}>
        <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
          <Row gutter={16}>
            {groups.map(([group, items]) => (
              <Col xs={24} lg={12} key={group}>
                <Card title={GROUP_LABEL[group] ?? group} size="small" style={{ marginBottom: 16 }}>
                  {items.map((item) => (
                    <Form.Item
                      key={item.key}
                      name={item.key}
                      label={item.label || item.key}
                      extra={
                        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                          {item.key}
                          {item.updated_by ? ` · 最近由 ${item.updated_by} 于 ${item.updated_at ?? ''} 修改` : ''}
                        </Typography.Text>
                      }
                    >
                      <Input placeholder={item.label ?? ''} />
                    </Form.Item>
                  ))}
                </Card>
              </Col>
            ))}
          </Row>
        </Form>
      </Spin>
    </div>
  )
}
