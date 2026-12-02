import { useCallback, useEffect, useState } from 'react'
import {
  Button, Card, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tag, message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { clusterApi, type K8sCluster } from '../../api/k8s/cluster'
import { governanceApi, type NamespacePolicy, type PolicyBody } from '../../api/k8s/governance'

const RESOURCE_TYPES = ['*', 'Pod', 'Deployment', 'Service', 'ConfigMap', 'Secret', 'Namespace', 'PersistentVolumeClaim']

export default function NamespaceAuthz() {
  const [clusters, setClusters] = useState<K8sCluster[]>([])
  const [cluster, setCluster] = useState<number | undefined>()
  const [namespaces, setNamespaces] = useState<string[]>([])
  const [namespace, setNamespace] = useState<string | undefined>()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState<string | undefined>()
  const [rows, setRows] = useState<NamespacePolicy[]>([])
  const [total, setTotal] = useState(0)
  const [open, setOpen] = useState(false)
  const [editing, setEditing] = useState<NamespacePolicy | null>(null)
  const [form] = Form.useForm<PolicyBody>()
  const [messageApi, contextHolder] = message.useMessage()

  useEffect(() => {
    void clusterApi.list({ page: 1, size: 200 }).then((r) => {
      const list = r?.list ?? []
      setClusters(list)
      const first = list.find((item) => item.status !== 'disabled')
      if (first && !cluster) setCluster(first.id)
    }).catch(() => setClusters([]))
  }, [cluster])

  useEffect(() => {
    if (!cluster) { setNamespaces([]); return }
    void governanceApi.policyScope(cluster).then((r) => setNamespaces(r.namespaces ?? [])).catch(() => setNamespaces([]))
  }, [cluster])

  const reload = useCallback(async () => {
    if (!cluster) { setRows([]); setTotal(0); return }
    try {
      const result = await governanceApi.policies({ cluster, namespace, q, page: 1, size: 100 })
      setRows(result.list ?? [])
      setTotal(result.total ?? 0)
    } catch { setRows([]); setTotal(0) }
  }, [cluster, namespace, q])
  useEffect(() => { void reload() }, [reload])

  const run = async (fn: () => Promise<unknown>, ok: string) => {
    try { await fn(); messageApi.success(ok); setOpen(false); void reload() }
    catch (e) { messageApi.error(e instanceof Error ? e.message : String(e)) }
  }

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldsValue({ cluster_id: cluster, scope: 'namespace', action_scope: 'read',
      users: [], permissions: [], resource_types: [], status: 'available', namespace: '' })
    setOpen(true)
  }

  const columns: ColumnsType<NamespacePolicy> = [
    { title: '规则名称', dataIndex: 'name', width: 180 },
    { title: '集群', width: 180, render: (_, row) => clusters.find((c) => c.id === row.cluster_id)?.name ?? row.cluster_id },
    { title: 'Namespace', width: 150, render: (_, row) => row.namespace || '*（全部）' },
    { title: '资源类型', width: 220, render: (_, row) => row.resource_types?.length ? row.resource_types.join(', ') : '*（全部）' },
    { title: '动作范围', dataIndex: 'action_scope', width: 110,
      render: (v: string) => <Tag color={v === 'admin' ? 'red' : v === 'write' ? 'orange' : 'blue'}>
        {{ read: '只读', write: '读写', admin: '管理' }[v] ?? v}</Tag> },
    { title: '授权对象', width: 220, render: (_, row) => {
      const subjects = [...(row.users ?? []), ...(row.role ? [`角色:${row.role}`] : []),
        ...(row.department_id ? [`部门:${row.department_id}`] : [])]
      return subjects.length ? subjects.join(', ') : '全部'
    } },
    { title: '状态', dataIndex: 'status', width: 100,
      render: (v: string) => <Tag color={v === 'available' || v === 'active' ? 'green' : 'default'}>{v}</Tag> },
    { title: '过期时间', dataIndex: 'valid_until', width: 175, render: (v: string) => v || '—' },
    { title: '操作', width: 150, fixed: 'right', render: (_, row) => (
      <Space size={2}>
        <Button size="small" type="link" onClick={() => {
          setEditing(row)
          form.setFieldsValue({
            name: row.name, cluster_id: row.cluster_id, namespace: row.namespace, scope: row.scope,
            resource_types: row.resource_types, action_scope: row.action_scope,
            users: row.users, permissions: row.permissions, department_id: row.department_id,
            role: row.role, valid_from: row.valid_from, valid_until: row.valid_until,
            status: row.status, remark: row.remark,
          } as PolicyBody)
          setOpen(true)
        }}>编辑</Button>
        <Popconfirm title="确认删除该规则？" onConfirm={() => void run(() => governanceApi.deletePolicy(row.id), '已删除')}>
          <Button size="small" type="link" danger>删除</Button>
        </Popconfirm>
      </Space>
    ) },
  ]

  return (
    <Card className="k8s-ux" bodyStyle={{ padding: 16 }}>
      {contextHolder}
      <Space wrap style={{ marginBottom: 12 }}>
        <Select allowClear placeholder="选择集群" style={{ width: 220 }} value={cluster} onChange={setCluster}
          options={clusters.map((c) => ({ value: c.id, label: c.name }))} />
        <Select allowClear placeholder="全部 namespace" style={{ width: 200 }} value={namespace} onChange={setNamespace}
          options={namespaces.map((n) => ({ value: n, label: n }))} />
        <Select allowClear placeholder="全部状态" style={{ width: 150 }} value={status} onChange={setStatus}
          options={[{ value: 'available', label: '可用' }, { value: 'disabled', label: '已禁用' }, { value: 'expired', label: '已过期' }]} />
        <Input.Search allowClear placeholder="搜索规则名称" style={{ width: 220 }}
          value={q} onChange={(e) => setQ(e.target.value)} onSearch={() => void reload()} />
        <Button type="primary" onClick={() => void reload()}>查询</Button>
        <Button type="primary" ghost onClick={openCreate}>新增规则</Button>
      </Space>
      <Table rowKey="id" size="small" dataSource={rows} columns={columns} loading={false}
        scroll={{ x: 1600 }} pagination={{ pageSize: 20, total, showTotal: (t) => `共 ${t} 条` }} />

      <Modal title={editing ? '编辑 namespace 授权' : '新增 namespace 授权'}
        open={open} onCancel={() => setOpen(false)} width={720}
        onOk={() => void run(async () => {
          const values = await form.validateFields()
          if (editing) await governanceApi.updatePolicy(editing.id, values)
          else await governanceApi.createPolicy(values)
        }, '规则已保存')}>
        <Form form={form} layout="vertical">
          <Form.Item name="scope" label="规则范围"><Select options={[
            { value: 'namespace', label: '命名空间' }, { value: 'cluster', label: '集群' }]} /></Form.Item>
          <Form.Item name="name" label="规则名称" rules={[{ required: true, message: '请填写规则名称' }]}><Input /></Form.Item>
          <Form.Item name="cluster_id" label="集群" rules={[{ required: true, message: '请选择集群' }]}>
            <Select options={clusters.map((c) => ({ value: c.id, label: c.name }))} /></Form.Item>
          <Form.Item name="namespace" label="Namespace（留空或 * 表示全部）"><Input /></Form.Item>
          <Form.Item name="resource_types" label="资源类型"><Select mode="multiple" allowClear
            options={RESOURCE_TYPES.map((v) => ({ value: v, label: v }))} /></Form.Item>
          <Form.Item name="action_scope" label="动作范围"><Select options={[
            { value: 'read', label: '只读' }, { value: 'write', label: '读写' }, { value: 'admin', label: '管理' }]} /></Form.Item>
          <Form.Item name="permissions" label="权限标识"><Select mode="tags" /></Form.Item>
          <Form.Item name="users" label="授权用户（用户 ID）"><Select mode="tags" /></Form.Item>
          <Form.Item name="department_id" label="部门 ID"><InputNumber style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="role" label="角色标识"><Input placeholder="例如 sre / viewer" /></Form.Item>
          <Form.Item name="valid_from" label="生效时间"><Input placeholder="YYYY-MM-DD HH:mm:ss" /></Form.Item>
          <Form.Item name="valid_until" label="过期时间"><Input placeholder="YYYY-MM-DD HH:mm:ss" /></Form.Item>
          <Form.Item name="status" label="状态"><Select options={[
            { value: 'available', label: '可用' }, { value: 'disabled', label: '已禁用' }, { value: 'expired', label: '已过期' }]} /></Form.Item>
          <Form.Item name="remark" label="备注"><Input.TextArea rows={2} /></Form.Item>
        </Form>
      </Modal>
    </Card>
  )
}
