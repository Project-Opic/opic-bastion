import { useCallback, useEffect, useState } from 'react'
import { Button, Form, Input, InputNumber, Modal, Space, Switch, Table, Tabs, message, Popconfirm } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { baselineApi, type K8sOS, type K8sVersion, type OSBody, type VersionBody } from '../../api/k8s/baseline'

type EditTarget = { kind: 'version' | 'os'; id?: number }

export default function BaselineList() {
  const [versions, setVersions] = useState<K8sVersion[]>([])
  const [systems, setSystems] = useState<K8sOS[]>([])
  const [loading, setLoading] = useState(false)
  const [edit, setEdit] = useState<EditTarget | null>(null)
  const [form] = Form.useForm<VersionBody & OSBody>()
  const [messageApi, contextHolder] = message.useMessage()

  const reload = useCallback(async () => {
    setLoading(true)
    try {
      const [v, o] = await Promise.all([baselineApi.versions({ page: 1, size: 200 }), baselineApi.systems({ page: 1, size: 200 })])
      setVersions(v.list)
      setSystems(o.list)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { void reload() }, [reload])

  const openEdit = async (target: EditTarget) => {
    form.resetFields()
    if (target.id) {
      const row = target.kind === 'version'
        ? await baselineApi.version(target.id)
        : systems.find((s) => s.id === target.id)
      form.setFieldsValue(row as VersionBody & OSBody)
    }
    setEdit(target)
  }

  const submit = async () => {
    const values = await form.validateFields()
    if (!edit) return
    const { kind, id } = edit
    if (kind === 'version') {
      if (id) await baselineApi.updateVersion(id, values as VersionBody)
      else await baselineApi.createVersion(values as VersionBody)
    } else {
      if (id) await baselineApi.updateOS(id, values as OSBody)
      else await baselineApi.createOS(values as OSBody)
    }
    messageApi.success('已保存')
    setEdit(null)
    await reload()
  }

  const remove = async (kind: 'version' | 'os', id: number) => {
    if (kind === 'version') await baselineApi.deleteVersion(id)
    else await baselineApi.deleteOS(id)
    messageApi.success('已删除')
    await reload()
  }

  const versionColumns: ColumnsType<K8sVersion> = [
    { title: 'ID', dataIndex: 'id', width: 70 },
    { title: 'Kubernetes 版本', dataIndex: 'kubernetes_version' },
    { title: 'kubeasz 版本', dataIndex: 'kubeasz_version' },
    { title: '支持系统', dataIndex: 'supported_systems', render: (v: K8sOS[]) => v.map((s) => s.name).join('、') },
    { title: '排序', dataIndex: 'sort_order', width: 80 },
    { title: '启用', dataIndex: 'is_active', width: 80, render: (v: boolean) => <Switch checked={v} disabled /> },
    {
      title: '操作', key: 'op', width: 150,
      render: (_: unknown, row) => (
        <Space size="small">
          <Button size="small" onClick={() => void openEdit({ kind: 'version', id: row.id })}>编辑</Button>
          <Popconfirm title="确认删除？" onConfirm={() => void remove('version', row.id)}>
            <Button size="small" danger>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const osColumns: ColumnsType<K8sOS> = [
    { title: 'ID', dataIndex: 'id', width: 70 },
    { title: '名称', dataIndex: 'name' },
    { title: '类型', dataIndex: 'os_type' },
    { title: '版本', dataIndex: 'version' },
    { title: '启用', dataIndex: 'is_active', width: 80, render: (v: boolean) => <Switch checked={v} disabled /> },
    {
      title: '操作', key: 'op', width: 150,
      render: (_: unknown, row) => (
        <Space size="small">
          <Button size="small" onClick={() => void openEdit({ kind: 'os', id: row.id })}>编辑</Button>
          <Popconfirm title="确认删除？" onConfirm={() => void remove('os', row.id)}>
            <Button size="small" danger>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div style={{ padding: 24 }}>
      {contextHolder}
      <Tabs
        defaultActiveKey="versions"
        items={[
          {
            key: 'versions', label: '部署基线',
            children: (
              <Space direction="vertical" style={{ width: '100%' }}>
                <Button type="primary" onClick={() => void openEdit({ kind: 'version' })}>新增版本映射</Button>
                <Table rowKey="id" columns={versionColumns} dataSource={versions} loading={loading} pagination={false} />
              </Space>
            ),
          },
          {
            key: 'os', label: '操作系统',
            children: (
              <Space direction="vertical" style={{ width: '100%' }}>
                <Button type="primary" onClick={() => void openEdit({ kind: 'os' })}>新增操作系统</Button>
                <Table rowKey="id" columns={osColumns} dataSource={systems} loading={loading} pagination={false} />
              </Space>
            ),
          },
        ]}
      />

      <Modal
        open={edit !== null}
        title={edit?.id ? '编辑' : '新增'}
        onOk={() => void submit()}
        onCancel={() => setEdit(null)}
        destroyOnClose
      >
        <Form form={form} layout="vertical" preserve={false}>
          {edit?.kind === 'version' ? (
            <>
              <Form.Item name="kubernetes_version" label="Kubernetes 版本" rules={[{ required: true, message: '请填写 Kubernetes 版本。' }]}>
                <Input placeholder="v1.33.0" />
              </Form.Item>
              <Form.Item name="kubeasz_version" label="kubeasz 版本" rules={[{ required: true, message: '请填写 kubeasz 版本。' }]}>
                <Input placeholder="3.6.7" />
              </Form.Item>
              <Form.Item name="supported_system_ids" label="支持系统 ID"><Input placeholder="多个 ID 用逗号分隔" /></Form.Item>
            </>
          ) : (
            <>
              <Form.Item name="os_type" label="操作系统类型" rules={[{ required: true, message: '请填写操作系统类型。' }]}>
                <Input placeholder="Ubuntu" />
              </Form.Item>
              <Form.Item name="version" label="版本号" rules={[{ required: true, message: '请填写版本号。' }]}>
                <Input placeholder="22.04" />
              </Form.Item>
              <Form.Item name="notes_url" label="说明链接"><Input /></Form.Item>
            </>
          )}
          <Form.Item name="sort_order" label="排序"><InputNumber min={0} /></Form.Item>
          <Form.Item name="remark" label="备注"><Input.TextArea rows={2} /></Form.Item>
          <Form.Item name="is_active" label="启用" valuePropName="checked"><Switch defaultChecked /></Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
